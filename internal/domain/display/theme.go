package display

// Theme is the look the interface takes: its materials, depth and type. It
// never changes the layout, so every theme shows the same screens in the
// same places (DESIGN.md R21).
type Theme string

const (
	// ThemePaper is the default look: paper on one scale of elevation, a
	// single light from above and glass only on the floating bars.
	ThemePaper Theme = "paper"
	// ThemeDesk is the card-catalog desk: felt, folder tabs and catalog cards.
	ThemeDesk Theme = "desk"
	// ThemeCabinet is the reading cabinet: a bookcase of oak by day and
	// walnut at night, stitched leather and paper labels.
	ThemeCabinet Theme = "cabinet"
	// ThemePlain is the flat look lum had before its themes, offered for a
	// while to whoever prefers it (DESIGN.md R31).
	ThemePlain Theme = "plain"
)

func (Theme) Values() []string {
	return []string{string(ThemePaper), string(ThemeDesk), string(ThemeCabinet), string(ThemePlain)}
}
