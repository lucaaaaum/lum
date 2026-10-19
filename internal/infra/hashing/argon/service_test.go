package argon

import (
	"errors"
	"strings"
	"testing"
)

func TestHashFormat(t *testing.T) {
	s := NewArgonHashService()
	hash, err := s.Hash("correct horse battery staple")
	if err != nil {
		t.Fatalf("Hash: %v", err)
	}
	const prefix = "$argon2id$v=19$m=19456,t=2,p=1$"
	if !strings.HasPrefix(hash, prefix) {
		t.Errorf("hash = %q, want prefix %q", hash, prefix)
	}
	if parts := strings.Split(hash, "$"); len(parts) != 6 {
		t.Errorf("hash has %d parts, want 6", len(parts))
	}
}

func TestHashUsesRandomSalt(t *testing.T) {
	s := NewArgonHashService()
	a, _ := s.Hash("the same password twice")
	b, _ := s.Hash("the same password twice")
	if a == b {
		t.Error("two hashes of the same password are equal")
	}
}

func TestVerify(t *testing.T) {
	s := NewArgonHashService()
	hash, err := s.Hash("correct horse battery staple")
	if err != nil {
		t.Fatalf("Hash: %v", err)
	}

	tests := []struct {
		name     string
		password string
		want     bool
	}{
		{"correct password", "correct horse battery staple", true},
		{"wrong password", "wrong horse battery staple", false},
		{"different case", "Correct Horse Battery Staple", false},
		{"empty password", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := s.Verify(hash, tt.password)
			if err != nil {
				t.Fatalf("Verify: %v", err)
			}
			if got != tt.want {
				t.Errorf("Verify = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestVerifyNormalizesUnicode(t *testing.T) {
	s := NewArgonHashService()
	composed := "senha com acentuação é" // "ç", "ã" and "é" as single code points
	decomposed := "senha com acentuação é"
	hash, err := s.Hash(composed)
	if err != nil {
		t.Fatalf("Hash: %v", err)
	}
	got, err := s.Verify(hash, decomposed)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if !got {
		t.Error("decomposed form of the same password does not match")
	}
}

func TestVerifyUsesParametersFromHash(t *testing.T) {
	old := &ArgonHashService{memory: 8 * 1024, time: 1, threads: 1}
	hash, err := old.Hash("a password hashed long ago")
	if err != nil {
		t.Fatalf("Hash: %v", err)
	}
	if !strings.Contains(hash, "$m=8192,t=1,p=1$") {
		t.Fatalf("hash = %q, want the old parameters", hash)
	}
	got, err := NewArgonHashService().Verify(hash, "a password hashed long ago")
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if !got {
		t.Error("hash made with older parameters no longer verifies")
	}
}

func TestHashRejectsInvalidPassword(t *testing.T) {
	s := NewArgonHashService()
	for _, password := range []string{"", "control\x00character"} {
		if _, err := s.Hash(password); err == nil {
			t.Errorf("Hash(%q) succeeded, want an error", password)
		}
	}
}

func TestVerifyRejectsMalformedHash(t *testing.T) {
	s := NewArgonHashService()
	tests := []struct {
		name string
		hash string
	}{
		{"empty", ""},
		{"plain text", "not a hash"},
		{"bcrypt", "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy"},
		{"argon2i variant", "$argon2i$v=19$m=19456,t=2,p=1$c2FsdHNhbHRzYWx0c2FsdA$aGFzaA"},
		{"wrong version", "$argon2id$v=16$m=19456,t=2,p=1$c2FsdHNhbHRzYWx0c2FsdA$aGFzaA"},
		{"bad parameters", "$argon2id$v=19$m=x,t=2,p=1$c2FsdHNhbHRzYWx0c2FsdA$aGFzaA"},
		{"zero memory", "$argon2id$v=19$m=0,t=2,p=1$c2FsdHNhbHRzYWx0c2FsdA$aGFzaA"},
		{"bad salt", "$argon2id$v=19$m=19456,t=2,p=1$!!!$aGFzaA"},
		{"empty key", "$argon2id$v=19$m=19456,t=2,p=1$c2FsdHNhbHRzYWx0c2FsdA$"},
		{"missing part", "$argon2id$v=19$m=19456,t=2,p=1$c2FsdHNhbHRzYWx0c2FsdA"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := s.Verify(tt.hash, "any password at all")
			if !errors.Is(err, ErrInvalidHash) {
				t.Errorf("Verify error = %v, want ErrInvalidHash", err)
			}
			if got {
				t.Error("Verify = true for a malformed hash")
			}
		})
	}
}
