package invitations

import (
	"reflect"
	"strings"
	"testing"

	"lum/internal/domain/auth"
)

func TestTheStatusEnumMatchesTheDomain(t *testing.T) {
	field, _ := reflect.TypeOf(InvitationDto{}).FieldByName("Status")
	if got, want := field.Tag.Get("enum"), strings.Join(auth.InvitationStatus("").Values(), ","); got != want {
		t.Errorf("status enum = %q, want %q", got, want)
	}
}
