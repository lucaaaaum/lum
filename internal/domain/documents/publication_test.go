package documents

import "testing"

func TestPagesOfAPublication(t *testing.T) {
	for name, test := range map[string]struct {
		publication Publication
		want        int
	}{
		"nothing to read":            {Publication{Layout: LayoutReflowable}, 0},
		"every page of a PDF":        {Publication{Layout: LayoutFixed, ReadingOrder: []Unit{{Characters: 5000}, {}, {}}}, 3},
		"text estimated by the page": {Publication{Layout: LayoutReflowable, ReadingOrder: []Unit{{Characters: 1800}, {Characters: 1801}}}, 3},
		"a unit of images is a page": {Publication{Layout: LayoutReflowable, ReadingOrder: []Unit{{}, {Characters: 10}}}, 2},
	} {
		t.Run(name, func(t *testing.T) {
			if got := test.publication.Pages(); got != test.want {
				t.Errorf("Pages() = %d, want %d", got, test.want)
			}
		})
	}
}
