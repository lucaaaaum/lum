package handlers

import (
	"context"
	"errors"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	appannotations "lum/internal/application/annotations"
	appdocuments "lum/internal/application/documents"
	"lum/internal/application/shelves"
	"lum/internal/domain/annotations"
	"lum/internal/domain/documents"
	"lum/internal/domain/reading"
	"lum/internal/domain/sharing"
)

func (h *MCPHandler) addTools(server *mcp.Server) {
	readTool(h, server, "search_books", "Finds books in the library, by title, author or file name, and by the user's reading status, a shelf or a language. With no filter it lists every book the user sees.", h.searchBooks)
	readTool(h, server, "get_book", "Describes one book: its edition, what it is about, and the user's own reading of it, with where they stopped.", h.getBook)
	readTool(h, server, "list_chapters", "Lists the parts of a book in reading order, with the headings each one holds and its length in characters. Their ids are what read_chapter takes.", h.listChapters)
	readTool(h, server, "read_chapter", "Reads the text of a chapter. A long one comes in parts: call again with next_offset while the answer has one. Not available for PDFs yet.", h.readChapter)
	readTool(h, server, "list_shelves", "Lists the shelves the user sees: the instance's, their own and other users' public ones. The books of one are found with search_books and its shelf_id.", h.listShelves)
	readTool(h, server, "list_annotations", "Lists the highlights, notes and bookmarks on a book: the user's own, and those other users made public.", h.listAnnotations)
	writeTool(h, server, "create_shelf", "Creates a shelf of the user's own.", false, h.createShelf)
	writeTool(h, server, "add_book_to_shelf", "Puts a book on a shelf the user may change. One already there stays.", true, h.addBookToShelf)
	writeTool(h, server, "remove_book_from_shelf", "Takes a book off a shelf the user may change. The book stays in the library.", true, h.removeBookFromShelf)
	writeTool(h, server, "create_annotation", "Highlights a passage of a book, with or without a note, for the user. The passage must be copied word for word from read_chapter.", false, h.createAnnotation)
	writeTool(h, server, "update_reading", "Changes where the user stands with a book, or their rating of it. Only when they ask for it: reading a chapter with read_chapter is not the user reading it.", true, h.updateReading)
}

// MCPPage and BookInput are exported because Huma reads the fields of no other
// embedded struct into a schema.
type MCPPage struct {
	Limit  int `json:"limit,omitempty" default:"20" minimum:"1" maximum:"100" doc:"Most items to answer"`
	Offset int `json:"offset,omitempty" default:"0" minimum:"0" doc:"Items to skip, to see the next ones"`
}

func (p MCPPage) request() PageRequest {
	return PageRequest{Limit: p.Limit, Offset: p.Offset}
}

type mcpBook struct {
	Id              string          `json:"id"`
	Title           string          `json:"title,omitempty"`
	Subtitle        string          `json:"subtitle,omitempty"`
	Authors         []string        `json:"authors,omitempty"`
	PublicationDate string          `json:"publication_date,omitempty"`
	FileName        string          `json:"file_name,omitempty"`
	MediaType       string          `json:"media_type"`
	Pages           int             `json:"pages,omitempty"`
	Status          *reading.Status `json:"status,omitempty"`
	// Rating is in half stars, which its name says since a model reads no
	// documentation of an answer.
	Rating   *int    `json:"rating_out_of_10,omitempty"`
	Progress float64 `json:"progress,omitempty"`
}

func mcpBookFrom(d *appdocuments.DocumentDto) mcpBook {
	book := mcpBook{
		Id:        d.Id.String(),
		FileName:  d.OriginalFilename,
		MediaType: d.File.MediaType,
		Pages:     d.File.Pages,
	}
	if edition := d.Manifestation; edition != nil {
		book.Title, book.Subtitle, book.PublicationDate = edition.Title, edition.Subtitle, edition.PublicationDate
		for _, author := range edition.Authors {
			book.Authors = append(book.Authors, author.Name)
		}
	}
	if d.Reading != nil {
		book.Status, book.Rating, book.Progress = d.Reading.Status, d.Reading.Rating, d.Reading.TotalProgression
	}
	return book
}

