package keyboard

import (
	"errors"
	"strings"
	"testing"
)

func TestKeysValidate(t *testing.T) {
	many := Keys{}
	for i := range maxActions + 1 {
		many[string([]rune{'a' + rune(i/26), 'a' + rune(i%26)})] = "x"
	}
	tests := []struct {
		name string
		keys Keys
		ok   bool
	}{
		{"none", nil, true},
		{"single keys", Keys{"contents": "t", "help": "?"}, true},
		{"a sequence", Keys{"go_documents": "g d"}, true},
		{"with a modifier", Keys{"contents": "Alt+t"}, true},
		{"not an action", Keys{"Contents!": "t"}, false},
		{"empty keys", Keys{"contents": ""}, false},
		{"overlong keys", Keys{"contents": strings.Repeat("t", maxKeyLength+1)}, false},
		{"a control character", Keys{"contents": "t\n"}, false},
		{"too many", many, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := test.keys.Validate()
			if test.ok && err != nil {
				t.Errorf("Validate() = %v, want nil", err)
			}
			if !test.ok && !errors.Is(err, ErrInvalidKeys) {
				t.Errorf("Validate() = %v, want ErrInvalidKeys", err)
			}
		})
	}
}
