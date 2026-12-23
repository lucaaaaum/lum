// Package keyboard holds the user's keyboard shortcuts: which keys they
// chose for the interface's actions, in place of the defaults.
package keyboard

import (
	"errors"
	"fmt"
	"regexp"
	"unicode"
	"unicode/utf8"
)

// Keys maps an action of the interface, such as contents, to the key or
// sequence of keys the user chose for it, such as "t", "g d" or "Alt+t".
// The interface names its actions and holds their defaults; lum keeps only
// what the user changed.
type Keys map[string]string

const (
	maxActions   = 100
	maxKeyLength = 40
)

var action = regexp.MustCompile(`^[a-z][a-z_]{0,39}$`)

// ErrInvalidKeys says a map of shortcuts cannot be saved.
var ErrInvalidKeys = errors.New("invalid keyboard shortcuts")

// Validate refuses names that are not an action's, empty or overlong keys
// and keys holding control characters, so what comes back to the interface
// is always a name and a key it can show.
func (k Keys) Validate() error {
	if len(k) > maxActions {
		return fmt.Errorf("%w: at most %d actions", ErrInvalidKeys, maxActions)
	}
	for name, keys := range k {
		if !action.MatchString(name) {
			return fmt.Errorf("%w: %q is not an action's name", ErrInvalidKeys, name)
		}
		if keys == "" || utf8.RuneCountInString(keys) > maxKeyLength {
			return fmt.Errorf("%w: the keys of %s take 1 to %d characters", ErrInvalidKeys, name, maxKeyLength)
		}
		for _, r := range keys {
			if unicode.IsControl(r) {
				return fmt.Errorf("%w: the keys of %s hold a control character", ErrInvalidKeys, name)
			}
		}
	}
	return nil
}
