package argon

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
	"golang.org/x/text/secure/precis"

	"lum/internal/domain/hashing"
)

var _ hashing.HashService = (*ArgonHashService)(nil)

// ErrInvalidHash is returned when a stored hash is not a PHC-formatted
// Argon2id string.
var ErrInvalidHash = errors.New("invalid argon2id hash")

const (
	saltLen = 16
	keyLen  = 32
)

// ArgonHashService hashes passwords with Argon2id (RFC 9106) and stores them
// in the PHC string format:
//
//	$argon2id$v=19$m=19456,t=2,p=1$<salt>$<hash>
//
// The parameters travel inside the string, so they can be raised later
// without invalidating existing hashes. Passwords are normalized with the
// PRECIS OpaqueString profile (RFC 8265) first, so composed and decomposed
// accents match.
type ArgonHashService struct {
	memory  uint32 // KiB
	time    uint32
	threads uint8
}

// NewArgonHashService uses the OWASP Password Storage Cheat Sheet minimum:
// 19 MiB of memory, 2 passes, 1 lane.
func NewArgonHashService() *ArgonHashService {
	return &ArgonHashService{
		memory:  19 * 1024,
		time:    2,
		threads: 1,
	}
}

func (s *ArgonHashService) Hash(password string) (string, error) {
	normalized, err := precis.OpaqueString.String(password)
	if err != nil {
		return "", fmt.Errorf("invalid password: %w", err)
	}

	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key := argon2.IDKey([]byte(normalized), salt, s.time, s.memory, s.threads, keyLen)

	b64 := base64.RawStdEncoding
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, s.memory, s.time, s.threads,
		b64.EncodeToString(salt), b64.EncodeToString(key)), nil
}

// Verify reports whether password matches hash, using the parameters stored
// in the hash. A wrong password is (false, nil); a malformed hash is an error.
func (s *ArgonHashService) Verify(hash, password string) (bool, error) {
	memory, time, threads, salt, key, err := decode(hash)
	if err != nil {
		return false, err
	}
	normalized, err := precis.OpaqueString.String(password)
	if err != nil {
		return false, nil
	}
	got := argon2.IDKey([]byte(normalized), salt, time, memory, threads, uint32(len(key)))
	return subtle.ConstantTimeCompare(got, key) == 1, nil
}

func decode(hash string) (memory, time uint32, threads uint8, salt, key []byte, err error) {
	// "", "argon2id", "v=19", "m=…,t=…,p=…", salt, key
	parts := strings.Split(hash, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" {
		return 0, 0, 0, nil, nil, ErrInvalidHash
	}
	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return 0, 0, 0, nil, nil, ErrInvalidHash
	}
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &time, &threads); err != nil ||
		memory == 0 || time == 0 || threads == 0 {
		return 0, 0, 0, nil, nil, ErrInvalidHash
	}
	b64 := base64.RawStdEncoding
	if salt, err = b64.DecodeString(parts[4]); err != nil || len(salt) == 0 {
		return 0, 0, 0, nil, nil, ErrInvalidHash
	}
	if key, err = b64.DecodeString(parts[5]); err != nil || len(key) == 0 {
		return 0, 0, 0, nil, nil, ErrInvalidHash
	}
	return memory, time, threads, salt, key, nil
}
