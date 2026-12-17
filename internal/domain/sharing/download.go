package sharing

// DownloadPolicy says whether the users who see a Document may download its
// whole file, as opposed to reading it part by part. Its owner always may,
// whatever the policy, and the administrator gets no exception. It keeps the
// original file from leaving the instance, not its content from being copied:
// it is no DRM.
type DownloadPolicy string

const (
	DownloadAllowed   DownloadPolicy = "allowed"
	DownloadForbidden DownloadPolicy = "forbidden"
	// DownloadOwnerChoice follows each Document's own downloadable setting.
	DownloadOwnerChoice DownloadPolicy = "owner_choice"
)

func (DownloadPolicy) Values() []string {
	return []string{
		string(DownloadAllowed),
		string(DownloadForbidden),
		string(DownloadOwnerChoice),
	}
}

// Permits tells whether a viewer may download a Document they see.
func (policy DownloadPolicy) Permits(isOwner, downloadable bool) bool {
	switch {
	case isOwner:
		return true
	case policy == DownloadOwnerChoice:
		return downloadable
	default:
		return policy == DownloadAllowed
	}
}
