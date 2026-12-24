package documents

import "testing"

func TestPlainText(t *testing.T) {
	cases := map[string]struct{ description, want string }{
		"text as it is":     {"Bento tells of Capitu.\n\nHe may be wrong.", "Bento tells of Capitu.\n\nHe may be wrong."},
		"paragraphs":        {"<div>\n<p>Bento tells of <i>Capitu</i>.</p>\n<p class=\"x\">He may be wrong.</p></div>", "Bento tells of Capitu.\n\nHe may be wrong."},
		"line breaks":       {"Bento<br/>Capitu<BR>Escobar", "Bento\nCapitu\nEscobar"},
		"entities":          {"Bento &amp; Capitu&nbsp;&#8212; 1899", "Bento & Capitu — 1899"},
		"a tag cut short":   {"Bento tells of Capitu.<p class=\"x", "Bento tells of Capitu."},
		"less than, no tag": {"1 < 2 and 3 > 2", "1 < 2 and 3 > 2"},
		"only markup":       {"<p> </p>", ""},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if got := PlainText(c.description); got != c.want {
				t.Errorf("PlainText(%q) = %q, want %q", c.description, got, c.want)
			}
		})
	}
}
