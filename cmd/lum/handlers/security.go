package handlers

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"lum/ent"
	"lum/internal/application/uow"
	"lum/internal/domain/auth"
)

const bearerScheme = "bearer"

// realm names the protection space in challenges (RFC 9110, section 11.6.1).
const realm = "lum"

// securitySchemes declares the bearer token in the OpenAPI document.
func securitySchemes() map[string]*huma.SecurityScheme {
	return map[string]*huma.SecurityScheme{
		bearerScheme: {
			Type:         "http",
			Scheme:       bearerScheme,
			BearerFormat: "JWT",
			Description:  "Token returned by POST /auth/login (RFC 6750)",
		},
	}
}

// authenticate admits a request to an operation that declares the bearer
// scheme only with a valid token, and passes the user it names on to the
// operation.
func authenticate(api huma.API, tokens auth.TokenService) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		if !requiresToken(ctx.Operation()) {
			next(ctx)
			return
		}
		token, found := bearerToken(ctx.Header("Authorization"))
		if !found {
			challenge(api, ctx, "")
			return
		}
		userId, err := userIdFromToken(tokens, token)
		if err != nil {
			challenge(api, ctx, "invalid_token")
			return
		}
		next(huma.WithValue(ctx, userIdKey{}, userId))
	}
}

func requiresToken(o *huma.Operation) bool {
	return slices.ContainsFunc(o.Security, func(requirement map[string][]string) bool {
		_, found := requirement[bearerScheme]
		return found
	})
}

// The scheme name is case-insensitive (RFC 9110, section 11.1).
func bearerToken(header string) (string, bool) {
	scheme, token, found := strings.Cut(header, " ")
	token = strings.TrimSpace(token)
	if !found || !strings.EqualFold(scheme, bearerScheme) || token == "" {
		return "", false
	}
	return token, true
}

// challenge answers 401 with the WWW-Authenticate header RFC 6750 (section 3)
// requires; a request with no token gets no error code, so a client can tell
// it apart from one whose token was refused.
func challenge(api huma.API, ctx huma.Context, errorCode string) {
	ctx.SetHeader("WWW-Authenticate", bearerChallenge(errorCode))
	message := "A bearer token is required"
	if errorCode != "" {
		message = "The token is invalid or expired"
	}
	huma.WriteErr(api, ctx, http.StatusUnauthorized, message)
}

func bearerChallenge(errorCode string) string {
	challenge := `Bearer realm="` + realm + `"`
	if errorCode != "" {
		challenge += `, error="` + errorCode + `"`
	}
	return challenge
}

func userIdFromToken(tokens auth.TokenService, token string) (uuid.UUID, error) {
	subject, err := tokens.GetUserIdFromToken(token)
	if err != nil {
		return uuid.Nil, err
	}
	return uuid.Parse(subject)
}

type userIdKey struct{}

// requireToken is applied to every operation; public undoes it.
func requireToken(o *huma.Operation) {
	o.Security = []map[string][]string{{bearerScheme: {}}}
	o.Errors = append(o.Errors, http.StatusUnauthorized)
}

func public(o *huma.Operation) {
	o.Security = nil
	o.Errors = slices.DeleteFunc(o.Errors, func(status int) bool {
		return status == http.StatusUnauthorized
	})
}

// adminOnly documents the 403 an operation answers to members; the operation
// itself checks the role with requireAdmin.
func adminOnly(o *huma.Operation) {
	o.Errors = append(o.Errors, http.StatusForbidden)
}

var errUnauthenticated = errors.New("operation requires a token but none was authenticated")

// currentUser loads the account the request's token names, in the unit of
// work, so a role change or a deleted account takes effect at once instead of
// when the token expires.
func currentUser(ctx context.Context) (*ent.User, error) {
	userId, found := ctx.Value(userIdKey{}).(uuid.UUID)
	if !found {
		return nil, errUnauthenticated
	}
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}
	user, err := client.User.Get(ctx, userId)
	if ent.IsNotFound(err) {
		return nil, huma.ErrorWithHeaders(
			huma.Error401Unauthorized("The token's account no longer exists"),
			http.Header{"WWW-Authenticate": {bearerChallenge("invalid_token")}},
		)
	}
	return user, err
}

func requireAdmin(user *ent.User) error {
	if user.Role != auth.RoleAdmin {
		return huma.Error403Forbidden("Only the administrator may do this")
	}
	return nil
}