type searchBooksInput struct {
	MCPPage
	Query    string `json:"query,omitempty" maxLength:"200" doc:"Part of a title, an author's name or a file name, ignoring case and accents. It is matched as one text, so give a title or a name, not both"`
	Status   string `json:"status,omitempty" enum:"want_to_read,reading,read,abandoned,none" doc:"Only the books the user gave this reading status; none for those without one"`
	ShelfId  string `json:"shelf_id,omitempty" doc:"Only the books on this shelf"`
	Language string `json:"language,omitempty" maxLength:"35" doc:"Only the books in this language, a BCP 47 tag such as pt-BR"`
}

type searchBooksOutput struct {
	TotalCount int       `json:"total_count"`
	Books      []mcpBook `json:"books"`
}

func (h *MCPHandler) searchBooks(ctx context.Context, input searchBooksInput) (*searchBooksOutput, error) {
	request := &ListDocumentsRequest{PageRequest: input.request(), Q: input.Query}
	if input.Status != "" {
		request.Status = []string{input.Status}
	}
	if input.Language != "" {
		request.Language = []string{input.Language}
	}
	if input.ShelfId != "" {
		shelfId, err := idFrom("shelf_id", input.ShelfId)
		if err != nil {
			return nil, err
		}
		request.ShelfId = []string{shelfId.String()}
	}
	found, err := h.documents.GetDocuments(ctx, request)
	if err != nil {
		return nil, err
	}
	output := &searchBooksOutput{TotalCount: found.Body.TotalCount, Books: make([]mcpBook, len(found.Body.Items))}
	for i, document := range found.Body.Items {
		output.Books[i] = mcpBookFrom(document)
	}
	return output, nil
}

func idFrom(field, value string) (uuid.UUID, error) {
	id, err := uuid.Parse(value)
	if err != nil {
		return uuid.Nil, huma.Error422UnprocessableEntity(field + " is not an id another tool answered")
	}
	return id, nil
}

type BookInput struct {
	BookId string `json:"book_id" doc:"The book's id, from search_books"`
}

func (i BookInput) path() (DocumentPath, error) {
	id, err := idFrom("book_id", i.BookId)
	return DocumentPath{DocumentId: id}, err
}

type getBookOutput struct {
	mcpBook
	Summaries        []string   `json:"summaries,omitempty"`
	OwnerNote        string     `json:"owner_note,omitempty"`
	StoppedAtChapter string     `json:"stopped_at_chapter_id,omitempty"`
	StoppedAtText    string     `json:"stopped_at_text,omitempty"`
	LastReadAt       *time.Time `json:"last_read_at,omitempty"`
}

func (h *MCPHandler) getBook(ctx context.Context, input BookInput) (*getBookOutput, error) {
	path, err := input.path()
	if err != nil {
		return nil, err
	}
	document, err := h.documents.GetDocument(ctx, &GetDocumentRequest{DocumentPath: path})
	if err != nil {
		return nil, err
	}
	read, err := h.readings.GetReading(ctx, &GetDocumentRequest{DocumentPath: path})
	if err != nil {
		return nil, err
	}
	output := &getBookOutput{mcpBook: mcpBookFrom(document.Body), OwnerNote: document.Body.OwnerNote, LastReadAt: read.Body.LastReadAt}
	for _, summary := range document.Body.Summaries {
		output.Summaries = append(output.Summaries, summary.Text)
	}
	if position := read.Body.Position; position != nil {
		output.StoppedAtChapter, output.StoppedAtText = position.UnitId, position.Text
	}
	return output, nil
}

type listChaptersInput struct {
	BookInput
	Limit  int `json:"limit,omitempty" default:"100" minimum:"1" maximum:"200" doc:"Most chapters to answer"`
	Offset int `json:"offset,omitempty" default:"0" minimum:"0" doc:"Chapters to skip, to see the next ones"`
}

type mcpChapter struct {
	Id         string   `json:"id"`
	Headings   []string `json:"headings,omitempty"`
	Characters int      `json:"characters,omitempty"`
}

type listChaptersOutput struct {
	TotalCount int          `json:"total_count"`
	Language   string       `json:"language,omitempty"`
	Chapters   []mcpChapter `json:"chapters"`
}

