package jwt

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"lum/internal/domain/auth"
)

var _ auth.TokenService = JwtService{}

const issuer = "lum"

// minSecretLen is the HS256 key size floor: RFC 7518 (section 3.2) requires a
// key at least as long as the hash output, 256 bits.
const minSecretLen = 32

// JwtService issues and validates JWTs (RFC 7519) signed with HS256.
type JwtService struct {
	secret         []byte
	expirationTime time.Duration
}

func NewJwtService(secret string, expirationTime time.Duration) (*JwtService, error) {
	if len(secret) < minSecretLen {
		return nil, fmt.Errorf("JWT secret must have at least %d bytes", minSecretLen)
	}
	return &JwtService{
		secret:         []byte(secret),
		expirationTime: expirationTime,
	}, nil
}

func (js JwtService) GenerateToken(userID string) (string, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return "", err
	}
	now := time.Now().UTC()
	claims := jwt.RegisteredClaims{
		Subject:   userID,
		Issuer:    issuer,
		Audience:  jwt.ClaimStrings{issuer},
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(js.expirationTime)),
		ID:        id.String(),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(js.secret)
}

// GetUserIDFromToken returns the user ID (the "sub" claim) of a token, after
// checking that it is a JWT signed by this service, for this issuer and
// audience, and not expired. When it is not, the error says why.
func (js JwtService) GetUserIDFromToken(token string) (string, error) {
	claims := &jwt.RegisteredClaims{}
	_, err := jwt.ParseWithClaims(token, claims,
		func(*jwt.Token) (any, error) { return js.secret, nil },
		// Pin the algorithm: never trust the token's own "alg" header
		// ("none", or a switch to another algorithm). RFC 8725, section 3.1.
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(issuer),
		jwt.WithAudience(issuer),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
	)
	if err != nil {
		return "", err
	}
	if claims.Subject == "" {
		return "", errors.New("token has no subject")
	}
	return claims.Subject, nil
}
