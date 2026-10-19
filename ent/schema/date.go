package schema

import (
	"context"
	"fmt"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"entgo.io/ent/schema/mixin"
	"github.com/sfomuseum/go-edtf"
	"github.com/sfomuseum/go-edtf/parser"
)

// edtfMaxLen bounds EDTF strings; sets and intervals can get long.
const edtfMaxLen = 100

// validateEDTF accepts dates in the Extended Date/Time Format (ISO 8601-2),
// levels 0 to 2: "1954", "1954-07-29", "1564?", "1564~", "156X", "1564/1616"…
// Bibliographic dates use EDTF strings instead of time.Time because they are
// often partial, uncertain or approximate, and they are not points in time.
func validateEDTF(s string) error {
	// The parser accepts the bare "unknown" ("") and "open" ("..") markers,
	// which only make sense inside an interval; leave the field unset instead.
	if s == edtf.UNKNOWN || s == edtf.OPEN || !parser.IsValid(s) {
		return fmt.Errorf("invalid EDTF date %q", s)
	}
	return nil
}

// edtfSortKey returns a sortable value for an EDTF date: the Unix time of its
// earliest possible instant, or of its latest one when the start is open or
// unknown ("/1616"). It reports false when no bound can be computed.
func edtfSortKey(s string) (int64, bool) {
	d, err := parser.ParseString(s)
	if err != nil {
		return 0, false
	}
	if t, err := d.Lower(); err == nil && t != nil {
		return t.Unix(), true
	}
	if t, err := d.Upper(); err == nil && t != nil {
		return t.Unix(), true
	}
	return 0, false
}

// EDTFDateMixin adds an optional EDTF date field named Name, plus an indexed
// "<Name>_sort" column that a hook keeps in sync, so the date can be sorted
// and range-queried. Never set the sort column directly.
type EDTFDateMixin struct {
	mixin.Schema
	Name    string
	Comment string
}

func (m EDTFDateMixin) sortName() string {
	return m.Name + "_sort"
}

// Fields of the EDTFDateMixin.
func (m EDTFDateMixin) Fields() []ent.Field {
	return []ent.Field{
		field.String(m.Name).
			MaxLen(edtfMaxLen).
			Validate(validateEDTF).
			Optional().
			Comment(m.Comment),
		field.Int64(m.sortName()).
			Optional().
			Nillable().
			Comment("Derived from " + m.Name + " by a hook; Unix time of its earliest bound."),
	}
}

// Indexes of the EDTFDateMixin.
func (m EDTFDateMixin) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields(m.sortName()),
	}
}

// Hooks of the EDTFDateMixin.
func (m EDTFDateMixin) Hooks() []ent.Hook {
	return []ent.Hook{
		func(next ent.Mutator) ent.Mutator {
			return ent.MutateFunc(func(ctx context.Context, mut ent.Mutation) (ent.Value, error) {
				if v, ok := mut.Field(m.Name); ok {
					if key, ok := edtfSortKey(v.(string)); ok {
						if err := mut.SetField(m.sortName(), key); err != nil {
							return nil, err
						}
					} else if !mut.Op().Is(ent.OpCreate) {
						if err := mut.ClearField(m.sortName()); err != nil {
							return nil, err
						}
					}
				} else if mut.FieldCleared(m.Name) {
					if err := mut.ClearField(m.sortName()); err != nil {
						return nil, err
					}
				}
				return next.Mutate(ctx, mut)
			})
		},
	}
}
