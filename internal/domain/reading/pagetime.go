package reading

// A page looked at for less than this was turned past, not read, and one
// looked at longer than the cap was left open: KOReader's statistics count
// time per page between the same two bounds, so a reader who stepped away
// does not make a page look long.
const (
	MinPageSeconds = 5
	MaxPageSeconds = 120
)

// CountedSeconds tells how much of the time a page stayed on the screen counts
// as reading it, and whether it counts at all.
func CountedSeconds(seconds int) (int, bool) {
	if seconds < MinPageSeconds {
		return 0, false
	}
	return min(seconds, MaxPageSeconds), true
}
