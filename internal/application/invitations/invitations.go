// Package invitations holds the use cases of invitation links: creating them,
// checking and redeeming them on registration, revoking them, and which of
// them each user sees.
package invitations

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"slices"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/google/uuid"

	"lum/ent"
	"lum/ent/invitation"
	"lum/ent/predicate"
	"lum/ent/user"
	"lum/internal/domain/auth"
)

var (
	// ErrNotAllowed is returned when the registration policy accepts no
	// invitation from the user who tries to create one.
	ErrNotAllowed = errors.New("the registration policy accepts no invitation from this user")
	// ErrExpiryPassed is returned for an invitation that would be born
	// expired.
	ErrExpiryPassed = errors.New("the expiry is not in the future")
	// ErrInvalid is returned for a token that names no invitation admitting
	// anyone now. It never says why, so a guess learns nothing.
	ErrInvalid = errors.New("the invitation is not valid")
)

// tokenBytes is the entropy of a link's secret: 256 bits, beyond any guessing.
const tokenBytes = 32

// NewInvitation is what creating an invitation takes; every field is optional.
type NewInvitation struct {
	Label     *string
	ExpiresAt *time.Time
	MaxUses   *int
}

// Create saves an invitation from creator and returns it with its token, the
// secret the link carries. Only the token's digest is stored, so this is the
// one moment the token can be shown.
func Create(ctx context.Context, client *ent.Client, creator *ent.User, policy auth.Registration, invitation NewInvitation, now time.Time) (*ent.Invitation, string, error) {
	if !policy.AcceptsInvitationsFrom(creator.Role) {
		return nil, "", ErrNotAllowed
	}
	if invitation.ExpiresAt != nil && !invitation.ExpiresAt.After(now) {
		return nil, "", ErrExpiryPassed
	}
	token, err := newToken()
	if err != nil {
		return nil, "", err
	}
	var expiresAt *time.Time
	if invitation.ExpiresAt != nil {
		utc := invitation.ExpiresAt.UTC()
		expiresAt = &utc
	}
	created, err := client.Invitation.Create().
		SetCreator(creator).
		SetTokenHash(digestOf(token)).
		SetNillableLabel(invitation.Label).
		SetNillableExpiresAt(expiresAt).
		SetNillableMaxUses(invitation.MaxUses).
		Save(ctx)
	if err != nil {
		return nil, "", err
	}
	created.Edges.Creator = creator
	return created, token, nil
}

func newToken() (string, error) {
	secret := make([]byte, tokenBytes)
	if _, err := rand.Read(secret); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(secret), nil
}

// A plain SHA-256 suffices, unlike for passwords: the token is random and
// long, so there is no dictionary to try against the digest.
func digestOf(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// Redeem counts one more use of the invitation token names, which must admit
// someone now, and returns it. Run it in the write unit that creates the
// account, so a failed registration gives the use back.
func Redeem(ctx context.Context, client *ent.Client, token string, policy auth.Registration, now time.Time) (*ent.Invitation, error) {
	found, err := Check(ctx, client, token, policy, now)
	if err != nil {
		return nil, err
	}
	return found.Update().AddUseCount(1).Save(ctx)
}

// Check returns the invitation token names when it admits someone now, and
// ErrInvalid otherwise.
func Check(ctx context.Context, client *ent.Client, token string, policy auth.Registration, now time.Time) (*ent.Invitation, error) {
	found, err := client.Invitation.Query().
		Where(invitation.TokenHash(digestOf(token)), Valid(policy, now)).
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, ErrInvalid
	}
	return found, err
}

// Valid keeps the invitations that admit someone at now under policy, the
// query form of auth.Invitation.Status being InvitationValid.
func Valid(policy auth.Registration, now time.Time) predicate.Invitation {
	return invitation.And(
		invitation.RevokedAtIsNil(),
		invitation.Or(invitation.ExpiresAtIsNil(), invitation.ExpiresAtGT(now)),
		invitation.Or(invitation.MaxUsesIsNil(), belowMaxUses()),
		invitation.HasCreatorWith(user.RoleIn(acceptedRoles(policy)...)),
	)
}

func belowMaxUses() predicate.Invitation {
	return func(s *sql.Selector) {
		s.Where(sql.ColumnsLT(s.C(invitation.FieldUseCount), s.C(invitation.FieldMaxUses)))
	}
}

func acceptedRoles(policy auth.Registration) []auth.Role {
	var roles []auth.Role
	for _, role := range auth.Role("").Values() {
		if policy.AcceptsInvitationsFrom(auth.Role(role)) {
			roles = append(roles, auth.Role(role))
		}
	}
	return slices.Clip(roles)
}

// VisibleTo keeps the invitations viewer may see and revoke: their own, and
// every one for the administrator.
func VisibleTo(viewer *ent.User) predicate.Invitation {
	if viewer.Role == auth.RoleAdmin {
		return func(*sql.Selector) {}
	}
	return invitation.CreatorID(viewer.ID)
}

// Revoke withdraws the invitation for good, keeping it so its creator still
// sees it and the accounts it admitted. Revoking one already revoked keeps the
// first date. An invitation viewer may not see is not found.
func Revoke(ctx context.Context, client *ent.Client, viewer *ent.User, id uuid.UUID, now time.Time) error {
	found, err := client.Invitation.Query().
		Where(invitation.ID(id), VisibleTo(viewer)).
		Only(ctx)
	if err != nil {
		return err
	}
	if found.RevokedAt != nil {
		return nil
	}
	return found.Update().SetRevokedAt(now).Exec(ctx)
}

// Domain converts the entity, whose creator must be loaded, into what decides
// its status.
func Domain(i *ent.Invitation) auth.Invitation {
	return auth.Invitation{
		CreatorRole: i.Edges.Creator.Role,
		RevokedAt:   i.RevokedAt,
		ExpiresAt:   i.ExpiresAt,
		MaxUses:     i.MaxUses,
		UseCount:    i.UseCount,
	}
}
