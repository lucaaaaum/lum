package jwt

import (
	"strings"
	"testing"
	"time"

	gojwt "github.com/golang-jwt/jwt/v5"
)

const (
	testSecret = "0123456789abcdef0123456789abcdef"
	testUserId = "01a1551e-be8f-7d54-a1d9-deb9472d1f84"
)

func newTestService(t *testing.T, expiration time.Duration) *JwtService {
	t.Helper()
	s, err := NewJwtService(testSecret, expiration)
	if err != nil {
		t.Fatalf("NewJwtService: %v", err)
	}
	return s
}

// sign builds a token by hand, to test what the service accepts beyond what
// GenerateToken produces.
func sign(t *testing.T, method gojwt.SigningMethod, key any, claims gojwt.Claims) string {
	t.Helper()
	token, err := gojwt.NewWithClaims(method, claims).SignedString(key)
	if err != nil {
		t.Fatalf("SignedString: %v", err)
	}
	return token
}

// validClaims are the claims GenerateToken would produce; tests change one
// field at a time.
func validClaims() gojwt.RegisteredClaims {
	now := time.Now().UTC()
	return gojwt.RegisteredClaims{
		Subject:   testUserId,
		Issuer:    issuer,
		Audience:  gojwt.ClaimStrings{issuer},
		IssuedAt:  gojwt.NewNumericDate(now),
		ExpiresAt: gojwt.NewNumericDate(now.Add(time.Hour)),
		ID:        "test-token",
	}
}

func TestNewJwtServiceRejectsShortSecret(t *testing.T) {
	if _, err := NewJwtService(strings.Repeat("k", minSecretLen-1), time.Hour); err == nil {
		t.Error("secret shorter than 32 bytes accepted")
	}
	if _, err := NewJwtService(strings.Repeat("k", minSecretLen), time.Hour); err != nil {
		t.Errorf("32-byte secret rejected: %v", err)
	}
}

func TestGenerateTokenClaims(t *testing.T) {
	s := newTestService(t, 15*time.Minute)
	before := time.Now().UTC().Truncate(time.Second)
	token, err := s.GenerateToken(testUserId)
	if err != nil {
		t.Fatalf("GenerateToken: %v", err)
	}

	claims := &gojwt.RegisteredClaims{}
	parsed, err := gojwt.ParseWithClaims(token, claims, func(*gojwt.Token) (any, error) {
		return []byte(testSecret), nil
	})
	if err != nil {
		t.Fatalf("ParseWithClaims: %v", err)
	}

	if alg := parsed.Method.Alg(); alg != "HS256" {
		t.Errorf("alg = %q, want HS256", alg)
	}
	if claims.Subject != testUserId {
		t.Errorf("sub = %q, want %q", claims.Subject, testUserId)
	}
	if claims.Issuer != issuer {
		t.Errorf("iss = %q, want %q", claims.Issuer, issuer)
	}
	if len(claims.Audience) != 1 || claims.Audience[0] != issuer {
		t.Errorf("aud = %v, want [%s]", claims.Audience, issuer)
	}
	if claims.ID == "" {
		t.Error("jti is empty")
	}
	if claims.IssuedAt == nil || claims.IssuedAt.Before(before) {
		t.Errorf("iat = %v, want at or after %v", claims.IssuedAt, before)
	}
	if claims.ExpiresAt == nil {
		t.Fatal("exp is missing")
	}
	if got := claims.ExpiresAt.Sub(claims.IssuedAt.Time); got != 15*time.Minute {
		t.Errorf("exp - iat = %v, want 15m", got)
	}
}

func TestGenerateTokenUniqueIds(t *testing.T) {
	s := newTestService(t, time.Hour)
	a, _ := s.GenerateToken(testUserId)
	b, _ := s.GenerateToken(testUserId)
	if a == b {
		t.Error("two tokens for the same user are identical; jti should differ")
	}
}

func TestGetUserIdFromTokenRoundTrip(t *testing.T) {
	s := newTestService(t, time.Hour)
	token, err := s.GenerateToken(testUserId)
	if err != nil {
		t.Fatalf("GenerateToken: %v", err)
	}
	got, err := s.GetUserIdFromToken(token)
	if err != nil {
		t.Fatalf("GetUserIdFromToken: %v", err)
	}
	if got != testUserId {
		t.Errorf("user ID = %q, want %q", got, testUserId)
	}
}

func TestGetUserIdFromTokenRejects(t *testing.T) {
	s := newTestService(t, time.Hour)
	secret := []byte(testSecret)

	tests := []struct {
		name  string
		token func(t *testing.T) string
	}{
		{"empty string", func(*testing.T) string { return "" }},
		{"garbage", func(*testing.T) string { return "not.a.token" }},
		{"other secret", func(t *testing.T) string {
			return sign(t, gojwt.SigningMethodHS256, []byte(strings.Repeat("x", 32)), validClaims())
		}},
		{"alg none", func(t *testing.T) string {
			return sign(t, gojwt.SigningMethodNone, gojwt.UnsafeAllowNoneSignatureType, validClaims())
		}},
		{"other HMAC algorithm", func(t *testing.T) string {
			return sign(t, gojwt.SigningMethodHS512, secret, validClaims())
		}},
		{"expired", func(t *testing.T) string {
			c := validClaims()
			c.ExpiresAt = gojwt.NewNumericDate(time.Now().Add(-time.Minute))
			return sign(t, gojwt.SigningMethodHS256, secret, c)
		}},
		{"no expiration", func(t *testing.T) string {
			c := validClaims()
			c.ExpiresAt = nil
			return sign(t, gojwt.SigningMethodHS256, secret, c)
		}},
		{"issued in the future", func(t *testing.T) string {
			c := validClaims()
			c.IssuedAt = gojwt.NewNumericDate(time.Now().Add(time.Hour))
			return sign(t, gojwt.SigningMethodHS256, secret, c)
		}},
		{"other issuer", func(t *testing.T) string {
			c := validClaims()
			c.Issuer = "someone-else"
			return sign(t, gojwt.SigningMethodHS256, secret, c)
		}},
		{"other audience", func(t *testing.T) string {
			c := validClaims()
			c.Audience = gojwt.ClaimStrings{"someone-else"}
			return sign(t, gojwt.SigningMethodHS256, secret, c)
		}},
		{"no subject", func(t *testing.T) string {
			c := validClaims()
			c.Subject = ""
			return sign(t, gojwt.SigningMethodHS256, secret, c)
		}},
		{"tampered payload", func(t *testing.T) string {
			token := sign(t, gojwt.SigningMethodHS256, secret, validClaims())
			parts := strings.Split(token, ".")
			other := sign(t, gojwt.SigningMethodHS256, []byte(strings.Repeat("x", 32)), func() gojwt.RegisteredClaims {
				c := validClaims()
				c.Subject = "01a1551e-0000-7000-8000-000000000000"
				return c
			}())
			parts[1] = strings.Split(other, ".")[1]
			return strings.Join(parts, ".")
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := s.GetUserIdFromToken(tt.token(t))
			if err == nil {
				t.Error("token accepted, want an error")
			}
			if got != "" {
				t.Errorf("user ID = %q, want empty", got)
			}
		})
	}
}
