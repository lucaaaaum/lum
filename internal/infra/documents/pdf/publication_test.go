package pdf

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"

	"lum/internal/domain/documents"
)

// buildPDF writes a PDF of the objects given, numbered from 1, the first
// being the catalog.
func buildPDF(objects ...string) []byte {
	var buf bytes.Buffer
	buf.WriteString("%PDF-1.7\n")
	offsets := make([]int, len(objects))
	for i, object := range objects {
		offsets[i] = buf.Len()
		fmt.Fprintf(&buf, "%d 0 obj\n%s\nendobj\n", i+1, object)
	}
	xref := buf.Len()
	fmt.Fprintf(&buf, "xref\n0 %d\n0000000000 65535 f \n", len(objects)+1)
	for _, offset := range offsets {
		fmt.Fprintf(&buf, "%010d 00000 n \n", offset)
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, xref)
	return buf.Bytes()
}

func stream(content string) string {
	return fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(content), content)
}

// memoirs is a book of three pages: a letter-size page, a page cropped to
// half its height, and a page turned sideways, with an outline of two
// chapters, the second holding a section, and an entry that leads nowhere.
func memoirs() []byte {
	return buildPDF(
		`<< /Type /Catalog /Pages 2 0 R /Outlines 9 0 R /OpenAction << /S /JavaScript /JS (app.alert(2)) >> /ViewerPreferences << /Direction /L2R >> >>`,
		`<< /Type /Pages /Kids [3 0 R 4 0 R 5 0 R] /Count 3 /MediaBox [0 0 612 792] >>`,
		`<< /Type /Page /Parent 2 0 R /Contents 6 0 R /Resources << /Font << /F1 7 0 R >> >> /AA << /O << /S /JavaScript /JS (app.alert(1)) >> >> >>`,
		`<< /Type /Page /Parent 2 0 R /Contents 6 0 R /Resources << /Font << /F1 7 0 R >> >> /CropBox [0 0 612 396] >>`,
		`<< /Type /Page /Parent 2 0 R /Contents 6 0 R /Resources << /Font << /F1 7 0 R >> >> /Rotate 90 >>`,
		stream("BT /F1 12 Tf 72 720 Td (Memorias Postumas de Bras Cubas) Tj ET"),
		`<< /Type /Font /Subtype /Type1 /BaseFont /Times-Roman >>`,
		`<< /Title (Prologue) /Parent 9 0 R /Dest [3 0 R /Fit] /Next 10 0 R >>`,
		`<< /Type /Outlines /First 8 0 R /Last 12 0 R /Count 3 >>`,
		`<< /Title (Chapter I) /Parent 9 0 R /Prev 8 0 R /Next 12 0 R /Dest [4 0 R /Fit] /First 11 0 R /Last 11 0 R /Count 1 >>`,
		`<< /Title (The Delirium) /Parent 10 0 R /Dest [5 0 R /Fit] >>`,
		`<< /Title (Appendix) /Parent 9 0 R /Prev 10 0 R >>`,
	)
}

func TestPublicationListsEveryPageWithItsSize(t *testing.T) {
	file := memoirs()
	publication, err := NewFormat().Publication(context.Background(), bytes.NewReader(file), int64(len(file)))
	if err != nil {
		t.Fatalf("Publication: %v", err)
	}
	want := &documents.Publication{
		Layout:    documents.LayoutFixed,
		Direction: documents.DirectionLeftToRight,
		ReadingOrder: []documents.Unit{
			{Id: "1", MediaType: "application/pdf", Linear: true, Width: 816, Height: 1056},
			{Id: "2", MediaType: "application/pdf", Linear: true, Width: 816, Height: 528},
			{Id: "3", MediaType: "application/pdf", Linear: true, Width: 1056, Height: 816},
		},
		TableOfContents: []documents.Heading{
			{Title: "Prologue", UnitId: "1"},
			{Title: "Chapter I", UnitId: "2", Children: []documents.Heading{
				{Title: "The Delirium", UnitId: "3"},
			}},
			{Title: "Appendix"},
		},
	}
	if !reflect.DeepEqual(publication, want) {
		t.Errorf("Publication = %+v, want %+v", publication, want)
	}
}

