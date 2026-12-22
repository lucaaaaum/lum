package documents

import (
	"time"

	"lum/ent"
	"lum/internal/domain/catalog"
)

// AgentProfileStatus tells whether an Agent's profile is known yet.
type AgentProfileStatus string

const (
	// ProfilePending: the profile is being looked up.
	ProfilePending AgentProfileStatus = "pending"
	ProfileFound   AgentProfileStatus = "found"
	// ProfileNotFound: no source knew the agent.
	ProfileNotFound AgentProfileStatus = "not_found"
	// ProfileOff: the instance turned the lookups off.
	ProfileOff AgentProfileStatus = "off"
)

type AgentProfileDto struct {
	Status      AgentProfileStatus `json:"status" enum:"pending,found,not_found,off" doc:"pending while lum looks the agent up, found, not_found when no source knew them, or off when the instance turned agent lookups off"`
	Source      string             `json:"source,omitempty" enum:"wikimedia" doc:"The source that knew the agent"`
	Identifier  string             `json:"identifier,omitempty" doc:"The agent's identifier in the source, such as a Wikidata item"`
	URL         string             `json:"url,omitempty" doc:"The agent's page in the source"`
	LookedUpAt  *time.Time         `json:"looked_up_at,omitempty" doc:"When lum last looked the agent up (RFC 3339, UTC)"`
	Portrait    *AgentPortraitDto  `json:"portrait,omitempty" doc:"The agent's portrait, sent by GET /agents/{id}/portrait"`
	Biographies []ProfileTextDto   `json:"biographies" doc:"Biographies, one per language"`
	Quotes      []ProfileTextDto   `json:"quotes" doc:"Quotes of the agent, one per language"`
}

type ProfileTextDto struct {
	Language string    `json:"language" doc:"Language of the text (BCP 47)"`
	Text     string    `json:"text" doc:"The text, plain"`
	Credit   CreditDto `json:"credit" doc:"What the text's license asks to be shown with it"`
}

type AgentPortraitDto struct {
	MediaType string    `json:"media_type" doc:"IANA media type of the image"`
	Width     int       `json:"width" doc:"Width in pixels"`
	Height    int       `json:"height" doc:"Height in pixels"`
	Credit    CreditDto `json:"credit" doc:"What the image's license asks to be shown with it"`
}

type CreditDto struct {
	Creator    string `json:"creator,omitempty" doc:"Who made the work"`
	License    string `json:"license,omitempty" doc:"Short name of its license, such as CC BY-SA 4.0"`
	LicenseURL string `json:"license_url,omitempty" doc:"The license's text"`
	SourceURL  string `json:"source_url,omitempty" doc:"Where the work came from"`
	SourceName string `json:"source_name,omitempty" doc:"The site it came from, such as Wikipedia"`
}

// AgentProfileFromEntity describes a profile lum keeps; profile must be
// loaded with its texts and its portrait (GetAgentProfile).
func AgentProfileFromEntity(profile *ent.AgentProfile) *AgentProfileDto {
	dto := &AgentProfileDto{
		Status:      ProfileNotFound,
		Identifier:  profile.Identifier,
		URL:         profile.URL,
		LookedUpAt:  &profile.LookedUpAt,
		Biographies: []ProfileTextDto{},
		Quotes:      []ProfileTextDto{},
	}
	if profile.Source != nil {
		dto.Status = ProfileFound
		dto.Source = string(*profile.Source)
	}
	for _, text := range profile.Edges.Texts {
		textDto := ProfileTextDto{
			Language: text.Language,
			Text:     text.Text,
			Credit:   CreditDto{Creator: text.Creator, License: text.License, LicenseURL: text.LicenseURL, SourceURL: text.SourceURL, SourceName: text.SourceName},
		}
		switch text.Kind {
		case catalog.ProfileTextBiography:
			dto.Biographies = append(dto.Biographies, textDto)
		case catalog.ProfileTextQuote:
			dto.Quotes = append(dto.Quotes, textDto)
		}
	}
	if portrait := profile.Edges.Portrait; portrait != nil {
		dto.Portrait = &AgentPortraitDto{
			MediaType: portrait.MediaType,
			Width:     portrait.Width,
			Height:    portrait.Height,
			Credit:    CreditDto{Creator: portrait.Creator, License: portrait.License, LicenseURL: portrait.LicenseURL, SourceURL: portrait.SourceURL, SourceName: portrait.SourceName},
		}
	}
	return dto
}

// UnknownAgentProfile describes a profile lum has not looked up: pending
// while some source is turned on, off otherwise.
func UnknownAgentProfile(lookups bool) *AgentProfileDto {
	status := ProfileOff
	if lookups {
		status = ProfilePending
	}
	return &AgentProfileDto{Status: status, Biographies: []ProfileTextDto{}, Quotes: []ProfileTextDto{}}
}
