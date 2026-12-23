package reader

import (
	"reflect"
	"strings"
	"testing"

	"lum/internal/domain/reader"
)

func TestEnumTagsMatchTheDomain(t *testing.T) {
	for _, tagged := range []struct {
		dto    any
		values []string
	}{
		{ProfileFlowDto{}, reader.Flow("").Values()},
		{ProfileWheelPagingDto{}, reader.WheelPaging("").Values()},
		{ProfileTypefaceDto{}, reader.Typeface("").Values()},
		{ProfileTextAlignDto{}, reader.TextAlign("").Values()},
		{ProfilePaletteDto{}, reader.Palette("").Values()},
	} {
		dto := reflect.TypeOf(tagged.dto)
		value, _ := dto.FieldByName("Value")
		if got, want := value.Tag.Get("enum"), strings.Join(tagged.values, ","); got != want {
			t.Errorf("%s enum = %q, want %q", dto.Name(), got, want)
		}
	}
}
