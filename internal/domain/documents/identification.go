package documents

import (
	"context"
	"slices"
)

// PublicationFinder lets a person find a publication in an external catalog
// and choose it, where MetadataSource guesses it from what a file says. Its
// methods return ErrNotFound for an id the catalog does not have, and an empty
// page for a search that finds nothing.
type PublicationFinder interface {
	// Search finds publications by what a person types: words of the title and
	// the author, an ISBN, or the catalog's own id or address.
	Search(ctx context.Context, text string, offset, limit int) (*Candidates, error)
	// Editions lists the editions of a work Search found.
	Editions(ctx context.Context, workId string, offset, limit int) (*Candidates, error)
	// Fetch reads all the catalog knows of a candidate.
	Fetch(ctx context.Context, id string) (*Metadata, error)
}

// Candidates is a page of what a PublicationFinder found.
type Candidates struct {
	Total int
	Items []Candidate
}

// CandidateKind tells a work, which any of its editions may be chosen for,
// from one edition of it.
type CandidateKind string

const (
	CandidateWork    CandidateKind = "work"
	CandidateEdition CandidateKind = "edition"
)

func (CandidateKind) Values() []string {
	return []string{string(CandidateWork), string(CandidateEdition)}
}

// Candidate is a publication a Document may be, with what tells it from the
// others.
type Candidate struct {
	Id       string
	Kind     CandidateKind
	Title    string
	Subtitle string
	Authors  []string
	// Date is an EDTF date: an edition's publication, or a work's first.
	Date      string
	Publisher string
	Languages []string
	ISBN      string
	// EditionCount is how many editions the catalog has of a work, or 0 when
	// it did not say.
	EditionCount int
	// Url is the candidate's page in the catalog, for a person to check it.
	Url string
}

// CompleteFromFile adds to the publication a person chose what its file
// knows better. The file's language, blurb and accessibility are about the
// very text it holds; the rest of its metadata may be what hid the
// publication, so it counts only when both name the same edition. Both must
// be clean.
func (m *Metadata) CompleteFromFile(file Metadata) {
	m.Accessibility = file.Accessibility
	if len(m.Languages) == 0 {
		m.Languages = file.Languages
	}
	if m.Description == "" && file.Description != "" {
		m.Description = file.Description
		m.DescriptionSource = DescriptionFromFile
	}
	if !m.sharesIdentifierWith(file) {
		return
	}
	hadContributors := len(m.Contributors) > 0
	m.FillMissingProperties(file)
	if hadContributors {
		m.addContributorsOtherThanAuthors(file.Contributors)
	}
}

func (m *Metadata) sharesIdentifierWith(other Metadata) bool {
	return slices.ContainsFunc(m.Identifiers, func(id Identifier) bool {
		return slices.Contains(other.Identifiers, id)
	})
}

// Catalogs often leave out translators and illustrators, whom the file
// credits.
func (m *Metadata) addContributorsOtherThanAuthors(contributors []Contributor) {
	for _, c := range contributors {
		c.Roles = slices.DeleteFunc(slices.Clone(c.Roles), func(r Role) bool { return r.Value == "aut" })
		if len(c.Roles) > 0 {
			m.Contributors = append(m.Contributors, c)
		}
	}
}
