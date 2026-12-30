package documents

import (
	"context"

	"github.com/google/uuid"

	"lum/ent"
	"lum/ent/agent"
	"lum/ent/document"
	"lum/ent/expression"
	"lum/ent/file"
	"lum/ent/manifestation"
	"lum/ent/predicate"
	entreading "lum/ent/reading"
	"lum/ent/shelfentry"
	"lum/ent/work"
	"lum/ent/workcontribution"
	"lum/internal/domain/catalog"
	"lum/internal/domain/reading"
)

// DocumentFilter narrows a listing of Documents. Each filter given must hold,
// and a filter listing several values holds when any of them does, so "read
// or reading, in Portuguese, on this shelf" is one filter of each kind.
type DocumentFilter struct {
	// Query finds a part of the title, of an author's name or of the name
	// the file was uploaded with, ignoring case, accents and punctuation.
	Query     string
	AuthorIds []uuid.UUID
	// Languages are BCP 47 tags of the text, as the Expressions record them.
	Languages []string
	// Statuses are the viewer's reading statuses; Unread keeps, besides,
	// the Documents the viewer gave none.
	Statuses []reading.Status
	Unread   bool
	// MinRating keeps the Documents the viewer rated at least this, in half
	// stars.
	MinRating  *int
	ShelfIds   []uuid.UUID
	MediaTypes []string
	// Owned keeps only the viewer's Documents when true, and only other
	// users' when false.
	Owned     *bool
	Cataloged *bool
	// Ids keeps only these Documents, so a screen can ask which of those it
	// shows pass the other filters.
	Ids []uuid.UUID
	// Sha256 keeps the Documents of the file with this digest.
	Sha256 string
	// Reading keeps the Documents whose edition can be read in one of these
	// ways: without_sight, by text alone, or audio, as a recording.
	Reading []string
	// HazardFree keeps the Documents whose edition declares no hazard.
	HazardFree bool
	// Excluded leaves out what its filters would keep.
	Excluded DocumentExclusion
}

// DocumentExclusion leaves out of a listing every Document that one of its
// filters, read as DocumentFilter reads it, would keep: "not by this author,
// nor in English". A Document an exclusion cannot tell about, such as one
// with no edition when editions are excluded by a way of reading, stays.
type DocumentExclusion struct {
	AuthorIds  []uuid.UUID
	Languages  []string
	Statuses   []reading.Status
	Unread     bool
	ShelfIds   []uuid.UUID
	MediaTypes []string
	Reading    []string
	HazardFree bool
}

// ListDocuments lists the Documents viewer sees that pass filter, newest
// first. visibleShelves restricts the shelves filter.ShelfIds may name to
// those viewer sees, so a hidden shelf filters out everything, and excluding
// it leaves out nothing.
func ListDocuments(ctx context.Context, client *ent.Client, viewer *ent.User, filter DocumentFilter, visibleShelves predicate.Shelf, page Page) ([]*ent.Document, int, error) {
	query := client.Document.Query().Where(VisibleTo(viewer.ID))
	query.Where(documentFilters(viewer.ID, filter, visibleShelves)...)
	query.Where(documentExclusions(viewer.ID, filter.Excluded, visibleShelves)...)
	return listed(ctx, query.Clone().Count, func() ([]*ent.Document, error) {
		return WithReadingOf(WithManifestationSummary(query), viewer.ID).
			WithFile().
			Order(ent.Desc(document.FieldCreatedAt), ent.Desc(document.FieldID)).
			Offset(page.Offset).
			Limit(page.Limit).
			All(ctx)
	})
}

func documentFilters(viewerId uuid.UUID, filter DocumentFilter, visibleShelves predicate.Shelf) []predicate.Document {
	var predicates []predicate.Document
	if key := catalog.MatchKey(filter.Query); key != "" {
		predicates = append(predicates, document.Or(
			document.HasManifestationWith(manifestation.TitleKeyContains(key)),
			document.HasManifestationWith(manifestation.HasExpressionsWith(expression.HasWorkWith(
				work.HasContributionsWith(workcontribution.HasAgentWith(agent.NameKeyContains(key))),
			))),
			document.OriginalFilenameContainsFold(filter.Query),
		))
	}
	if len(filter.Ids) > 0 {
		predicates = append(predicates, document.IDIn(filter.Ids...))
	}
	if filter.Sha256 != "" {
		predicates = append(predicates, document.HasFileWith(file.Sha256EQ(filter.Sha256)))
	}
	if len(filter.AuthorIds) > 0 {
		predicates = append(predicates, byAuthors(filter.AuthorIds))
	}
	if len(filter.Languages) > 0 {
		predicates = append(predicates, inLanguages(filter.Languages))
	}
	if len(filter.Statuses) > 0 || filter.Unread {
		predicates = append(predicates, statusIn(viewerId, filter.Statuses, filter.Unread))
	}
	if filter.MinRating != nil {
		predicates = append(predicates, document.HasReadingsWith(entreading.UserID(viewerId), entreading.RatingGTE(*filter.MinRating)))
	}
	if len(filter.ShelfIds) > 0 {
		predicates = append(predicates, onShelves(filter.ShelfIds, visibleShelves))
	}
	if len(filter.MediaTypes) > 0 {
		predicates = append(predicates, document.HasFileWith(file.MediaTypeIn(filter.MediaTypes...)))
	}
	if filter.Owned != nil {
		if *filter.Owned {
			predicates = append(predicates, document.OwnerID(viewerId))
		} else {
			predicates = append(predicates, document.OwnerIDNEQ(viewerId))
		}
	}
	if len(filter.Reading) > 0 {
		predicates = append(predicates, readableIn(filter.Reading))
	}
	if filter.HazardFree {
		predicates = append(predicates, hazardFree())
	}
	if filter.Cataloged != nil {
		if *filter.Cataloged {
			predicates = append(predicates, document.ManifestationIDNotNil())
		} else {
			predicates = append(predicates, document.ManifestationIDIsNil())
		}
	}
	return predicates
}

