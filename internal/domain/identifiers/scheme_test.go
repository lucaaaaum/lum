package identifiers

import (
	"errors"
	"testing"
)

func TestSchemeIsValid(t *testing.T) {
	tests := []struct {
		scheme Scheme
		want   bool
	}{
		{SchemeISBN, true},
		{SchemeGoodreads, true},
		{"ISBN", false},
		{"uuid", false},
		{"", false},
	}
	for _, test := range tests {
		if got := test.scheme.IsValid(); got != test.want {
			t.Errorf("Scheme(%q).IsValid() = %v, want %v", test.scheme, got, test.want)
		}
	}
}

func TestSchemeNormalize(t *testing.T) {
	tests := []struct {
		name    string
		scheme  Scheme
		value   string
		want    string
		wantErr error
	}{
		{"ISBN-10 becomes ISBN-13", SchemeISBN, "85-359-0277-5", "9788535902778", nil},
		{"invalid ISBN", SchemeISBN, "978-85-359-0277-1", "", ErrInvalidISBN},
		{"ISSN gets its hyphen", SchemeISSN, "03784371", "0378-4371", nil},
		{"invalid ISSN", SchemeISSN, "0378-4372", "", ErrInvalidISSN},
		{"no standard form", SchemeDOI, "10.1000/182", "10.1000/182", nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := test.scheme.Normalize(test.value)
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("Normalize(%q) error = %v, want %v", test.value, err, test.wantErr)
			}
			if got != test.want {
				t.Errorf("Normalize(%q) = %q, want %q", test.value, got, test.want)
			}
		})
	}
}
