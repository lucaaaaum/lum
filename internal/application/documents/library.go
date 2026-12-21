package documents

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"charm.land/log/v2"
	"entgo.io/ent/dialect/sql"
	"github.com/google/uuid"
	"golang.org/x/text/unicode/norm"

	"lum/ent"
	"lum/ent/document"
	"lum/ent/expression"
	"lum/ent/expressioncontribution"
	"lum/ent/file"
	"lum/ent/manifestation"
	"lum/ent/manifestationcontribution"
	"lum/ent/manifestationidentifier"
	"lum/ent/work"
	"lum/internal/application/uow"
	"lum/internal/domain/catalog"
	documentsdomain "lum/internal/domain/documents"
	"lum/internal/domain/identifiers"
)

// noAuthor stands for the author of a work no author is credited for, such
// as an anthology whose compiler the catalog does not know either.
const noAuthor = "Various"

// untitled names a directory or file whose fields all came out empty.
const untitled = "Untitled"

// UncatalogedPath is where a new upload is stored until Arrange places it.
func UncatalogedPath(extension string) string {
	return documentsdomain.UncatalogedDir + "/" + uuid.Must(uuid.NewV7()).String() + extension
}

// ArrangeFilesOfWorks arranges the Files whose place a change to the
// Manifestation's records may have moved: its own, and those of every other
// edition of its Works, since they share the Work's title and authors.
func ArrangeFilesOfWorks(ctx context.Context, client *ent.Client, storage documentsdomain.StorageService, library documentsdomain.LibrarySettings, manifestationId uuid.UUID) error {
	fileIds, err := client.File.Query().
		Where(file.HasDocumentsWith(document.HasManifestationWith(manifestation.Or(
			manifestation.IDEQ(manifestationId),
			manifestation.HasExpressionsWith(expression.HasWorkWith(work.HasExpressionsWith(
				expression.HasManifestationsWith(manifestation.IDEQ(manifestationId)),
			))),
		)))).
		Order(file.ByID()).
		IDs(ctx)
	if err != nil {
		return err
	}
	for _, id := range fileIds {
		if err := Arrange(ctx, client, storage, library, id); err != nil {
			return err
		}
	}
	return nil
}

// Arrange moves a File to where the library's template places it, following
// the catalog of its oldest cataloged Document, since a File shared by
// several Documents can only live in one place. The move commits with the
// unit of work: the new path is undone on rollback, and the old one is
// removed only after the commit, so a download that read the old path still
// finds it.
func Arrange(ctx context.Context, client *ent.Client, storage documentsdomain.StorageService, library documentsdomain.LibrarySettings, fileId uuid.UUID) error {
	if library.Layout == documentsdomain.LibraryFlat {
		return nil
	}
	f, err := client.File.Get(ctx, fileId)
	if err != nil {
		return err
	}
	if library.Layout == documentsdomain.LibraryFixed && !strings.HasPrefix(f.Path, documentsdomain.UncatalogedDir+"/") {
		return nil
	}
	doc, err := client.Document.Query().
		Where(document.FileID(fileId), document.ManifestationIDNotNil()).
		Order(document.ByCreatedAt(), document.ByID()).
		WithManifestation(withPathValues).
		First(ctx)
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	place := libraryPlaceOf(library.Template, pathValuesOf(doc.Edges.Manifestation), path.Ext(f.Path))
	if place.holds(f.Path) {
		return nil
	}
	return move(ctx, client, storage, f, place)
}

