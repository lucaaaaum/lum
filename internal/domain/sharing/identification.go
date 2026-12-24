package sharing

// IdentificationPolicy says who may tell lum which publication a Document is,
// among the users who see it. Under every policy, a user who does not see a
// Document cannot identify it, the administrator included.
type IdentificationPolicy string

const (
	// IdentificationAdmin leaves it to the administrator, owners excluded.
	IdentificationAdmin IdentificationPolicy = "admin"
	// IdentificationOwner leaves it to each Document's owner.
	IdentificationOwner IdentificationPolicy = "owner"
	// IdentificationOwnerChoice lets each owner open their Documents to the
	// others who see them.
	IdentificationOwnerChoice IdentificationPolicy = "owner_choice"
	// IdentificationEveryone lets whoever sees a Document identify it.
	IdentificationEveryone IdentificationPolicy = "everyone"
)

func (IdentificationPolicy) Values() []string {
	return []string{
		string(IdentificationAdmin),
		string(IdentificationOwner),
		string(IdentificationOwnerChoice),
		string(IdentificationEveryone),
	}
}

// Permits tells whether a viewer may identify a Document they see.
func (policy IdentificationPolicy) Permits(isAdmin, isOwner, othersMayIdentify bool) bool {
	switch policy {
	case IdentificationAdmin:
		return isAdmin
	case IdentificationOwner:
		return isOwner
	case IdentificationOwnerChoice:
		return isOwner || othersMayIdentify
	default:
		return policy == IdentificationEveryone
	}
}
