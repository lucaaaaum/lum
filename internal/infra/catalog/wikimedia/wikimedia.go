// Package wikimedia finds agents in Wikidata and fills their profiles from
// the Wikimedia projects it links to: the portrait from Wikimedia Commons, the
// biography from Wikipedia and a quote from Wikiquote.
package wikimedia

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"lum/internal/domain/catalog"
)

// maxResponseBytes bounds what is read from an answer, which comes from a
// server lum does not control.
const maxResponseBytes = 4 << 20

// maxPortraitBytes bounds a downloaded portrait; a thumbnail of portraitWidth
// is far smaller.
const maxPortraitBytes = 4 << 20

// portraitWidth is the width of the thumbnail lum keeps: twice what the
// profile shows, for high-density screens, and no more, since the original
// can be a scan of hundreds of megapixels.
const portraitWidth = 480

// maxCandidates bounds the items examined per search, so a common name never
// costs more than one request for their claims.
const maxCandidates = 10

const (
	textLicense    = "CC BY-SA 4.0"
	textLicenseURL = "https://creativecommons.org/licenses/by-sa/4.0/"
)

// Endpoints are where each project answers; {lang} in Wikipedia and Wikiquote
// is replaced by the wiki's language code.
type Endpoints struct {
	Wikidata  string
	Commons   string
	Wikipedia string
	Wikiquote string
}

// DefaultEndpoints are the Wikimedia projects themselves.
func DefaultEndpoints() Endpoints {
	return Endpoints{
		Wikidata:  "https://www.wikidata.org",
		Commons:   "https://commons.wikimedia.org",
		Wikipedia: "https://{lang}.wikipedia.org",
		Wikiquote: "https://{lang}.wikiquote.org",
	}
}

type Source struct {
	endpoints Endpoints
	client    *http.Client
	userAgent string
}

// New returns a source that asks the projects at endpoints. Wikimedia's
// policy asks every client to identify itself, hence the User-Agent.
func New(endpoints Endpoints, client *http.Client, userAgent string) *Source {
	return &Source{endpoints: endpoints, client: client, userAgent: userAgent}
}

func (s *Source) Profile(ctx context.Context, query catalog.AgentQuery) (*catalog.AgentProfile, error) {
	languages := wikiLanguages(query.Languages)
	found, err := s.find(ctx, query, languages)
	if err != nil {
		return nil, err
	}
	profile := &catalog.AgentProfile{Identifiers: found.identifiers()}
	if file := found.firstString("P18"); file != "" {
		if profile.Portrait, err = s.portrait(ctx, file); err != nil {
			return nil, err
		}
	}
	for _, language := range languages {
		if link, ok := found.Sitelinks[language+"wiki"]; ok {
			text, err := s.biography(ctx, language, link)
			if err != nil {
				return nil, err
			}
			if text != nil {
				profile.Texts = append(profile.Texts, *text)
			}
		}
	}
	for _, language := range languages {
		if link, ok := found.Sitelinks[language+"wikiquote"]; ok {
			text, err := s.quote(ctx, language, link)
			if err != nil {
				return nil, err
			}
			if text != nil {
				profile.Texts = append(profile.Texts, *text)
			}
		}
	}
	return profile, nil
}

// wikiLanguages turns BCP 47 tags into the language codes of the wikis, which
// carry no region: pt-BR reads the Portuguese Wikipedia.
func wikiLanguages(tags []string) []string {
	var languages []string
	for _, tag := range tags {
		base, _, _ := strings.Cut(strings.ToLower(tag), "-")
		if base != "" && !slices.Contains(languages, base) {
			languages = append(languages, base)
		}
	}
	if len(languages) == 0 {
		return []string{"en"}
	}
	return languages
}

type entity struct {
	Id        string                `json:"id"`
	Claims    map[string][]claim    `json:"claims"`
	Sitelinks map[string]siteLink   `json:"sitelinks"`
	Labels    map[string]labelValue `json:"labels"`
}

type claim struct {
	Mainsnak struct {
		Datavalue struct {
			Value json.RawMessage `json:"value"`
		} `json:"datavalue"`
	} `json:"mainsnak"`
	Rank string `json:"rank"`
}

type siteLink struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}

type labelValue struct {
	Value string `json:"value"`
}

const (
	propertyInstanceOf = "P31"
	propertyOccupation = "P106"
	propertyBirth      = "P569"
	propertyDeath      = "P570"
	itemHuman          = "Q5"
)

