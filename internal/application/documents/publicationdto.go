package documents

import (
	documentsdomain "lum/internal/domain/documents"
)

type PublicationDto struct {
	Layout          documentsdomain.Layout    `json:"layout" enum:"reflowable,fixed" doc:"Whether the units reflow to the reader's settings (reflowable) or keep the pages their author laid out (fixed)"`
	Direction       documentsdomain.Direction `json:"direction" enum:"ltr,rtl,auto" doc:"Order in which pages progress: left to right, right to left, or auto, following the language of the text"`
	Language        string                    `json:"language,omitempty" doc:"Main language of the publication, as a BCP 47 tag (RFC 5646), which a unit naming none of its own is in; absent when the file does not tell"`
	Textless        bool                      `json:"textless,omitempty" doc:"Whether no unit holds text, as in a scanned PDF never put through OCR, so a screen reader finds nothing to read in it"`
	ReadingOrder    []UnitDto                 `json:"reading_order" doc:"Units of the publication in reading order"`
	TableOfContents []HeadingDto              `json:"table_of_contents" doc:"Table of contents, as a tree"`
	Resources       []ResourceDto             `json:"resources" doc:"Resources the units need: stylesheets, fonts, images and media"`
}

type UnitDto struct {
	Id         string   `json:"id" doc:"Identifier of the unit within the publication"`
	MediaType  string   `json:"media_type" doc:"IANA media type of the unit's content (RFC 6838), such as application/xhtml+xml"`
	Linear     bool     `json:"linear" doc:"Whether the unit belongs to the main reading flow; false for parts read only when something links to them, such as notes"`
	Characters int      `json:"characters" doc:"Characters of text the unit holds, for measuring progress through the publication before every unit is loaded"`
	Pages      int      `json:"pages" doc:"Pages the unit would fill in print: one for a page of a fixed layout, and an estimate from the text, at least one, for a reflowable unit. The book's pages are numbered in reading order from these, so a place in the text falls on the same page on every screen"`
	Resources  []string `json:"resources" doc:"Identifiers of the resources the unit needs, directly or through its stylesheets"`
	Width      float64  `json:"width,omitempty" doc:"Width of a fixed-layout unit's page, in CSS pixels; absent for a reflowable unit"`
	Height     float64  `json:"height,omitempty" doc:"Height of a fixed-layout unit's page, in CSS pixels; absent for a reflowable unit"`
}

type HeadingDto struct {
	Title    string       `json:"title" doc:"Title of the entry"`
	UnitId   string       `json:"unit_id,omitempty" doc:"Unit the entry leads to; absent for an entry that only groups others"`
	Fragment string       `json:"fragment,omitempty" doc:"Identifier of the element within the unit where the entry starts; absent when it starts at the beginning of the unit"`
	Children []HeadingDto `json:"children" doc:"Entries nested under this one"`
}

type ResourceDto struct {
	Id        string                  `json:"id" doc:"Identifier of the resource within the publication"`
	MediaType string                  `json:"media_type" doc:"IANA media type of the resource (RFC 6838)"`
	Width     int                     `json:"width,omitempty" doc:"Width of an image, in pixels; absent when unknown"`
	Height    int                     `json:"height,omitempty" doc:"Height of an image, in pixels; absent when unknown"`
	Loading   documentsdomain.Loading `json:"loading" enum:"eager,lazy" doc:"When the reader fetches the resource: eager, with the unit, because the text cannot be laid out without it (stylesheets, fonts); lazy, as it comes close to the screen"`
}

func FromPublication(p *documentsdomain.Publication) *PublicationDto {
	dto := &PublicationDto{
		Layout:          p.Layout,
		Direction:       p.Direction,
		Language:        p.Language,
		Textless:        p.Textless,
		ReadingOrder:    make([]UnitDto, len(p.ReadingOrder)),
		TableOfContents: headingDtos(p.TableOfContents),
		Resources:       make([]ResourceDto, len(p.Resources)),
	}
	for i, unit := range p.ReadingOrder {
		dto.ReadingOrder[i] = UnitDto{
			Id:         unit.Id,
			MediaType:  unit.MediaType,
			Linear:     unit.Linear,
			Characters: unit.Characters,
			Pages:      p.PagesOf(i),
			Resources:  nonNil(unit.Resources),
			Width:      unit.Width,
			Height:     unit.Height,
		}
	}
	for i, resource := range p.Resources {
		dto.Resources[i] = ResourceDto{
			Id:        resource.Id,
			MediaType: resource.MediaType,
			Width:     resource.Width,
			Height:    resource.Height,
			Loading:   resource.Loading,
		}
	}
	return dto
}

func headingDtos(headings []documentsdomain.Heading) []HeadingDto {
	dtos := make([]HeadingDto, len(headings))
	for i, heading := range headings {
		dtos[i] = HeadingDto{
			Title:    heading.Title,
			UnitId:   heading.UnitId,
			Fragment: heading.Fragment,
			Children: headingDtos(heading.Children),
		}
	}
	return dtos
}

// Clients read every list as an array, never as null.
func nonNil(ids []string) []string {
	if ids == nil {
		return []string{}
	}
	return ids
}
