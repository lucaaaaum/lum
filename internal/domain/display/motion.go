// Package display holds the user's preferences on how the interface draws
// itself, whatever its theme.
package display

// Motion says how much the interface moves: page turns, transitions and
// animated decorations. Reducing it serves readers whom motion makes dizzy
// or distracts (WCAG 2.3.3).
type Motion string

const (
	// MotionSystem follows the device's own setting (prefers-reduced-motion).
	MotionSystem Motion = "system"
	// MotionReduce keeps changes instant or short fades, whatever the device says.
	MotionReduce Motion = "reduce"
	// MotionFull animates, whatever the device says.
	MotionFull Motion = "full"
)

func (Motion) Values() []string {
	return []string{string(MotionSystem), string(MotionReduce), string(MotionFull)}
}
