package documents

import (
	"reflect"
	"strings"
	"testing"

	"lum/internal/domain/catalog"
	documentsdomain "lum/internal/domain/documents"
	"lum/internal/domain/identifiers"
)

// The OpenAPI document lists enum values from struct tags, which must name
// exactly the values the domain accepts.
func TestEnumTagsMatchTheDomain(t *testing.T) {
	tests := []struct {
		dto    any
		field  string
		values []string
	}{
		{WorkContributionDto{}, "Role", catalog.WorkRole("").Values()},
		{ExpressionContributionDto{}, "Role", catalog.ExpressionRole("").Values()},
		{ManifestationContributionDto{}, "Role", catalog.ManifestationRole("").Values()},
		{IdentifierDto{}, "Scheme", identifiers.Scheme("").Values()},
		{PublicationDto{}, "Layout", documentsdomain.Layout("").Values()},
		{PublicationDto{}, "Direction", documentsdomain.Direction("").Values()},
		{ResourceDto{}, "Loading", documentsdomain.Loading("").Values()},
	}
	for _, tt := range tests {
		dtoType := reflect.TypeOf(tt.dto)
		field, _ := dtoType.FieldByName(tt.field)
		if got, want := field.Tag.Get("enum"), strings.Join(tt.values, ","); got != want {
			t.Errorf("%s.%s enum = %q, want %q", dtoType.Name(), tt.field, got, want)
		}
	}
}