func (h *MCPHandler) listChapters(ctx context.Context, input listChaptersInput) (*listChaptersOutput, error) {
	path, err := input.path()
	if err != nil {
		return nil, err
	}
	publication, err := h.documents.GetPublication(ctx, &GetDocumentRequest{DocumentPath: path})
	if err != nil {
		return nil, err
	}
	units := publication.Body.ReadingOrder
	shown := units[min(input.Offset, len(units)):min(input.Offset+input.Limit, len(units))]
	headings := map[string][]string{}
	gatherHeadings(headings, publication.Body.TableOfContents)
	output := &listChaptersOutput{TotalCount: len(units), Language: publication.Body.Language, Chapters: make([]mcpChapter, len(shown))}
	for i, unit := range shown {
		output.Chapters[i] = mcpChapter{Id: unit.Id, Headings: headings[unit.Id], Characters: unit.Characters}
	}
	return output, nil
}

func gatherHeadings(byUnit map[string][]string, headings []appdocuments.HeadingDto) {
	for _, heading := range headings {
		byUnit[heading.UnitId] = append(byUnit[heading.UnitId], heading.Title)
		gatherHeadings(byUnit, heading.Children)
	}
}

type readChapterInput struct {
	BookInput
	ChapterId string `json:"chapter_id" maxLength:"1000" doc:"The chapter's id, from list_chapters"`
	Offset    int    `json:"offset,omitempty" default:"0" minimum:"0" doc:"Characters to skip: the next_offset of the part before"`
	Limit     int    `json:"limit,omitempty" default:"20000" minimum:"1" maximum:"50000" doc:"Most characters to answer"`
}

type readChapterOutput struct {
	Text       string `json:"text"`
	Characters int    `json:"chapter_characters"`
	NextOffset int    `json:"next_offset,omitempty"`
}

func (h *MCPHandler) readChapter(ctx context.Context, input readChapterInput) (*readChapterOutput, error) {
	path, err := input.path()
	if err != nil {
		return nil, err
	}
	text, err := h.chapterText(ctx, path, input.ChapterId)
	if err != nil {
		return nil, err
	}
	characters := []rune(text)
	start := min(input.Offset, len(characters))
	end := min(start+input.Limit, len(characters))
	output := &readChapterOutput{Text: string(characters[start:end]), Characters: len(characters)}
	if end < len(characters) {
		output.NextOffset = end
	}
	return output, nil
}

func (h *MCPHandler) chapterText(ctx context.Context, path DocumentPath, chapterId string) (string, error) {
	content, err := h.documents.contentOf(ctx, path.DocumentId, "Chapter not found", func(format documents.PublicationFormat, file documents.StoredFile, size int64) (*documents.Content, error) {
		return format.Unit(ctx, file, size, chapterId)
	})
	if err != nil {
		return "", err
	}
	text, err := appdocuments.UnitText(content)
	if errors.Is(err, appdocuments.ErrNoText) {
		return "", huma.Error422UnprocessableEntity(err.Error())
	}
	return text, err
}

type listShelvesInput struct {
	MCPPage
	Query  string `json:"query,omitempty" maxLength:"200" doc:"Part of a shelf's name, ignoring case and accents"`
	BookId string `json:"book_id,omitempty" doc:"Only the shelves this book is on"`
}

type mcpShelf struct {
	Id          string             `json:"id"`
	Name        string             `json:"name"`
	Description string             `json:"description,omitempty"`
	Visibility  sharing.Visibility `json:"visibility"`
	Instance    bool               `json:"belongs_to_instance,omitempty"`
	BookCount   int                `json:"book_count"`
	CanEdit     bool               `json:"can_edit"`
}

func mcpShelfFrom(s *shelves.ShelfDto) mcpShelf {
	return mcpShelf{
		Id:          s.Id.String(),
		Name:        s.Name,
		Description: s.Description,
		Visibility:  s.Visibility,
		Instance:    s.Instance,
		BookCount:   s.DocumentCount,
		CanEdit:     s.CanEdit,
	}
}

type listShelvesOutput struct {
	TotalCount int        `json:"total_count"`
	Shelves    []mcpShelf `json:"shelves"`
}

func (h *MCPHandler) listShelves(ctx context.Context, input listShelvesInput) (*listShelvesOutput, error) {
	request := &ListShelvesRequest{PageRequest: input.request(), Query: input.Query}
	if input.BookId != "" {
		bookId, err := idFrom("book_id", input.BookId)
		if err != nil {
			return nil, err
		}
		request.DocumentId = bookId.String()
	}
	found, err := h.shelves.ListShelves(ctx, request)
	if err != nil {
		return nil, err
	}
	output := &listShelvesOutput{TotalCount: found.Body.TotalCount, Shelves: make([]mcpShelf, len(found.Body.Items))}
	for i, shelf := range found.Body.Items {
		output.Shelves[i] = mcpShelfFrom(shelf)
	}
	return output, nil
}

