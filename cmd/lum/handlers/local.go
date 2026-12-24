package handlers

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"fmt"
	"net"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"lum/internal/application/uow"
	"lum/internal/application/users"
	"lum/internal/infra/config"
)

type OpenLocallyRequest struct {
	Body struct {
		Secret string `json:"secret" minLength:"1" maxLength:"256" doc:"The secret lum was started with (LUM_LOCAL_SECRET)"`
	}
}

// OpenLocally stands in for signing in on a lum in local mode, where whoever
// started it holds the secret, and other programs and users of the computer
// do not.
func (h *AuthHandler) OpenLocally(ctx context.Context, request *OpenLocallyRequest) (*LoginResponse, error) {
	if h.localSecret == "" {
		return nil, huma.Error403Forbidden("This lum is not in local mode; log in instead")
	}
	if !sameSecret(request.Body.Secret, h.localSecret) {
		return nil, huma.Error401Unauthorized("Invalid secret")
	}
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}
	account, err := users.LocalAccount(ctx, client)
	if err != nil {
		return nil, err
	}
	token, err := h.tokenService.GenerateToken(account.ID.String())
	if err != nil {
		return nil, fmt.Errorf("generating the token: %w", err)
	}
	response := &LoginResponse{}
	response.Body.Token = token
	return response, nil
}

// Comparing digests takes the same time whatever the secrets' lengths.
func sameSecret(a, b string) bool {
	digestA, digestB := sha256.Sum256([]byte(a)), sha256.Sum256([]byte(b))
	return subtle.ConstantTimeCompare(digestA[:], digestB[:]) == 1
}

// OnlyFromThisComputer refuses requests that name another host. A page of the
// web may point a name of its own at 127.0.0.1 (DNS rebinding) and would then
// share an origin with lum.
func OnlyFromThisComputer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.Host)
		if err != nil {
			host = r.Host
		}
		if !config.IsLoopback(host) {
			http.Error(w, "This lum only answers on this computer.", http.StatusMisdirectedRequest)
			return
		}
		next.ServeHTTP(w, r)
	})
}