func TestPublicationReadsTheDirectionOfPages(t *testing.T) {
	tests := []struct {
		name        string
		preferences string
		want        documents.Direction
	}{
		{"none", "", documents.DirectionAuto},
		{"no direction", "/ViewerPreferences << /FitWindow true >>", documents.DirectionAuto},
		{"right to left", "/ViewerPreferences << /Direction /R2L >>", documents.DirectionRightToLeft},
		{"left to right", "/ViewerPreferences << /Direction /L2R >>", documents.DirectionLeftToRight},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file := buildPDF(
				`<< /Type /Catalog /Pages 2 0 R `+tt.preferences+` >>`,
				`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
				`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] >>`,
			)
			publication, err := NewFormat().Publication(context.Background(), bytes.NewReader(file), int64(len(file)))
			if err != nil {
				t.Fatalf("Publication: %v", err)
			}
			if publication.Direction != tt.want {
				t.Errorf("Direction = %q, want %q", publication.Direction, tt.want)
			}
			if len(publication.TableOfContents) != 0 {
				t.Errorf("TableOfContents = %+v, want none", publication.TableOfContents)
			}
		})
	}
}

func TestPublicationTellsWhetherAnyPageHoldsText(t *testing.T) {
	tests := []struct {
		name      string
		resources string
		extra     string
		want      bool
	}{
		{"a scanned page", `<< /XObject << /Im1 4 0 R >> >>`, `<< /Type /XObject /Subtype /Image /Width 1 /Height 1 /ColorSpace /DeviceGray /BitsPerComponent 8 /Length 1 >>
stream
x
endstream`, true},
		{"text in a form", `<< /XObject << /Fm1 4 0 R >> >>`, `<< /Type /XObject /Subtype /Form /BBox [0 0 10 10] /Resources << /Font << /F1 5 0 R >> >> /Length 0 >>
stream

endstream`, false},
		{"text on the page", `<< /Font << /F1 5 0 R >> >>`, `<< /Type /XObject /Subtype /Form /BBox [0 0 10 10] /Length 0 >>
stream

endstream`, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file := buildPDF(
				`<< /Type /Catalog /Pages 2 0 R >>`,
				`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
				`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Resources `+tt.resources+` >>`,
				tt.extra,
				`<< /Type /Font /Subtype /Type1 /BaseFont /Times-Roman >>`,
			)
			publication, err := NewFormat().Publication(context.Background(), bytes.NewReader(file), int64(len(file)))
			if err != nil {
				t.Fatalf("Publication: %v", err)
			}
			if publication.Textless != tt.want {
				t.Errorf("Textless = %v, want %v", publication.Textless, tt.want)
			}
		})
	}
}

func TestUnitIsAPDFOfThePageAlone(t *testing.T) {
	file := memoirs()
	content, err := NewFormat().Unit(context.Background(), bytes.NewReader(file), int64(len(file)), "1")
	if err != nil {
		t.Fatalf("Unit: %v", err)
	}
	if content.MediaType != "application/pdf" {
		t.Errorf("MediaType = %q, want application/pdf", content.MediaType)
	}
	page, err := api.ReadAndValidate(context.Background(), bytes.NewReader(content.Body), model.NewStatelessConfiguration())
	if err != nil {
		t.Fatalf("reading the page: %v", err)
	}
	if page.PageCount != 1 {
		t.Errorf("PageCount = %d, want 1", page.PageCount)
	}
	if strings.Contains(string(content.Body), "JavaScript") || strings.Contains(string(content.Body), "OpenAction") {
		t.Errorf("the page keeps the file's actions:\n%s", content.Body)
	}
}

func TestUnitRefusesWhatIsNoPage(t *testing.T) {
	file := memoirs()
	for _, id := range []string{"0", "4", "01", "+1", "one", ""} {
		_, err := NewFormat().Unit(context.Background(), bytes.NewReader(file), int64(len(file)), id)
		if !errors.Is(err, documents.ErrNotInPublication) {
			t.Errorf("Unit(%q) = %v, want ErrNotInPublication", id, err)
		}
	}
}

func TestResourceAndCoverAnswerNothing(t *testing.T) {
	file := memoirs()
	if _, err := NewFormat().Resource(context.Background(), bytes.NewReader(file), int64(len(file)), "1"); !errors.Is(err, documents.ErrNotInPublication) {
		t.Errorf("Resource = %v, want ErrNotInPublication", err)
	}
	if _, err := NewFormat().Cover(context.Background(), bytes.NewReader(file), int64(len(file))); !errors.Is(err, documents.ErrNotInPublication) {
		t.Errorf("Cover = %v, want ErrNotInPublication", err)
	}
}

