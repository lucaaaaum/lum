package reading

// Status is where a user stands with a Document they read.
type Status string

const (
	StatusWantToRead Status = "want_to_read"
	StatusReading    Status = "reading"
	StatusRead       Status = "read"
	// StatusAbandoned is only ever chosen by the user, since stopping reading
	// looks the same as pausing.
	StatusAbandoned Status = "abandoned"
)

func (Status) Values() []string {
	return []string{
		string(StatusWantToRead),
		string(StatusReading),
		string(StatusRead),
		string(StatusAbandoned),
	}
}

// MaxRating is the highest rating, five stars counted in half stars, so a
// rating is a whole number from 1 to MaxRating.
const MaxRating = 10

// Progressed is the status a reading takes once the reader saves a position:
// opening a book not yet started marks it as being read, and reaching its end
// marks it as read. A status the user chose otherwise stays, so rereading a
// book never takes back that it was read.
func Progressed(current *Status, totalProgression float64) *Status {
	next := current
	switch {
	case totalProgression >= 1:
		next = new(StatusRead)
	case current == nil || *current == StatusWantToRead:
		next = new(StatusReading)
	}
	return next
}
