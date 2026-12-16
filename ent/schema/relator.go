package schema

import (
	"fmt"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"

	"lum/internal/domain/catalog"
)

// relatorCodeField keeps the MARC relator code a file declared when the
// contribution's level has no role for it, so that a designer ("dsr")
// recorded as a contributor is not lost. It defaults to "" rather than NULL
// because it is part of the unique index, which NULLs would bypass.
func relatorCodeField() ent.Field {
	return field.String("relator_code").
		MaxLen(3).
		Default("").
		Validate(validateRelatorCode)
}

func validateRelatorCode(code string) error {
	if code != "" && !catalog.IsRelatorCode(code) {
		return fmt.Errorf("%q is not a MARC relator code", code)
	}
	return nil
}