type listAnnotationsInput struct {
	BookInput
	MCPPage
	Owner string `json:"owner,omitempty" enum:"me,others" doc:"Only the user's own (me), or only other users' (others)"`
	Sort  string `json:"sort,omitempty" enum:"position,newest" default:"position" doc:"As the book reads (position), or the last one made first (newest)"`
}

type mcpAnnotation struct {
	Id         string                 `json:"id"`
	Motivation annotations.Motivation `json:"motivation"`
	ChapterId  string                 `json:"chapter_id"`
	Quote      string                 `json:"quote,omitempty"`
	Note       string                 `json:"note,omitempty"`
	Visibility sharing.Visibility     `json:"visibility"`
	Username   string                 `json:"username"`
	CreatedAt  time.Time              `json:"created_at"`
}

func mcpAnnotationFrom(a *appannotations.AnnotationDto) mcpAnnotation {
	return mcpAnnotation{
		Id:         a.Id.String(),
		Motivation: a.Motivation,
		ChapterId:  a.Target.UnitId,
		Quote:      a.Target.Exact,
		Note:       a.Body,
		Visibility: a.Visibility,
		Username:   a.User.Username,
		CreatedAt:  a.CreatedAt,
	}
}

type listAnnotationsOutput struct {
	TotalCount  int             `json:"total_count"`
	Annotations []mcpAnnotation `json:"annotations"`
}

func (h *MCPHandler) listAnnotations(ctx context.Context, input listAnnotationsInput) (*listAnnotationsOutput, error) {
	path, err := input.path()
	if err != nil {
		return nil, err
	}
	found, err := h.annotations.ListAnnotations(ctx, &ListAnnotationsRequest{
		DocumentPath: path,
		PageRequest:  input.request(),
		Owner:        input.Owner,
		Sort:         appannotations.Sort(input.Sort),
	})
	if err != nil {
		return nil, err
	}
	output := &listAnnotationsOutput{TotalCount: found.Body.TotalCount, Annotations: make([]mcpAnnotation, len(found.Body.Items))}
	for i, annotation := range found.Body.Items {
		output.Annotations[i] = mcpAnnotationFrom(annotation)
	}
	return output, nil
}

type createShelfInput struct {
	Name        string `json:"name" minLength:"1" maxLength:"100" doc:"Name of the shelf"`
	Description string `json:"description,omitempty" maxLength:"4000" doc:"What the shelf is for"`
	Visibility  string `json:"visibility,omitempty" enum:"private,public" doc:"Who besides the user sees it: no one (private) or every user who sees their account (public). Left out, it follows the user's settings; choose one only when they ask"`
}

func (h *MCPHandler) createShelf(ctx context.Context, input createShelfInput) (*mcpShelf, error) {
	request := &CreateShelfRequest{}
	request.Body.Name = input.Name
	request.Body.Description = input.Description
	request.Body.Visibility = visibilityFrom(input.Visibility)
	created, err := h.shelves.CreateShelf(ctx, request)
	if err != nil {
		return nil, err
	}
	shelf := mcpShelfFrom(created.Body)
	return &shelf, nil
}

func visibilityFrom(value string) *sharing.Visibility {
	if value == "" {
		return nil
	}
	visibility := sharing.Visibility(value)
	return &visibility
}

type shelfBookInput struct {
	BookInput
	ShelfId string `json:"shelf_id" doc:"The shelf's id, from list_shelves"`
}

func (h *MCPHandler) addBookToShelf(ctx context.Context, input shelfBookInput) (*mcpShelf, error) {
	return h.changeShelf(ctx, input, h.shelves.PutDocument)
}

func (h *MCPHandler) changeShelf(ctx context.Context, input shelfBookInput, change operation[ShelfDocumentPath, struct{}]) (*mcpShelf, error) {
	book, err := input.path()
	if err != nil {
		return nil, err
	}
	shelfId, err := idFrom("shelf_id", input.ShelfId)
	if err != nil {
		return nil, err
	}
	path := ShelfPath{ShelfId: shelfId}
	if _, err := change(ctx, &ShelfDocumentPath{ShelfPath: path, DocumentPath: book}); err != nil {
		return nil, err
	}
	changed, err := h.shelves.GetShelf(ctx, &path)
	if err != nil {
		return nil, err
	}
	shelf := mcpShelfFrom(changed.Body)
	return &shelf, nil
}