// withPathValues loads what pathValuesOf reads.
func withPathValues(query *ent.ManifestationQuery) {
	query.
		WithIdentifiers(func(q *ent.ManifestationIdentifierQuery) {
			q.Where(manifestationidentifier.SchemeEQ(identifiers.SchemeISBN)).Order(manifestationidentifier.ByIdentifier())
		}).
		WithContributions(func(q *ent.ManifestationContributionQuery) {
			q.Where(manifestationcontribution.RoleIn(catalog.ManifestationRolePublisher, catalog.ManifestationRoleEditorOfCompilation)).
				WithAgent().
				Order(manifestationcontribution.ByPosition(sql.OrderNullsLast()), manifestationcontribution.ByID())
		}).
		WithExpressions(func(q *ent.ExpressionQuery) {
			q.WithWork(withAuthors).
				WithContributions(func(q *ent.ExpressionContributionQuery) {
					q.Where(expressioncontribution.RoleEQ(catalog.ExpressionRoleTranslator)).
						WithAgent().
						Order(expressioncontribution.ByPosition(sql.OrderNullsLast()), expressioncontribution.ByID())
				}).
				Order(expression.ByID())
		})
}

// pathValuesOf takes the Work of an edition that embodies a single one; an
// omnibus of several Works stands for its own Work, under the first author of
// its first Work. A Work with no author goes under the edition's compiler, or
// noAuthor when it has none.
func pathValuesOf(m *ent.Manifestation) documentsdomain.PathValues {
	works := worksOf(m)
	values := documentsdomain.PathValues{
		Author:     noAuthor,
		Authors:    allAuthors(m),
		Work:       m.Title,
		Title:      m.Title,
		Subtitle:   m.Subtitle,
		Part:       joinNonEmpty(". ", m.PartNumber, m.PartName),
		Language:   editionLanguage(m),
		Publisher:  firstAgentIn(m, catalog.ManifestationRolePublisher),
		Year:       publicationYear(m.PublicationDate),
		ISBN:       firstISBN(m),
		Translator: translator(m),
	}
	if len(works) == 1 {
		values.Work = works[0].Title
	}
	if len(works) > 0 {
		if credited := authors(works[0]); len(credited) > 0 {
			values.Author = credited[0].Name
			return values
		}
	}
	if compiler := firstAgentIn(m, catalog.ManifestationRoleEditorOfCompilation); compiler != "" {
		values.Author = compiler
	}
	return values
}

func worksOf(m *ent.Manifestation) []*ent.Work {
	var works []*ent.Work
	seen := map[uuid.UUID]bool{}
	for _, e := range m.Edges.Expressions {
		if w := e.Edges.Work; w != nil && !seen[w.ID] {
			seen[w.ID] = true
			works = append(works, w)
		}
	}
	return works
}

func allAuthors(m *ent.Manifestation) string {
	var names []string
	for _, author := range ManifestationSummaryFromEntity(m).Authors {
		names = append(names, author.Name)
	}
	return strings.Join(names, " & ")
}

func joinNonEmpty(separator string, values ...string) string {
	return strings.Join(slices.DeleteFunc(values, func(v string) bool { return v == "" }), separator)
}

// editionLanguage is the language of the edition's text, when all its
// expressions share one that is known.
func editionLanguage(m *ent.Manifestation) string {
	language := ""
	for _, e := range m.Edges.Expressions {
		switch {
		case e.Language == "und":
			return ""
		case language == "":
			language = e.Language
		case language != e.Language:
			return ""
		}
	}
	return language
}

func firstAgentIn(m *ent.Manifestation, role catalog.ManifestationRole) string {
	for _, c := range m.Edges.Contributions {
		if c.Role == role && c.Edges.Agent != nil {
			return c.Edges.Agent.Name
		}
	}
	return ""
}

var edtfYear = regexp.MustCompile(`^Y?(-?[0-9X]+)`)

// publicationYear is the year an EDTF date starts in, or ends in for an open
// start ("../1899"), without its qualifiers: "1899?" is 1899.
func publicationYear(date string) string {
	if start, end, isInterval := strings.Cut(date, "/"); isInterval {
		date = start
		if start == "" || start == ".." {
			date = end
		}
	}
	if match := edtfYear.FindStringSubmatch(date); match != nil {
		return match[1]
	}
	return ""
}

func firstISBN(m *ent.Manifestation) string {
	for _, id := range m.Edges.Identifiers {
		if id.Scheme == identifiers.SchemeISBN {
			return id.Identifier
		}
	}
	return ""
}