func TestAFileLockedByAPasswordIsUnreadable(t *testing.T) {
	file := memoirs()
	conf := model.NewAESConfiguration("capitu", "bentinho", 256)
	var locked bytes.Buffer
	if err := api.Encrypt(context.Background(), bytes.NewReader(file), &locked, conf); err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	_, err := NewFormat().Publication(context.Background(), bytes.NewReader(locked.Bytes()), int64(locked.Len()))
	if !errors.Is(err, documents.ErrUnreadable) {
		t.Errorf("Publication = %v, want ErrUnreadable", err)
	}
}

func TestAFileThatOnlyRestrictsItsUseIsRead(t *testing.T) {
	file := memoirs()
	conf := model.NewAESConfiguration("", "bentinho", 256)
	var restricted bytes.Buffer
	if err := api.Encrypt(context.Background(), bytes.NewReader(file), &restricted, conf); err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	if _, err := NewFormat().Publication(context.Background(), bytes.NewReader(restricted.Bytes()), int64(restricted.Len())); err != nil {
		t.Fatalf("Publication: %v", err)
	}
	content, err := NewFormat().Unit(context.Background(), bytes.NewReader(restricted.Bytes()), int64(restricted.Len()), "2")
	if err != nil {
		t.Fatalf("Unit: %v", err)
	}
	if _, err := api.ReadContext(context.Background(), bytes.NewReader(content.Body), model.NewStatelessConfiguration()); err != nil {
		t.Errorf("the page cannot be read without a password: %v", err)
	}
}

func TestWhatIsNoPDFIsUnreadable(t *testing.T) {
	file := []byte("Dom Casmurro")
	for name, call := range map[string]func() error{
		"Publication": func() error {
			_, err := NewFormat().Publication(context.Background(), bytes.NewReader(file), int64(len(file)))
			return err
		},
		"Unit": func() error {
			_, err := NewFormat().Unit(context.Background(), bytes.NewReader(file), int64(len(file)), "1")
			return err
		},
	} {
		if err := call(); !errors.Is(err, documents.ErrUnreadable) {
			t.Errorf("%s = %v, want ErrUnreadable", name, err)
		}
	}
}

func TestACancelledReadAnswersTheCancellation(t *testing.T) {
	file := memoirs()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := NewFormat().Publication(ctx, bytes.NewReader(file), int64(len(file))); !errors.Is(err, context.Canceled) {
		t.Errorf("Publication = %v, want context.Canceled", err)
	}
}

func TestTheOutlineLeadsThroughActionsAndNamedDestinations(t *testing.T) {
	file := buildPDF(
		`<< /Type /Catalog /Pages 2 0 R /Outlines 5 0 R /Names << /Dests 9 0 R >> >>`,
		`<< /Type /Pages /Kids [3 0 R 4 0 R] /Count 2 /MediaBox [0 0 595 842] >>`,
		`<< /Type /Page /Parent 2 0 R >>`,
		`<< /Type /Page /Parent 2 0 R >>`,
		`<< /Type /Outlines /First 6 0 R /Last 8 0 R /Count 3 >>`,
		`<< /Title (  Quincas   Borba ) /Parent 5 0 R /A << /S /GoTo /D [4 0 R /Fit] >> /Next 7 0 R >>`,
		`<< /Title (Humanitas) /Parent 5 0 R /Prev 6 0 R /Next 8 0 R /Dest (humanitas) >>`,
		`<< /Title (The Philosopher's Site) /Parent 5 0 R /Prev 7 0 R /Next 6 0 R /A << /S /URI /URI (https://example.org) >> >>`,
		`<< /Names [(humanitas) [3 0 R /Fit]] >>`,
	)
	publication, err := NewFormat().Publication(context.Background(), bytes.NewReader(file), int64(len(file)))
	if err != nil {
		t.Fatalf("Publication: %v", err)
	}
	want := []documents.Heading{
		{Title: "Quincas Borba", UnitId: "2"},
		{Title: "Humanitas", UnitId: "1"},
		{Title: "The Philosopher's Site"},
	}
	if !reflect.DeepEqual(publication.TableOfContents, want) {
		t.Errorf("TableOfContents = %+v, want %+v", publication.TableOfContents, want)
	}
}
