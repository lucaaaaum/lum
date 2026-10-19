package handlers

import (
	"context"
	"lum/ent"
	"lum/ent/user"
	"lum/ent/userpassword"
	"lum/internal/domain/auth"
	"lum/internal/domain/hashing"
	"net/http"

	"charm.land/log/v2"
	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"golang.org/x/text/secure/precis"
)

type AuthHandler struct {
	entClient    *ent.Client
	hashService  hashing.HashService
	tokenService auth.TokenService
}

func NewAuthHandler(entClient *ent.Client, hashService hashing.HashService, tokenService auth.TokenService) *AuthHandler {
	return &AuthHandler{
		entClient:    entClient,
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
	huma.Post(authGroup, "/register", h.Register, func(o *huma.Operation) {
		o.DefaultStatus = http.StatusCreated
	})
	huma.Post(authGroup, "/login", h.Login)
}

func (h *AuthHandler) Register(ctx context.Context, request *RegisterRequest) (*RegisterResponse, error) {
	if _, err := precis.UsernameCaseMapped.String(request.Body.Username); err != nil {
		return nil, huma.Error422UnprocessableEntity("Invalid username", err)
	}

	hashedPassword, err := h.hashService.Hash(request.Body.Password)
	if err != nil {
		log.Errorf("failed to hash password: %v", err)
		return nil, huma.Error500InternalServerError("Failed to register user")
	}

	tx, err := h.entClient.Tx(ctx)
	if err != nil {
		log.Errorf("failed to start transaction: %v", err)
		return nil, huma.Error500InternalServerError("Failed to register user")
	}
	defer tx.Rollback()

	user, err := tx.User.Create().
		SetUsername(request.Body.Username).
		SetNillableName(request.Body.Name).
		SetNillableBio(request.Body.Bio).
		Save(ctx)
	switch {
	case ent.IsConstraintError(err):
		return nil, huma.Error409Conflict("Username already taken")
	case ent.IsValidationError(err):
		return nil, huma.Error422UnprocessableEntity("Invalid user data", err)
	case err != nil:
		log.Errorf("failed to create user: %v", err)
		return nil, huma.Error500InternalServerError("Failed to register user")
	}

	_, err = tx.UserPassword.Create().
		SetUser(user).
		SetHash(hashedPassword).
		Save(ctx)
	if err != nil {
		log.Errorf("failed to create user password: %v", err)
		return nil, huma.Error500InternalServerError("Failed to register user")
	}

	if err := tx.Commit(); err != nil {
		log.Errorf("failed to commit registration: %v", err)
		return nil, huma.Error500InternalServerError("Failed to register user")
	}

	response := &RegisterResponse{}
	response.Body.ID = user.ID
	return response, nil
}

func (h *AuthHandler) Login(ctx context.Context, request *LoginRequest) (*LoginResponse, error) {
	user, err := h.entClient.User.
		Query().
		Where(user.Username(request.Body.Username)).
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, getUnauthorizedErrorForLogin()
	}

	if err != nil {
		log.Errorf("failed to query user: %v", err)
		return nil, huma.Error500InternalServerError("Failed to query user")
	}

	password, err := h.entClient.UserPassword.
		Query().
		Where(userpassword.UserID(user.ID)).
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, getUnauthorizedErrorForLogin()
	}

	if err != nil {
		log.Errorf("failed to query user password: %v", err)
		return nil, huma.Error500InternalServerError("Failed to query user password")
	}

	valid, err := h.hashService.Verify(password.Hash, request.Body.Password)
	if err != nil {
		log.Errorf("failed to verify password: %v", err)
		return nil, huma.Error500InternalServerError("Failed to verify password")
	}

	if !valid {
		return nil, getUnauthorizedErrorForLogin()
	}

	token, err := h.tokenService.GenerateToken(user.ID.String())
	if err != nil {
		log.Errorf("failed to generate token: %v", err)
		return nil, huma.Error500InternalServerError("Failed to generate token")
	}

	response := &LoginResponse{}
	response.Body.Token = token
	return response, nil
}

func getUnauthorizedErrorForLogin() huma.StatusError {
	return huma.Error401Unauthorized("Invalid username or password")
}
