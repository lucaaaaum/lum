package sharing

// Visibility says who besides its owner may see something a user keeps: a
// Document, or the account itself.
type Visibility string

const (
	// Private is seen by its owner alone.
	Private Visibility = "private"
	// Public is seen by every user of the instance, never by anonymous visitors.
	Public Visibility = "public"
)

func (Visibility) Values() []string {
	return []string{
		string(Private),
		string(Public),
	}
}