// writing are the occupations that make a person found only by name the
// author lum holds: a novelist named like the Agent, rather than a footballer.
var writing = []string{
	"Q36180",    // writer
	"Q482980",   // author
	"Q6625963",  // novelist
	"Q49757",    // poet
	"Q214917",   // playwright
	"Q11774202", // essayist
	"Q4853732",  // children's writer
	"Q18844224", // science fiction writer
	"Q333634",   // translator
	"Q1930187",  // journalist
	"Q28389",    // screenwriter
	"Q1607826",  // editor
	"Q4964182",  // philosopher
	"Q201788",   // historian
	"Q15949613", // short story writer
	"Q1028181",  // painter, for the illustrators of picture books
	"Q644687",   // illustrator
	"Q715301",   // comics artist
	"Q1622272",  // university teacher, for the authors of textbooks
	"Q901",      // scientist
}

// find reads the Wikidata item the query already names, or else searches
// Wikidata for the agent's names and keeps the first human the search ranks
// whose years match the catalog's. When the catalog knows no year, only a
// writer matches, so a homonym is not taken for the author.
func (s *Source) find(ctx context.Context, query catalog.AgentQuery, languages []string) (*entity, error) {
	if id := query.Identifier(catalog.AgentIdentifierWikidata); id != "" {
		entities, err := s.entities(ctx, []string{id}, languages)
		if err != nil {
			return nil, err
		}
		if known, ok := entities[id]; ok && known.Id == id {
			return &known, nil
		}
	}
	var ids []string
	for _, name := range distinctNames(query) {
		for _, language := range languages {
			found, err := s.search(ctx, name, language)
			if err != nil {
				return nil, err
			}
			for _, id := range found {
				if !slices.Contains(ids, id) && len(ids) < maxCandidates {
					ids = append(ids, id)
				}
			}
		}
	}
	if len(ids) == 0 {
		return nil, catalog.ErrAgentNotFound
	}
	entities, err := s.entities(ctx, ids, languages)
	if err != nil {
		return nil, err
	}
	for _, id := range ids {
		candidate, ok := entities[id]
		if ok && matches(candidate, query) {
			return &candidate, nil
		}
	}
	return nil, catalog.ErrAgentNotFound
}

func distinctNames(query catalog.AgentQuery) []string {
	names := []string{query.Name}
	if query.SortName != "" && query.SortName != query.Name && !strings.Contains(query.SortName, ",") {
		names = append(names, query.SortName)
	}
	return names
}

func (s *Source) search(ctx context.Context, name, language string) ([]string, error) {
	parameters := url.Values{
		"action":   {"wbsearchentities"},
		"search":   {name},
		"language": {language},
		"uselang":  {language},
		"type":     {"item"},
		"limit":    {strconv.Itoa(maxCandidates)},
		"format":   {"json"},
	}
	var answer struct {
		Search []struct {
			Id string `json:"id"`
		} `json:"search"`
	}
	if err := s.get(ctx, s.endpoints.Wikidata+"/w/api.php?"+parameters.Encode(), &answer); err != nil {
		return nil, err
	}
	ids := make([]string, len(answer.Search))
	for i, result := range answer.Search {
		ids[i] = result.Id
	}
	return ids, nil
}

func (s *Source) entities(ctx context.Context, ids []string, languages []string) (map[string]entity, error) {
	var sites []string
	for _, language := range languages {
		sites = append(sites, language+"wiki", language+"wikiquote")
	}
	parameters := url.Values{
		"action":     {"wbgetentities"},
		"ids":        {strings.Join(ids, "|")},
		"props":      {"claims|sitelinks/urls"},
		"sitefilter": {strings.Join(sites, "|")},
		"format":     {"json"},
	}
	var answer struct {
		Entities map[string]entity `json:"entities"`
	}
	if err := s.get(ctx, s.endpoints.Wikidata+"/w/api.php?"+parameters.Encode(), &answer); err != nil {
		return nil, err
	}
	return answer.Entities, nil
}

func matches(candidate entity, query catalog.AgentQuery) bool {
	if !slices.Contains(candidate.items(propertyInstanceOf), itemHuman) {
		return false
	}
	if query.BeginYear == nil && query.EndYear == nil {
		return slices.ContainsFunc(candidate.items(propertyOccupation), func(occupation string) bool {
			return slices.Contains(writing, occupation)
		})
	}
	return sameYear(query.BeginYear, candidate.years(propertyBirth)) &&
		sameYear(query.EndYear, candidate.years(propertyDeath))
}

// sameYear allows a year's difference, since sources disagree on dates near
// the turn of a year and on the calendar of old ones.
func sameYear(known *int, candidates []int) bool {
	if known == nil {
		return true
	}
	return slices.ContainsFunc(candidates, func(year int) bool {
		return year >= *known-1 && year <= *known+1
	})
}

