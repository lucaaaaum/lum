package identifiers

import (
	"errors"
	"strings"
)

// ErrInvalidISBN is returned for a malformed ISBN or one with a wrong check digit.
var ErrInvalidISBN = errors.New("invalid ISBN")

// ErrInvalidISSN is returned for a malformed ISSN or one with a wrong check digit.
var ErrInvalidISSN = errors.New("invalid ISSN")

// stripIdentifier removes the separators people type into identifiers.
func stripIdentifier(s string) string {
	return strings.ToUpper(strings.NewReplacer("-", "", " ", "").Replace(s))
}

// NormalizeISBN validates an ISBN-10 or ISBN-13 (ISO 2108) and returns it as
// ISBN-13 digits without hyphens, the form identifiers are stored in.
func NormalizeISBN(s string) (string, error) {
	s = stripIdentifier(s)
	switch len(s) {
	case 10:
		sum := 0
		for i, r := range s {
			var d int
			switch {
			case r >= '0' && r <= '9':
				d = int(r - '0')
			case r == 'X' && i == 9:
				d = 10
			default:
				return "", ErrInvalidISBN
			}
			sum += d * (10 - i)
		}
		if sum%11 != 0 {
			return "", ErrInvalidISBN
		}
		body := "978" + s[:9]
		return body + string(rune('0'+isbn13CheckDigit(body))), nil
	case 13:
		for _, r := range s {
			if r < '0' || r > '9' {
				return "", ErrInvalidISBN
			}
		}
		if !strings.HasPrefix(s, "978") && !strings.HasPrefix(s, "979") {
			return "", ErrInvalidISBN
		}
		if int(s[12]-'0') != isbn13CheckDigit(s[:12]) {
			return "", ErrInvalidISBN
		}
		return s, nil
	}
	return "", ErrInvalidISBN
}

// isbn13CheckDigit computes the ISBN-13 (EAN-13) check digit of 12 digits.
func isbn13CheckDigit(body string) int {
	sum := 0
	for i, r := range body {
		w := 1
		if i%2 == 1 {
			w = 3
		}
		sum += int(r-'0') * w
	}
	return (10 - sum%10) % 10
}

// NormalizeISSN validates an ISSN (ISO 3297) and returns it in its standard
// "NNNN-NNNC" form.
func NormalizeISSN(s string) (string, error) {
	s = stripIdentifier(s)
	if len(s) != 8 {
		return "", ErrInvalidISSN
	}
	sum := 0
	for i, r := range s {
		var d int
		switch {
		case r >= '0' && r <= '9':
			d = int(r - '0')
		case r == 'X' && i == 7:
			d = 10
		default:
			return "", ErrInvalidISSN
		}
		sum += d * (8 - i)
	}
	if sum%11 != 0 {
		return "", ErrInvalidISSN
	}
	return s[:4] + "-" + s[4:], nil
}
