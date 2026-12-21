package reader

import (
	"reflect"
	"strings"
	"testing"

	"lum/internal/domain/reader"
)

func TestEnumTagsMatchTheDomain(t *testing.T) {
	value, _ := reflect.TypeOf(ProfileFlowDto{}).FieldByName("Value")
	if got, want := value.Tag.Get("enum"), strings.Join(reader.Flow("").Values(), ","); got != want {
		t.Errorf("flow enum = %q, want %q", got, want)
	}
	wheel, _ := reflect.TypeOf(ProfileWheelPagingDto{}).FieldByName("Value")
	if got, want := wheel.Tag.Get("enum"), strings.Join(reader.WheelPaging("").Values(), ","); got != want {
		t.Errorf("wheel paging enum = %q, want %q", got, want)
	}
}
