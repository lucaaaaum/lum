package documents

import "time"

// PageTimeDto is the time the user spent on one page of a document.
type PageTimeDto struct {
	Page       int       `json:"page" doc:"The page, numbered from 0 in reading order as the publication's units fill them"`
	Seconds    int       `json:"seconds" doc:"All the time the user spent on the page, in seconds, each visit counted as reading only from 5 seconds and up to 120"`
	LastReadAt time.Time `json:"last_read_at" doc:"When the user last came to the page (RFC 3339)"`
}

func PageTimeFromDomain(t PageTime) PageTimeDto {
	return PageTimeDto{Page: t.Page, Seconds: t.Seconds, LastReadAt: t.LastReadAt}
}