// translator is the first translator of an edition of a single text; an
// omnibus's translators may differ from text to text.
func translator(m *ent.Manifestation) string {
	if len(m.Edges.Expressions) != 1 {
		return ""
	}
	for _, c := range m.Edges.Expressions[0].Edges.Contributions {
		if c.Role == catalog.ExpressionRoleTranslator && c.Edges.Agent != nil {
			return c.Edges.Agent.Name
		}
	}
	return ""
}

// libraryPlace is where a File belongs. Copies of one place, different files
// of the same edition, are told apart by a number: "Dom Casmurro (pt,
// Garnier, 1899) (2).epub".
type libraryPlace struct {
	dir       string
	stem      string
	extension string
}

// The file name is cut to fit only once the copy number is known, so the
// number and the extension always survive.
func libraryPlaceOf(template documentsdomain.PathTemplate, values documentsdomain.PathValues, extension string) libraryPlace {
	segments := template.Render(values)
	dirs := make([]string, len(segments)-1)
	for i, segment := range segments[:len(segments)-1] {
		dirs[i] = safeSegment(segment)
	}
	return libraryPlace{
		dir:       strings.Join(dirs, "/"),
		stem:      norm.NFC.String(segments[len(segments)-1]),
		extension: extension,
	}
}

func safeSegment(name string) string {
	if segment := safeStem(norm.NFC.String(name), maxFileNameBytes); segment != "" {
		return segment
	}
	return untitled
}

var copyNumber = regexp.MustCompile(` \(([0-9]+)\)$`)

// holds tells whether a path is this place or one of its numbered copies, so
// a file already there is not renamed into another copy's number.
func (p libraryPlace) holds(current string) bool {
	if current == p.path(1) {
		return true
	}
	match := copyNumber.FindStringSubmatch(strings.TrimSuffix(current, p.extension))
	if match == nil {
		return false
	}
	number, err := strconv.Atoi(match[1])
	return err == nil && number > 1 && current == p.path(number)
}

func (p libraryPlace) path(number int) string {
	suffix := ""
	if number > 1 {
		suffix = " (" + strconv.Itoa(number) + ")"
	}
	stem := safeStem(p.stem, maxFileNameBytes-len(p.extension)-len(suffix))
	if stem == "" {
		stem = untitled
	}
	if p.dir == "" {
		return stem + suffix + p.extension
	}
	return p.dir + "/" + stem + suffix + p.extension
}

// move takes the first free copy number: a path another File holds, or one
// the storage already has, such as a file put there by hand, is skipped. A
// file missing from storage is no reason to fail the upload or job that
// arranges it; it stays as it is until someone restores it.
func move(ctx context.Context, client *ent.Client, storage documentsdomain.StorageService, f *ent.File, place libraryPlace) error {
	for number := 1; ; number++ {
		target := place.path(number)
		taken, err := client.File.Query().Where(file.PathEQ(target)).Exist(ctx)
		if err != nil {
			return err
		}
		if taken {
			continue
		}
		err = storage.Link(ctx, f.Path, target)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if errors.Is(err, fs.ErrNotExist) {
			log.Warnf("file %q is missing from storage, leaving it where the catalog says it is", f.Path)
			return nil
		}
		if err != nil {
			return fmt.Errorf("placing %q at %q: %w", f.Path, target, err)
		}
		if err := uow.OnRollback(ctx, func() { removeStored(ctx, storage, target) }); err != nil {
			removeStored(ctx, storage, target)
			return err
		}
		old := f.Path
		if err := uow.OnCommit(ctx, func() { removeStored(ctx, storage, old) }); err != nil {
			return err
		}
		return f.Update().SetPath(target).Exec(ctx)
	}
}

// A copy left behind wastes space but loses nothing, so failing to remove it
// is only logged.
func removeStored(ctx context.Context, storage documentsdomain.StorageService, path string) {
	if err := storage.Delete(context.WithoutCancel(ctx), path); err != nil {
		log.Errorf("failed to remove stored file %q: %v", path, err)
	}
}
