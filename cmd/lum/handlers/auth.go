package handlers

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"entgo.io/ent/dialect/sql/sqlgraph"
	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"golang.org/x/text/secure/precis"

	"lum/ent"
	"lum/ent/user"
	"lum/ent/userpassword"
	"lum/internal/application/invitations"
	"lum/internal/application/system"
	"lum/internal/application/uow"
	"lum/internal/application/users"
	"lum/internal/domain/auth"
	"lum/internal/domain/hashing"
	"lum/internal/domain/sharing"
)

type AuthHandler struct {
	uow                *uow.Manager
	hashService        hashing.HashService
	tokenService       auth.TokenService
	configured         system.Configured
	localSecret        string
	invitationAttempts *attempts
}

// A token cannot be guessed anyway; the limit keeps a client from even trying
// at speed, while leaving room for typos in a link copied by hand.
const (
	invitationAttemptLimit  = 10
	invitationAttemptWindow = 15 * time.Minute
)

func NewAuthHandler(uow *uow.Manager, hashService hashing.HashService, tokenService auth.TokenService, configured system.Configured, localSecret string) *AuthHandler {
	return &AuthHandler{
		uow:                uow,
		hashService:        hashService,
		tokenService:       tokenService,
		configured:         configured,
		localSecret:        localSecret,
		invitationAttempts: newAttempts(invitationAttemptLimit, invitationAttemptWindow, time.Now),
	}
}

type AccountBody struct {
	Username          string              `json:"username" minLength:"1" maxLength:"100" doc:"Login name; normalized to lowercase (PRECIS UsernameCaseMapped, RFC 8265)"`
	Password          string              `json:"password" minLength:"15" maxLength:"256" doc:"Password (NIST SP 800-63B: 15 to 256 characters, no composition rules)"`
	Name              *string             `json:"name,omitempty" minLength:"1" maxLength:"500" doc:"Real name of the person, in natural order"`
	Bio               *string             `json:"bio,omitempty" minLength:"1" maxLength:"500" doc:"Short biography written by the user"`
	ProfileVisibility *sharing.Visibility `json:"profile_visibility,omitempty" enum:"private,public" doc:"Whether other users see this account; applies only when the instance lets users choose (the auth.user_visibility setting is user_choice). Private when omitted"`
}

type RegisterRequest struct {
	Body struct {
		AccountBody
		Invitation string `json:"invitation,omitempty" maxLength:"100" doc:"The secret of an invitation link, which admits the account when the auth.registration setting asks for one. A link that admits no one answers 403, and too many of them from one client answer 429"`
	}
	client string
}

func (r *RegisterRequest) Resolve(ctx huma.Context) []error {
	r.client = clientOf(ctx.RemoteAddr())
	return nil
}

type CheckInvitationRequest struct {
	Body struct {
		Invitation string `json:"invitation" minLength:"1" maxLength:"100" doc:"The secret of an invitation link"`
	}
	client string
}

func (r *CheckInvitationRequest) Resolve(ctx huma.Context) []error {
	r.client = clientOf(ctx.RemoteAddr())
	return nil
}

type RegisterResponse struct {
	Body struct {
		Id uuid.UUID `json:"id" doc:"Unique identifier of the newly registered user"`
	}
}

type LoginRequest struct {
	Body struct {
		Username string `json:"username" doc:"The username of the user"`
		Password string `json:"password" doc:"The password of the user"`
	}
}

type LoginResponse struct {
	Body struct {
		Token string `json:"token" doc:"Bearer token (RFC 6750) to send in the Authorization header of every other request"`
	}
}

func (h *AuthHandler) MapEndpoints(api huma.API) {
	authGroup := huma.NewGroup(api, "/auth")
	authGroup.UseSimpleModifier(func(o *huma.Operation) {
		o.Tags = append(o.Tags, "Auth")
	})
	read, write := newReadWriteRouters(authGroup, h.uow)
	post(write, "/register", h.Register, public, func(o *huma.Operation) {
		o.DefaultStatus = http.StatusCreated
		o.Description = "Creates an account. The first account of an instance becomes its administrator. After it, an account comes in through an invitation link the auth.registration setting accepts (admin_invitations, invitations or open), or without one only when the setting is open; anything else answers 403."
		o.Errors = append(o.Errors, http.StatusForbidden, http.StatusConflict, http.StatusTooManyRequests)
	})
	post(read, "/invitations/check", h.CheckInvitation, public, func(o *huma.Operation) {
		o.DefaultStatus = http.StatusNoContent
		o.Description = "Tells whether an invitation link admits someone now, so the interface can say so before the form is filled. A link that admits no one answers 404, whatever the reason, and too many of them from one client answer 429."
		o.Errors = append(o.Errors, http.StatusNotFound, http.StatusTooManyRequests)
	})
	post(read, "/login", h.Login, public, func(o *huma.Operation) {
		o.Errors = append(o.Errors, http.StatusUnauthorized)
	})
	post(write, "/local", h.OpenLocally, public, func(o *huma.Operation) {
		o.Description = "Enters a lum in local mode, as the desktop app runs it, with the secret it was started with instead of a username and password. The first time creates the administrator's account. A wrong secret answers 401, and a lum that is not in local mode 403."
		o.Errors = append(o.Errors, http.StatusUnauthorized, http.StatusForbidden)
	})
}

