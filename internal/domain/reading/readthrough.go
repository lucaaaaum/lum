package reading

import "time"

// Day is a calendar day where the user reads, an ISO 8601 date (2026-12-26).
// Days compare as strings, in order.
type Day string

const DayLen = len(time.DateOnly)

func DayOf(moment time.Time) Day {
	return Day(moment.Format(time.DateOnly))
}

func ValidateDay(day string) error {
	_, err := time.Parse(time.DateOnly, day)
	return err
}

// Stamps tells which days a change of status writes on a book's record, as a
// library stamped the slip of a book it lent.
type Stamps struct {
	Start  bool
	Finish bool
}

// StampsOf tells what a reading moving from one status to another stamps.
// Taking a book up starts a new read-through unless one is still underway, so
// one abandoned goes on where it was, and one finished is read again.
func StampsOf(from, to *Status, underway bool) Stamps {
	if to == nil || from != nil && *from == *to {
		return Stamps{}
	}
	return Stamps{
		Start:  *to == StatusReading && !underway,
		Finish: *to == StatusRead,
	}
}
