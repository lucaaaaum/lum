package documents

import (
	"slices"
	"time"

	"github.com/google/uuid"

	"lum/ent"
	"lum/internal/domain/documents"
	"lum/internal/domain/sharing"
)

type DocumentDto struct {
	Id                uuid.UUID                `json:"id" doc:"Unique identifier of the document (UUIDv7)"`
	OwnerNote         string                   `json:"owner_note,omitempty" doc:"What the document's owner says of this copy, such as a missing page, to everyone who sees it"`
	Summaries         []BookSummaryDto         `json:"summaries,omitempty" doc:"What the book is about (MARC 520), as each source tells it, the edition's own first; only when a document is asked for by itself, never in a list"`
	OriginalFilename  string                   `json:"original_filename,omitempty" doc:"Name the file was uploaded with; absent when the upload had none"`
	Manifestation     *ManifestationSummaryDto `json:"manifestation,omitempty" doc:"Summary of the manifestation (edition) this document embodies; absent when uncataloged"`
	OwnerId           *uuid.UUID               `json:"owner_id,omitempty" doc:"User who owns the document; absent when it has no owner"`
	Visibility        sharing.Visibility       `json:"visibility" enum:"private,public" doc:"Who besides the owner sees the document: private (no one) or public (every user of the instance)"`
	Downloadable      bool                     `json:"downloadable" doc:"Whether those who see the document may download its whole file; applies only when the instance leaves the choice to owners (LUM_DOCUMENT_DOWNLOAD=owner_choice)"`
	CanDownload       bool                     `json:"can_download" doc:"Whether the user making the request may download the whole file, as the instance and the owner allow"`
	OthersMayIdentify bool                     `json:"others_may_identify" doc:"Whether the others who see the document may tell lum which publication it is; applies only when the instance leaves the choice to owners (LUM_DOCUMENT_IDENTIFICATION=owner_choice)"`
	CanIdentify       bool                     `json:"can_identify" doc:"Whether the user making the request may tell lum which publication the document is, as the instance and the owner allow; false while every metadata source is turned off"`
	Readable          bool                     `json:"readable" doc:"Whether lum's reader can show the document, part by part through its publication; independent of can_download"`
	File              FileDto                  `json:"file" doc:"File containing the document's contents"`
	Reading           *ReadingSummaryDto       `json:"reading,omitempty" doc:"The status, rating and progress of the user making the request; absent until they read the document or choose a status or rating"`
	CreatedAt         time.Time                `json:"created_at" doc:"When the document was added (RFC 3339, UTC)"`
	UpdatedAt         time.Time                `json:"updated_at" doc:"When the document was last changed (RFC 3339, UTC)"`
}

// Access is what a viewer may do with a Document they see.
type Access struct {
	Download bool
	Identify bool
	// Read is whether lum's reader supports the Document's format.
	Read bool
}

type BookSummaryDto struct {
	Text   string                      `json:"text" doc:"Plain text, its paragraphs apart by a blank line"`
	About  string                      `json:"about" enum:"edition,work" doc:"Whether it tells of this edition or of the work in general"`
	Source documents.DescriptionSource `json:"source,omitempty" enum:"file,openlibrary" doc:"Where it came from: the document's own file or an external catalog; absent when lum did not record it"`
}

type FileDto struct {
	MediaType string `json:"media_type" doc:"IANA media type detected from the contents (RFC 6838), e.g. application/epub+zip"`
	Size      int64  `json:"size" doc:"Size of the file in bytes"`
	Pages     int    `json:"pages,omitempty" doc:"How many pages the contents would have in print: those of a PDF or another fixed layout, or an estimate from the text; absent until lum counts them, soon after the upload, or when it cannot"`
}

// FromEntity needs the document's File loaded, its Manifestation as
// WithManifestationSummary loads it, and the viewer's Reading alone, as
// WithReadingOf loads it. access is what the viewer may do with it, which the
// Document alone cannot tell. File.path is never exposed: on a
// shared File it follows the oldest Document, so it would reveal another
// user's catalog choices.
func FromEntity(d *ent.Document, access Access) *DocumentDto {
	summary := manifestationSummaryOf(d)
	var reading *ReadingSummaryDto
	if len(d.Edges.Readings) > 0 {
		reading = ReadingSummaryFromEntity(d.Edges.Readings[0])
	}
	return &DocumentDto{
		Id:                d.ID,
		OwnerNote:         d.OwnerNote,
		OriginalFilename:  d.OriginalFilename,
		Manifestation:     summary,
		OwnerId:           d.OwnerID,
		Visibility:        d.Visibility,
		Downloadable:      d.Downloadable,
		CanDownload:       access.Download,
		OthersMayIdentify: d.OthersMayIdentify,
		CanIdentify:       access.Identify,
		Readable:          access.Read,
		File: FileDto{
			MediaType: d.Edges.File.MediaType,
			Size:      d.Edges.File.Size,
			Pages:     pagesOf(d.Edges.File),
		},
		Reading:   reading,
		CreatedAt: d.CreatedAt,
		UpdatedAt: d.UpdatedAt,
	}
}

func pagesOf(f *ent.File) int {
	if f.Pages == nil {
		return 0
	}
	return *f.Pages
}

// DetailFromEntity is FromEntity with what is too long for a list. It needs
// the same edges.
func DetailFromEntity(d *ent.Document, access Access) *DocumentDto {
	dto := FromEntity(d, access)
	dto.Summaries = summariesOf(d.Edges.Manifestation)
	return dto
}

func summariesOf(m *ent.Manifestation) []BookSummaryDto {
	if m == nil {
		return nil
	}
	var summaries []BookSummaryDto
	add := func(description, about string, source documents.DescriptionSource) {
		// Descriptions saved before lum took the markup out still hold it.
		text := documents.PlainText(description)
		if text == "" || slices.ContainsFunc(summaries, func(s BookSummaryDto) bool { return s.Text == text }) {
			return
		}
		summaries = append(summaries, BookSummaryDto{Text: text, About: about, Source: source})
	}
	add(m.Description, "edition", m.DescriptionSource)
	for _, e := range m.Edges.Expressions {
		add(e.Edges.Work.Description, "work", e.Edges.Work.DescriptionSource)
	}
	return summaries
}

func manifestationSummaryOf(d *ent.Document) *ManifestationSummaryDto {
	if d.Edges.Manifestation == nil {
		return nil
	}
	return ManifestationSummaryFromEntity(d.Edges.Manifestation)
}

type DocumentSummaryDto struct {
	Id               uuid.UUID                `json:"id" doc:"Unique identifier of the document (UUIDv7)"`
	OriginalFilename string                   `json:"original_filename,omitempty" doc:"Name the file was uploaded with; absent when the upload had none"`
	Manifestation    *ManifestationSummaryDto `json:"manifestation,omitempty" doc:"Summary of the manifestation (edition) the document embodies; absent when uncataloged"`
}

// DocumentSummaryFromEntity needs the document's Manifestation as
// WithManifestationSummary loads it.
func DocumentSummaryFromEntity(d *ent.Document) *DocumentSummaryDto {
	return &DocumentSummaryDto{
		Id:               d.ID,
		OriginalFilename: d.OriginalFilename,
		Manifestation:    manifestationSummaryOf(d),
	}
}
