package identifiers

import (
	"errors"
	"testing"
)

func TestNormalizeISBN(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		want    string
		wantErr error
	}{
		{"ISBN-13 with hyphens", "978-85-359-0277-8", "9788535902778", nil},
		{"ISBN-13 with spaces", "979 10 90636 07 1", "9791090636071", nil},
		{"ISBN-10 with X as check digit", "0-8044-2957-X", "9780804429573", nil},
		{"ISBN-10 with a lowercase x", "080442957x", "9780804429573", nil},
		{"ISBN-10 with X before the end", "08044X9575", "", ErrInvalidISBN},
		{"ISBN-10 with a letter", "85A5902775", "", ErrInvalidISBN},
		{"ISBN-10 with a wrong check digit", "8535902776", "", ErrInvalidISBN},
		{"ISBN-13 with a letter", "978853590277A", "", ErrInvalidISBN},
		{"ISBN-13 without the book prefix", "9771234567003", "", ErrInvalidISBN},
		{"ISBN-13 with a wrong check digit", "9788535902779", "", ErrInvalidISBN},
		{"too short", "978853590", "", ErrInvalidISBN},
		{"empty", "", "", ErrInvalidISBN},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := NormalizeISBN(test.value)
			if !errors.Is(err, test.wantErr) || got != test.want {
				t.Errorf("NormalizeISBN(%q) = %q, %v; want %q, %v", test.value, got, err, test.want, test.wantErr)
			}
		})
	}
}

func TestNormalizeISSN(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		want    string
		wantErr error
	}{
		{"with its hyphen", "0378-4371", "0378-4371", nil},
		{"with X as check digit", "2434-561x", "2434-561X", nil},
		{"with X before the end", "2434X561", "", ErrInvalidISSN},
		{"with a letter", "03A84371", "", ErrInvalidISSN},
		{"with a wrong check digit", "0378-4372", "", ErrInvalidISSN},
		{"too long", "0378-43710", "", ErrInvalidISSN},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := NormalizeISSN(test.value)
			if !errors.Is(err, test.wantErr) || got != test.want {
				t.Errorf("NormalizeISSN(%q) = %q, %v; want %q, %v", test.value, got, err, test.want, test.wantErr)
			}
		})
	}
}
