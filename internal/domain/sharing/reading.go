package sharing

// ReadingVisibility says whether the users of an instance may see one
// another's readings: the status, rating and progress of a Document they see.
// The position, the passage and the dates of a reading stay with its reader
// whatever the policy.
type ReadingVisibility string

const (
	// ReadingVisibilityUserChoice follows each reading's own visibility.
	ReadingVisibilityUserChoice ReadingVisibility = "user_choice"
	// ReadingVisibilityPrivate keeps every reading to its reader.
	ReadingVisibilityPrivate ReadingVisibility = "private"
)

func (ReadingVisibility) Values() []string {
	return []string{
		string(ReadingVisibilityUserChoice),
		string(ReadingVisibilityPrivate),
	}
}
