package display

// ColorScheme is whether the interface is drawn light or dark. It follows
// the device by default, and the user may fix it either way (DESIGN.md R20).
type ColorScheme string

const (
	// ColorSchemeSystem follows the device's light or dark setting.
	ColorSchemeSystem ColorScheme = "system"
	ColorSchemeLight  ColorScheme = "light"
	ColorSchemeDark   ColorScheme = "dark"
)

func (ColorScheme) Values() []string {
	return []string{string(ColorSchemeSystem), string(ColorSchemeLight), string(ColorSchemeDark)}
}
