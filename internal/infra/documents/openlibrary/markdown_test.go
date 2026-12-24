package openlibrary

import "testing"

func TestPlain(t *testing.T) {
	cases := map[string]struct{ description, want string }{
		"text as it is":       {"2 * 3 * 4, by snake_case_name", "2 * 3 * 4, by snake_case_name"},
		"emphasis":            {"**Dom Casmurro** is *a novel* by _Machado_.", "Dom Casmurro is a novel by Machado."},
		"links":               {"(Source: [Wikipedia](https://en.wikipedia.org/wiki/Dom_Casmurro_(novel)))", "(Source: Wikipedia)"},
		"links by reference":  {"See [Capitu][1].\n\n  [1]: https://openlibrary.org/works/OL1W", "See Capitu."},
		"other records":       {"About Capitu.\r\n\r\n----------\r\nContains:\r\n- [One](https://openlibrary.org/works/OL1W)", "About Capitu."},
		"a rule at the start": {"---\nAbout Capitu.", "---\nAbout Capitu."},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if got := plain(text(c.description)); got != c.want {
				t.Errorf("plain(%q) = %q, want %q", c.description, got, c.want)
			}
		})
	}
}
