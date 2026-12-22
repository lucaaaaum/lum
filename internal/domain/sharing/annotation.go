package sharing

// AnnotationVisibility says whether the users of an instance may see one
// another's highlights and notes on the Documents they see. Bookmarks stay
// with their owner whatever the policy.
type AnnotationVisibility string

const (
	// AnnotationVisibilityUserChoice follows each annotation's own visibility.
	AnnotationVisibilityUserChoice AnnotationVisibility = "user_choice"
	// AnnotationVisibilityPrivate keeps every annotation to who made it.
	AnnotationVisibilityPrivate AnnotationVisibility = "private"
)

func (AnnotationVisibility) Values() []string {
	return []string{
		string(AnnotationVisibilityUserChoice),
		string(AnnotationVisibilityPrivate),
	}
}
