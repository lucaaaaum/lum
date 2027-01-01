// Package personaltokens holds the use cases of personal tokens: the secrets
// a user gives programs, such as AI assistants, so they act for them without
// their password.
package personaltokens

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"time"

	"github.com/google/uuid"

	"lum/ent"
	"lum/ent/personaltoken"
)

var (
	// ErrExpiryPassed is returned for a token that would be born expired.
	ErrExpiryPassed = errors.New("the expiry is not in the future")
	// ErrInvalid is returned for a secret that names no token working now. It
	// never says why, so a guess learns nothing.
	ErrInvalid = errors.New("the personal token is not valid")
)

const (
	// secretPrefix lets secret scanners, and people, tell a leaked token is
	// lum's.
	secretPrefix = "lum_"
	// secretBytes is the entropy of a secret: 256 bits, beyond any guessing.
	secretBytes = 32
	// usePrecision is how far behind LastUsedAt may be, so a program asking
	// many times in a row does not write to the database each time.
	usePrecision = time.Hour
)

// Create saves a token of user's and returns it with its secret. Only the
// secret's digest is stored, so this is the one moment it can be shown.
func Create(ctx context.Context, client *ent.Client, user *ent.User, label string, expiresAt *time.Time, now time.Time) (*ent.PersonalToken, string, error) {
	if expiresAt != nil {
		if !expiresAt.After(now) {
			return nil, "", ErrExpiryPassed
		}
		utc := expiresAt.UTC()
		expiresAt = &utc
	}
	secret := newSecret()
	created, err := client.PersonalToken.Create().
		SetUser(user).
		SetTokenHash(digestOf(secret)).
		SetLabel(label).
		SetNillableExpiresAt(expiresAt).
		Save(ctx)
	if err != nil {
		return nil, "", err
	}
	return created, secret, nil
}

func newSecret() string {
	secret := make([]byte, secretBytes)
	rand.Read(secret)
	return secretPrefix + base64.RawURLEncoding.EncodeToString(secret)
}

// A plain SHA-256 suffices, unlike for passwords: the secret is random and
// long, so there is no dictionary to try against the digest.
func digestOf(secret string) string {
	sum := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(sum[:])
}

// Find returns the token secret names when it works at now, and ErrInvalid
// otherwise.
func Find(ctx context.Context, client *ent.Client, secret string, now time.Time) (*ent.PersonalToken, error) {
	found, err := client.PersonalToken.Query().
		Where(
			personaltoken.TokenHash(digestOf(secret)),
			personaltoken.Or(personaltoken.ExpiresAtIsNil(), personaltoken.ExpiresAtGT(now)),
		).
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, ErrInvalid
	}
	return found, err
}

// UseIsStale says whether a use at now must be written down with Use.
func UseIsStale(token *ent.PersonalToken, now time.Time) bool {
	return token.LastUsedAt == nil || now.Sub(*token.LastUsedAt) >= usePrecision
}

// Use writes down that a program used the token at now. One deleted meanwhile
// is left alone.
func Use(ctx context.Context, client *ent.Client, tokenId uuid.UUID, now time.Time) error {
	return client.PersonalToken.Update().
		Where(personaltoken.ID(tokenId)).
		SetLastUsedAt(now).
		Exec(ctx)
}

// Delete takes a token of user's away from whoever holds it. Another user's
// is not found.
func Delete(ctx context.Context, client *ent.Client, user *ent.User, tokenId uuid.UUID) error {
	deleted, err := client.PersonalToken.Delete().
		Where(personaltoken.ID(tokenId), personaltoken.UserID(user.ID)).
		Exec(ctx)
	if err != nil {
		return err
	}
	if deleted == 0 {
		return &ent.NotFoundError{}
	}
	return nil
}