func (e entity) values(property string) []json.RawMessage {
	var values []json.RawMessage
	for _, c := range e.Claims[property] {
		if c.Rank != "deprecated" && len(c.Mainsnak.Datavalue.Value) > 0 {
			values = append(values, c.Mainsnak.Datavalue.Value)
		}
	}
	return values
}

func (e entity) items(property string) []string {
	var ids []string
	for _, value := range e.values(property) {
		var item struct {
			Id string `json:"id"`
		}
		if json.Unmarshal(value, &item) == nil && item.Id != "" {
			ids = append(ids, item.Id)
		}
	}
	return ids
}

// years reads Wikidata's times, written "+1839-06-21T00:00:00Z" or, before
// the common era, "-0350-00-00T00:00:00Z".
func (e entity) years(property string) []int {
	var years []int
	for _, value := range e.values(property) {
		var t struct {
			Time string `json:"time"`
		}
		if json.Unmarshal(value, &t) != nil || len(t.Time) < 2 {
			continue
		}
		digits, _, _ := strings.Cut(t.Time[1:], "-")
		year, err := strconv.Atoi(digits)
		if err != nil {
			continue
		}
		if t.Time[0] == '-' {
			year = -year
		}
		years = append(years, year)
	}
	return years
}

// identifierProperties are the Wikidata properties holding the identifiers
// lum keeps for an agent.
var identifierProperties = []struct {
	property string
	scheme   catalog.AgentIdentifierScheme
}{
	{"P648", catalog.AgentIdentifierOpenLibrary},
	{"P214", catalog.AgentIdentifierVIAF},
	{"P213", catalog.AgentIdentifierISNI},
}

func (e entity) identifiers() []catalog.AgentIdentifier {
	identifiers := []catalog.AgentIdentifier{{Scheme: catalog.AgentIdentifierWikidata, Value: e.Id}}
	for _, known := range identifierProperties {
		if value := strings.ReplaceAll(e.firstString(known.property), " ", ""); value != "" {
			identifiers = append(identifiers, catalog.AgentIdentifier{Scheme: known.scheme, Value: value})
		}
	}
	return identifiers
}

func (e entity) firstString(property string) string {
	for _, value := range e.values(property) {
		var s string
		if json.Unmarshal(value, &s) == nil && s != "" {
			return s
		}
	}
	return ""
}

// portrait asks Commons for a thumbnail of the file and for the credit its
// license asks for, and downloads the thumbnail. A file Commons does not
// describe, or whose thumbnail is not a raster image, gives no portrait.
func (s *Source) portrait(ctx context.Context, file string) (*catalog.Portrait, error) {
	parameters := url.Values{
		"action":              {"query"},
		"titles":              {"File:" + file},
		"prop":                {"imageinfo"},
		"iiprop":              {"url|extmetadata"},
		"iiurlwidth":          {strconv.Itoa(portraitWidth)},
		"iiextmetadatafilter": {"Artist|LicenseShortName|LicenseUrl|AttributionRequired"},
		"format":              {"json"},
		"formatversion":       {"2"},
	}
	var answer struct {
		Query struct {
			Pages []struct {
				Missing   bool `json:"missing"`
				Imageinfo []struct {
					ThumbURL       string                      `json:"thumburl"`
					ThumbWidth     int                         `json:"thumbwidth"`
					ThumbHeight    int                         `json:"thumbheight"`
					DescriptionURL string                      `json:"descriptionurl"`
					Extmetadata    map[string]extmetadataValue `json:"extmetadata"`
				} `json:"imageinfo"`
			} `json:"pages"`
		} `json:"query"`
	}
	if err := s.get(ctx, s.endpoints.Commons+"/w/api.php?"+parameters.Encode(), &answer); err != nil {
		return nil, err
	}
	if len(answer.Query.Pages) == 0 || answer.Query.Pages[0].Missing || len(answer.Query.Pages[0].Imageinfo) == 0 {
		return nil, nil
	}
	info := answer.Query.Pages[0].Imageinfo[0]
	if !isWebAddress(info.ThumbURL) {
		return nil, nil
	}
	content, mediaType, err := s.download(ctx, info.ThumbURL)
	if err != nil || content == nil {
		return nil, err
	}
	return &catalog.Portrait{
		MediaType: mediaType,
		Content:   content,
		Width:     info.ThumbWidth,
		Height:    info.ThumbHeight,
		Credit: catalog.License{
			Creator:    plainText(info.Extmetadata["Artist"].Value),
			Name:       plainText(info.Extmetadata["LicenseShortName"].Value),
			URL:        info.Extmetadata["LicenseUrl"].Value,
			Source:     info.DescriptionURL,
			SourceName: "Wikimedia Commons",
		},
	}, nil
}

func isWebAddress(address string) bool {
	parsed, err := url.Parse(address)
	return err == nil && (parsed.Scheme == "https" || parsed.Scheme == "http") && parsed.Host != ""
}