func (h *AuthHandler) Register(ctx context.Context, request *RegisterRequest) (*RegisterResponse, error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}
	settings, err := system.Current(ctx, client, h.configured)
	if err != nil {
		return nil, err
	}

	var invitationId *uuid.UUID
	if request.Body.Invitation != "" {
		redeemed, err := h.redeem(ctx, client, request.client, request.Body.Invitation, settings.Registration)
		if err != nil {
			return nil, err
		}
		invitationId = &redeemed.ID
	}

	account, err := newAccount(h.hashService, request.Body.AccountBody)
	if err != nil {
		return nil, err
	}
	account.InvitationId = invitationId
	created, err := users.Register(ctx, client, settings.Registration, account)
	if errors.Is(err, users.ErrRegistrationClosed) {
		return nil, huma.Error403Forbidden("Registration is closed; ask the administrator for an account")
	}
	if err != nil {
		return nil, accountError(err)
	}

	response := &RegisterResponse{}
	response.Body.Id = created.ID
	return response, nil
}

// redeem runs before the password is hashed, so a client trying tokens costs
// the instance no hashing.
func (h *AuthHandler) redeem(ctx context.Context, client *ent.Client, requester, token string, policy auth.Registration) (*ent.Invitation, error) {
	if err := h.underInvitationLimit(requester); err != nil {
		return nil, err
	}
	redeemed, err := invitations.Redeem(ctx, client, token, policy, time.Now().UTC())
	if errors.Is(err, invitations.ErrInvalid) {
		h.invitationAttempts.fail(requester)
		return nil, huma.Error403Forbidden("This invitation link is no longer valid; ask whoever sent it for a new one")
	}
	return redeemed, err
}

func (h *AuthHandler) underInvitationLimit(requester string) error {
	wait := h.invitationAttempts.wait(requester)
	if wait == 0 {
		return nil
	}
	seconds := int(wait.Round(time.Second) / time.Second)
	return huma.ErrorWithHeaders(
		huma.Error429TooManyRequests("Too many invalid invitation links; try again later"),
		http.Header{"Retry-After": {strconv.Itoa(max(seconds, 1))}},
	)
}

// Hashing happens here rather than in an Ent hook, so Ent never sees the
// plain password.
func newAccount(hashService hashing.HashService, body AccountBody) (users.NewAccount, error) {
	if _, err := precis.UsernameCaseMapped.String(body.Username); err != nil {
		return users.NewAccount{}, huma.Error422UnprocessableEntity("Invalid username", err)
	}
	hashedPassword, err := hashService.Hash(body.Password)
	if err != nil {
		return users.NewAccount{}, fmt.Errorf("hashing the password: %w", err)
	}
	return users.NewAccount{
		Username:          body.Username,
		PasswordHash:      hashedPassword,
		Name:              body.Name,
		Bio:               body.Bio,
		ProfileVisibility: body.ProfileVisibility,
	}, nil
}

func accountError(err error) error {
	if sqlgraph.IsUniqueConstraintError(err) {
		return huma.Error409Conflict("Username already taken")
	}
	return err
}

func (h *AuthHandler) CheckInvitation(ctx context.Context, request *CheckInvitationRequest) (*struct{}, error) {
	if err := h.underInvitationLimit(request.client); err != nil {
		return nil, err
	}
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}
	settings, err := system.Current(ctx, client, h.configured)
	if err != nil {
		return nil, err
	}
	_, err = invitations.Check(ctx, client, request.Body.Invitation, settings.Registration, time.Now().UTC())
	if errors.Is(err, invitations.ErrInvalid) {
		h.invitationAttempts.fail(request.client)
		return nil, huma.Error404NotFound("This invitation link admits no one")
	}
	return nil, err
}

func (h *AuthHandler) Login(ctx context.Context, request *LoginRequest) (*LoginResponse, error) {
	// Accounts are stored under the normalized username, and hooks only run
	// on writes.
	username, err := precis.UsernameCaseMapped.String(request.Body.Username)
	if err != nil {
		return nil, getUnauthorizedErrorForLogin()
	}

	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	user, err := client.User.
		Query().
		Where(user.Username(username)).
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, getUnauthorizedErrorForLogin()
	}
	if err != nil {
		return nil, err
	}

	password, err := client.UserPassword.
		Query().
		Where(userpassword.UserID(user.ID)).
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, getUnauthorizedErrorForLogin()
	}
	if err != nil {
		return nil, err
	}

	valid, err := h.hashService.Verify(password.Hash, request.Body.Password)
	if err != nil {
		return nil, fmt.Errorf("verifying the password: %w", err)
	}
	if !valid {
		return nil, getUnauthorizedErrorForLogin()
	}

	token, err := h.tokenService.GenerateToken(user.ID.String())
	if err != nil {
		return nil, fmt.Errorf("generating the token: %w", err)
	}

	response := &LoginResponse{}
	response.Body.Token = token
	return response, nil
}

func getUnauthorizedErrorForLogin() huma.StatusError {
	return huma.Error401Unauthorized("Invalid username or password")
}
