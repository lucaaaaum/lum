package handlers

import (
	"context"
	"fmt"
	"net/http"

	"entgo.io/ent/dialect/sql/sqlgraph"
	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"golang.org/x/text/secure/precis"

	"lum/ent"
	"lum/ent/user"
	"lum/ent/userpassword"
	"lum/internal/application/uow"
	"lum/internal/domain/auth"
	"lum/internal/domain/hashing"
)

type AuthHandler struct {
	uow          *uow.Manager
	hashService  hashing.HashService
	tokenService auth.TokenService
}

func NewAuthHandler(uow *uow.Manager, hashService hashing.HashService, tokenService auth.TokenService) *AuthHandler {
	return &AuthHandler{
		uow:          uow,
		hashService:  hashService,
		tokenService: tokenService,
	}
}

type RegisterRequest struct {
	Body struct {
		Username string  `json:"username" minLength:"1" maxLength:"100" doc:"Login name; normalized to lowercase (PRECIS UsernameCaseMapped, RFC 8265)"`
		Password string  `json:"password" minLength:"15" maxLength:"256" doc:"Password (NIST SP 800-63B: 15 to 256 characters, no composition rules)"`
		Name     *string `json:"name,omitempty" minLength:"1" maxLength:"500" doc:"Real name of the person, in natural order"`
		Bio      *string `json:"bio,omitempty" minLength:"1" maxLength:"500" doc:"Short biography written by the user"`
	}
}

type RegisterResponse struct {
	Body struct {
		ID uuid.UUID `json:"id" doc:"Unique identifier of the newly registered user"`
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
		Token string `json:"token" doc:"The authentication token for the user"`
	}
}

func (h *AuthHandler) MapEndpoints(api huma.API) {
	authGroup := huma.NewGroup(api, "/auth")
	authGroup.UseSimpleModifier(func(o *huma.Operation) {
		o.Tags = append(o.Tags, "Auth")
	})
	read, write := newReadWriteRouters(authGroup, h.uow)
	post(write, "/register", h.Register, func(o *huma.Operation) {
		o.DefaultStatus = http.StatusCreated
	})
	post(read, "/login", h.Login)
}

func (h *AuthHandler) Register(ctx context.Context, request *RegisterRequest) (*RegisterResponse, error) {
	if _, err := precis.UsernameCaseMapped.String(request.Body.Username); err != nil {
		return nil, huma.Error422UnprocessableEntity("Invalid username", err)
	}

	hashedPassword, err := h.hashService.Hash(request.Body.Password)
	if err != nil {
		return nil, fmt.Errorf("hashing the password: %w", err)
	}

	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	user, err := client.User.Create().
		SetUsername(request.Body.Username).
		SetNillableName(request.Body.Name).
		SetNillableBio(request.Body.Bio).
		Save(ctx)
	if sqlgraph.IsUniqueConstraintError(err) {
		return nil, huma.Error409Conflict("Username already taken")
	}
	if err != nil {
		return nil, err
	}

	_, err = client.UserPassword.Create().
		SetUser(user).
		SetHash(hashedPassword).
		Save(ctx)
	if err != nil {
		return nil, err
	}

	response := &RegisterResponse{}
	response.Body.ID = user.ID
	return response, nil
}

func (h *AuthHandler) Login(ctx context.Context, request *LoginRequest) (*LoginResponse, error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	user, err := client.User.
		Query().
		Where(user.Username(request.Body.Username)).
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