type extmetadataValue struct {
	Value string `json:"value"`
}

// rasterTypes are the images lum keeps: a thumbnail of an SVG comes as PNG,
// and an SVG itself could carry scripts.
var rasterTypes = []string{"image/jpeg", "image/png", "image/webp", "image/gif"}

func (s *Source) download(ctx context.Context, address string) ([]byte, string, error) {
	response, err := s.do(ctx, address, "image/*")
	if err != nil {
		return nil, "", err
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusNotFound {
		return nil, "", nil
	}
	if response.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("wikimedia: GET %s: %s", address, response.Status)
	}
	mediaType, _, _ := mime.ParseMediaType(response.Header.Get("Content-Type"))
	if !slices.Contains(rasterTypes, mediaType) {
		return nil, "", nil
	}
	content, err := io.ReadAll(io.LimitReader(response.Body, maxPortraitBytes+1))
	if err != nil {
		return nil, "", fmt.Errorf("wikimedia: reading %s: %w", address, err)
	}
	if len(content) > maxPortraitBytes {
		return nil, "", nil
	}
	return content, mediaType, nil
}

// biography reads the introduction of the agent's Wikipedia article as plain
// text, the part above its first heading.
func (s *Source) biography(ctx context.Context, language string, link siteLink) (*catalog.ProfileText, error) {
	parameters := url.Values{
		"action":        {"query"},
		"titles":        {link.Title},
		"prop":          {"extracts"},
		"exintro":       {"1"},
		"explaintext":   {"1"},
		"redirects":     {"1"},
		"format":        {"json"},
		"formatversion": {"2"},
	}
	var answer struct {
		Query struct {
			Pages []struct {
				Missing bool   `json:"missing"`
				Extract string `json:"extract"`
			} `json:"pages"`
		} `json:"query"`
	}
	if err := s.get(ctx, wiki(s.endpoints.Wikipedia, language)+"/w/api.php?"+parameters.Encode(), &answer); err != nil {
		return nil, err
	}
	if len(answer.Query.Pages) == 0 || answer.Query.Pages[0].Missing {
		return nil, nil
	}
	text := strings.TrimSpace(answer.Query.Pages[0].Extract)
	if text == "" {
		return nil, nil
	}
	return &catalog.ProfileText{
		Kind:     catalog.ProfileTextBiography,
		Language: language,
		Text:     truncate(text, maxBiographyLength),
		Credit:   textCredit(link, "Wikipedia"),
	}, nil
}

// maxBiographyLength bounds a biography; an introduction runs longer only
// for the most written-about people, and the profile links to the rest.
const maxBiographyLength = 4000

func textCredit(link siteLink, project string) catalog.License {
	return catalog.License{
		Creator:    project,
		Name:       textLicense,
		URL:        textLicenseURL,
		Source:     link.URL,
		SourceName: project,
	}
}

func wiki(template, language string) string {
	return strings.ReplaceAll(template, "{lang}", language)
}

// quote reads the agent's page on Wikiquote and keeps the first quote it
// lists among the agent's own, skipping the sections of quotes about them or
// wrongly attributed to them.
func (s *Source) quote(ctx context.Context, language string, link siteLink) (*catalog.ProfileText, error) {
	parameters := url.Values{
		"action":        {"parse"},
		"page":          {link.Title},
		"prop":          {"wikitext"},
		"redirects":     {"1"},
		"format":        {"json"},
		"formatversion": {"2"},
	}
	var answer struct {
		Parse struct {
			Wikitext string `json:"wikitext"`
		} `json:"parse"`
	}
	if err := s.get(ctx, wiki(s.endpoints.Wikiquote, language)+"/w/api.php?"+parameters.Encode(), &answer); err != nil {
		return nil, err
	}
	text := firstQuote(answer.Parse.Wikitext)
	if text == "" {
		return nil, nil
	}
	return &catalog.ProfileText{
		Kind:     catalog.ProfileTextQuote,
		Language: language,
		Text:     text,
		Credit:   textCredit(link, "Wikiquote"),
	}, nil
}

func (s *Source) get(ctx context.Context, address string, v any) error {
	response, err := s.do(ctx, address, "application/json")
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("wikimedia: GET %s: %s", address, response.Status)
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, maxResponseBytes)).Decode(v); err != nil {
		return fmt.Errorf("wikimedia: decoding %s: %w", address, err)
	}
	return nil
}

func (s *Source) do(ctx context.Context, address, accept string) (*http.Response, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Accept", accept)
	request.Header.Set("User-Agent", s.userAgent)
	response, err := s.client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("wikimedia: %w", err)
	}
	return response, nil
}