func byAuthors(ids []uuid.UUID) predicate.Document {
	return document.HasManifestationWith(manifestation.HasExpressionsWith(expression.HasWorkWith(
		work.HasContributionsWith(
			workcontribution.RoleEQ(catalog.WorkRoleAuthor),
			workcontribution.AgentIDIn(ids...),
		),
	)))
}

func inLanguages(languages []string) predicate.Document {
	return document.HasManifestationWith(manifestation.HasExpressionsWith(expression.LanguageIn(languages...)))
}

func statusIn(viewerId uuid.UUID, statuses []reading.Status, unread bool) predicate.Document {
	var either []predicate.Document
	if len(statuses) > 0 {
		either = append(either, document.HasReadingsWith(entreading.UserID(viewerId), entreading.StatusIn(statuses...)))
	}
	if unread {
		either = append(either, document.Not(document.HasReadingsWith(entreading.UserID(viewerId), entreading.StatusNotNil())))
	}
	return document.Or(either...)
}

func onShelves(ids []uuid.UUID, visibleShelves predicate.Shelf) predicate.Document {
	return document.HasShelfEntriesWith(
		shelfentry.ShelfIDIn(ids...),
		shelfentry.HasShelfWith(visibleShelves),
	)
}

func readableIn(ways []string) predicate.Document {
	var editions []predicate.Manifestation
	for _, way := range ways {
		switch way {
		case "without_sight":
			editions = append(editions, manifestation.ReadableWithoutSight(true))
		case "audio":
			editions = append(editions, manifestation.PrerecordedAudio(true))
		}
	}
	return document.HasManifestationWith(manifestation.Or(editions...))
}

func hazardFree() predicate.Document {
	return document.HasManifestationWith(manifestation.HazardFree(true))
}

func documentExclusions(viewerId uuid.UUID, excluded DocumentExclusion, visibleShelves predicate.Shelf) []predicate.Document {
	var kept []predicate.Document
	if len(excluded.AuthorIds) > 0 {
		kept = append(kept, byAuthors(excluded.AuthorIds))
	}
	if len(excluded.Languages) > 0 {
		kept = append(kept, inLanguages(excluded.Languages))
	}
	if len(excluded.Statuses) > 0 || excluded.Unread {
		kept = append(kept, statusIn(viewerId, excluded.Statuses, excluded.Unread))
	}
	if len(excluded.ShelfIds) > 0 {
		kept = append(kept, onShelves(excluded.ShelfIds, visibleShelves))
	}
	if len(excluded.MediaTypes) > 0 {
		kept = append(kept, document.HasFileWith(file.MediaTypeIn(excluded.MediaTypes...)))
	}
	if len(excluded.Reading) > 0 {
		kept = append(kept, readableIn(excluded.Reading))
	}
	if excluded.HazardFree {
		kept = append(kept, hazardFree())
	}
	predicates := make([]predicate.Document, len(kept))
	for i, keeps := range kept {
		predicates[i] = document.Not(keeps)
	}
	return predicates
}

// DocumentLanguages lists the languages of the text of the Documents viewer
// sees. Languages are few in any library, so they come whole.
func DocumentLanguages(ctx context.Context, client *ent.Client, viewerId uuid.UUID) ([]string, error) {
	return client.Expression.Query().
		Where(expression.HasManifestationsWith(manifestation.HasDocumentsWith(VisibleTo(viewerId)))).
		Unique(true).
		Order(expression.ByLanguage()).
		Select(expression.FieldLanguage).
		Strings(ctx)
}

// DocumentAuthors lists, a page at a time, the authors of the Works of the
// Documents viewer sees whose name or sort name holds query, by sort key.
func DocumentAuthors(ctx context.Context, client *ent.Client, viewerId uuid.UUID, query string, page Page) ([]*ent.Agent, int, error) {
	authors := client.Agent.Query().Where(agent.HasWorkContributionsWith(
		workcontribution.RoleEQ(catalog.WorkRoleAuthor),
		workcontribution.HasWorkWith(work.HasExpressionsWith(expression.HasManifestationsWith(
			manifestation.HasDocumentsWith(VisibleTo(viewerId)),
		))),
	))
	if key := catalog.MatchKey(query); key != "" {
		authors.Where(agent.Or(agent.NameKeyContains(key), agent.SortNameKeyContains(key)))
	}
	return listed(ctx, authors.Clone().Count, func() ([]*ent.Agent, error) {
		return authors.Order(agent.BySortKey(), agent.ByID()).Offset(page.Offset).Limit(page.Limit).All(ctx)
	})
}

// AuthorSummaries turns DocumentAuthors into what the API answers.
func AuthorSummaries(authors []*ent.Agent) []AgentSummaryDto {
	summaries := make([]AgentSummaryDto, len(authors))
	for i, a := range authors {
		summaries[i] = agentSummary(a)
	}
	return summaries
}