func (h *MCPHandler) removeBookFromShelf(ctx context.Context, input shelfBookInput) (*mcpShelf, error) {
	return h.changeShelf(ctx, input, h.shelves.RemoveDocument)
}

type createAnnotationInput struct {
	BookInput
	ChapterId  string `json:"chapter_id" maxLength:"1000" doc:"The id of the chapter the passage is in, from list_chapters"`
	Quote      string `json:"quote" minLength:"1" maxLength:"10000" doc:"The passage, word for word, long enough to appear only once in the chapter"`
	Note       string `json:"note,omitempty" maxLength:"10000" doc:"A note on the passage, in Markdown"`
	Visibility string `json:"visibility,omitempty" enum:"private,public" doc:"Who besides the user sees it: no one (private) or every user who sees the book and their account (public). Left out, it follows the user's settings; choose one only when they ask"`
}

// createAnnotation has no EPUB CFI to give, which only the reader that lays
// the chapter out can tell, and so marks the passage by its text, as the
// reader finds one whose CFI no longer holds.
func (h *MCPHandler) createAnnotation(ctx context.Context, input createAnnotationInput) (*mcpAnnotation, error) {
	path, err := input.path()
	if err != nil {
		return nil, err
	}
	text, err := h.chapterText(ctx, path, input.ChapterId)
	if err != nil {
		return nil, err
	}
	quote, err := appdocuments.FindQuote(text, input.Quote)
	if err != nil {
		return nil, huma.Error422UnprocessableEntity(err.Error())
	}
	publication, err := h.documents.GetPublication(ctx, &GetDocumentRequest{DocumentPath: path})
	if err != nil {
		return nil, err
	}
	request := &CreateAnnotationRequest{DocumentPath: path}
	request.Body.Motivation = annotations.Highlighting
	request.Body.Body = input.Note
	request.Body.Visibility = visibilityFrom(input.Visibility)
	request.Body.Target = appannotations.TargetDto{
		UnitId:           input.ChapterId,
		Exact:            quote.Exact,
		Prefix:           quote.Prefix,
		Suffix:           quote.Suffix,
		Progression:      quote.Progression,
		TotalProgression: appdocuments.TotalProgression(publication.Body, input.ChapterId, quote.Progression),
	}
	created, err := h.annotations.CreateAnnotation(ctx, request)
	if err != nil {
		return nil, err
	}
	annotation := mcpAnnotationFrom(created.Body)
	return &annotation, nil
}

type updateReadingInput struct {
	BookInput
	Status string `json:"status,omitempty" enum:"want_to_read,reading,read,abandoned" doc:"Where the user stands with the book"`
	Rating *int   `json:"rating_out_of_10,omitempty" minimum:"1" maximum:"10" doc:"The user's rating in half stars: 10 is five stars"`
	Today  string `json:"today,omitempty" doc:"Today's date where the user is (YYYY-MM-DD), written down as the day they started or finished the book; give it whenever you know it, since lum otherwise takes the day in UTC"`
}

type updateReadingOutput struct {
	Status *reading.Status `json:"status,omitempty"`
	Rating *int            `json:"rating_out_of_10,omitempty"`
}

func (h *MCPHandler) updateReading(ctx context.Context, input updateReadingInput) (*updateReadingOutput, error) {
	path, err := input.path()
	if err != nil {
		return nil, err
	}
	request := &UpdateReadingRequest{DocumentPath: path}
	if input.Status != "" {
		status := reading.Status(input.Status)
		request.Body.Status = &status
	}
	request.Body.Rating = input.Rating
	if input.Today != "" {
		if err := reading.ValidateDay(input.Today); err != nil {
			return nil, huma.Error422UnprocessableEntity("today is not a date such as 1899-12-31")
		}
		today := reading.Day(input.Today)
		request.Body.Today = &today
	}
	updated, err := h.readings.UpdateReading(ctx, request)
	if err != nil {
		return nil, err
	}
	return &updateReadingOutput{Status: updated.Body.Status, Rating: updated.Body.Rating}, nil
}
