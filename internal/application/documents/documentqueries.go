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
}

// ListDocuments lists the Documents viewer sees that pass filter, newest
// first. visibleShelves restricts the shelves filter.ShelfIds may name to
// those viewer sees, so a hidden shelf filters out everything.
func ListDocuments(ctx context.Context, client *ent.Client, viewer *ent.User, filter DocumentFilter, visibleShelves predicate.Shelf, page Page) ([]*ent.Document, int, error) {
	query := client.Document.Query().Where(VisibleTo(viewer.ID))
	query.Where(documentFilters(viewer.ID, filter, visibleShelves)...)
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
		predicates = append(predicates, document.HasManifestationWith(manifestation.HasExpressionsWith(expression.HasWorkWith(
			work.HasContributionsWith(
				workcontribution.RoleEQ(catalog.WorkRoleAuthor),
				workcontribution.AgentIDIn(filter.AuthorIds...),
			),
		))))
	}
	if len(filter.Languages) > 0 {
		predicates = append(predicates, document.HasManifestationWith(manifestation.HasExpressionsWith(expression.LanguageIn(filter.Languages...))))
	}
	if len(filter.Statuses) > 0 || filter.Unread {
		predicates = append(predicates, statusIn(viewerId, filter.Statuses, filter.Unread))
	}
	if filter.MinRating != nil {
		predicates = append(predicates, document.HasReadingsWith(entreading.UserID(viewerId), entreading.RatingGTE(*filter.MinRating)))
	}
	if len(filter.ShelfIds) > 0 {
		predicates = append(predicates, document.HasShelfEntriesWith(
			shelfentry.ShelfIDIn(filter.ShelfIds...),
			shelfentry.HasShelfWith(visibleShelves),
		))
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
		var ways []predicate.Manifestation
		for _, way := range filter.Reading {
			switch way {
			case "without_sight":
				ways = append(ways, manifestation.ReadableWithoutSight(true))
			case "audio":
				ways = append(ways, manifestation.PrerecordedAudio(true))
			}
		}
		predicates = append(predicates, document.HasManifestationWith(manifestation.Or(ways...)))
	}
	if filter.HazardFree {
		predicates = append(predicates, document.HasManifestationWith(manifestation.HazardFree(true)))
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
