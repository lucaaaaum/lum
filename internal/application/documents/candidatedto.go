package documents

import "lum/internal/domain/documents"

type CandidateDto struct {
	Source       documents.MetadataSourceName `json:"source" enum:"openlibrary" doc:"The metadata source it was found in"`
	Id           string                       `json:"id" doc:"The id the source gives it"`
	Kind         documents.CandidateKind      `json:"kind" enum:"work,edition" doc:"Whether it is one edition, or a work with every edition of it"`
	Title        string                       `json:"title" doc:"Title, as the source gives it"`
	Subtitle     string                       `json:"subtitle,omitempty" doc:"Subtitle, as the source gives it"`
	Authors      []string                     `json:"authors,omitempty" doc:"Names of the authors; absent when the source did not say, as in a list of the editions of a work"`
	Date         string                       `json:"date,omitempty" doc:"When the edition was published, or the work first was (EDTF, ISO 8601-2)"`
	Publisher    string                       `json:"publisher,omitempty" doc:"Publisher of the edition"`
	Languages    []string                     `json:"languages,omitempty" doc:"Languages of the edition's text (BCP 47 tags)"`
	Isbn         string                       `json:"isbn,omitempty" doc:"ISBN-13 of the edition"`
	EditionCount int                          `json:"edition_count,omitempty" doc:"How many editions of the work the source has; absent when it did not say"`
	Url          string                       `json:"url" format:"uri" doc:"Its page at the source"`
}

func FromCandidates(source documents.MetadataSourceName, candidates []documents.Candidate) []CandidateDto {
	dtos := make([]CandidateDto, len(candidates))
	for i, c := range candidates {
		dtos[i] = CandidateDto{
			Source:       source,
			Id:           c.Id,
			Kind:         c.Kind,
			Title:        c.Title,
			Subtitle:     c.Subtitle,
			Authors:      c.Authors,
			Date:         c.Date,
			Publisher:    c.Publisher,
			Languages:    c.Languages,
			Isbn:         c.ISBN,
			EditionCount: c.EditionCount,
			Url:          c.Url,
		}
	}
	return dtos
}
