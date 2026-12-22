package documents

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"github.com/google/uuid"

	"lum/ent"
	"lum/ent/agent"
	"lum/ent/agentportrait"
	"lum/ent/agentprofile"
	"lum/ent/agentprofiletext"
	"lum/internal/domain/catalog"
)

// ProfileQuery describes an Agent to an external source: its names and the
// years of its begin and end dates. Only persons are looked up, since
// telling a collective agent from its homonyms needs more than its years;
// for any other kind it returns false.
func ProfileQuery(ctx context.Context, client *ent.Client, agentId uuid.UUID, languages []string) (catalog.AgentQuery, bool, error) {
	found, err := client.Agent.Get(ctx, agentId)
	if err != nil {
		return catalog.AgentQuery{}, false, err
	}
	if found.Kind != agent.KindPerson {
		return catalog.AgentQuery{}, false, nil
	}
	return catalog.AgentQuery{
		Name:      found.Name,
		SortName:  found.SortName,
		BeginYear: yearOf(found.BeginDateSort),
		EndYear:   yearOf(found.EndDateSort),
		Languages: languages,
	}, true, nil
}

// yearOf reads the year of an EDTF date's sort key, the Unix time of its
// earliest bound.
func yearOf(sortKey *int64) *int {
	if sortKey == nil {
		return nil
	}
	year := time.Unix(*sortKey, 0).UTC().Year()
	return &year
}

// SaveAgentProfile replaces what lum keeps of an Agent's profile with what
// source found, or records that no source knew the agent when profile is
// nil, so a profile is looked up once rather than on every visit.
func SaveAgentProfile(ctx context.Context, client *ent.Client, agentId uuid.UUID, source catalog.AgentSourceName, profile *catalog.AgentProfile) error {
	if _, err := client.Agent.Get(ctx, agentId); err != nil {
		return err
	}
	if _, err := client.AgentProfile.Delete().Where(agentprofile.AgentID(agentId)).Exec(ctx); err != nil {
		return err
	}
	create := client.AgentProfile.Create().SetAgentID(agentId)
	if profile == nil {
		return create.Exec(ctx)
	}
	saved, err := create.
		SetSource(source).
		SetIdentifier(profile.Identifier).
		SetURL(profile.URL).
		Save(ctx)
	if err != nil {
		return err
	}
	for _, text := range profile.Texts {
		err := client.AgentProfileText.Create().
			SetProfileID(saved.ID).
			SetKind(text.Kind).
			SetLanguage(text.Language).
			SetText(text.Text).
			SetCreator(text.Credit.Creator).
			SetLicense(text.Credit.Name).
			SetLicenseURL(text.Credit.URL).
			SetSourceURL(text.Credit.Source).
			SetSourceName(text.Credit.SourceName).
			Exec(ctx)
		if err != nil {
			return err
		}
	}
	if portrait := profile.Portrait; portrait != nil {
		digest := sha256.Sum256(portrait.Content)
		return client.AgentPortrait.Create().
			SetProfileID(saved.ID).
			SetMediaType(portrait.MediaType).
			SetContent(portrait.Content).
			SetSha256(hex.EncodeToString(digest[:])).
			SetWidth(portrait.Width).
			SetHeight(portrait.Height).
			SetCreator(portrait.Credit.Creator).
			SetLicense(portrait.Credit.Name).
			SetLicenseURL(portrait.Credit.URL).
			SetSourceURL(portrait.Credit.Source).
			SetSourceName(portrait.Credit.SourceName).
			Exec(ctx)
	}
	return nil
}

// GetAgentProfile returns what lum keeps of the profile of an Agent the
// viewer sees, with its texts and its portrait's details but not its bytes,
// or nil when it has not been looked up.
func GetAgentProfile(ctx context.Context, client *ent.Client, viewerId uuid.UUID, agentId uuid.UUID) (*ent.AgentProfile, error) {
	if _, err := client.Agent.Query().Where(agent.ID(agentId), AgentVisibleTo(viewerId)).OnlyID(ctx); err != nil {
		return nil, err
	}
	profile, err := client.AgentProfile.Query().
		Where(agentprofile.AgentID(agentId)).
		WithTexts(func(q *ent.AgentProfileTextQuery) {
			q.Order(agentprofiletext.ByKind(), agentprofiletext.ByLanguage())
		}).
		WithPortrait(func(q *ent.AgentPortraitQuery) {
			q.Select(portraitDetails...)
		}).
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	return profile, err
}

// portraitDetails are the columns of a portrait but its bytes.
var portraitDetails = []string{
	agentportrait.FieldID,
	agentportrait.FieldProfileID,
	agentportrait.FieldMediaType,
	agentportrait.FieldSha256,
	agentportrait.FieldWidth,
	agentportrait.FieldHeight,
	agentportrait.FieldCreator,
	agentportrait.FieldLicense,
	agentportrait.FieldLicenseURL,
	agentportrait.FieldSourceURL,
	agentportrait.FieldSourceName,
}

// GetAgentPortrait returns the portrait of an Agent the viewer sees.
func GetAgentPortrait(ctx context.Context, client *ent.Client, viewerId uuid.UUID, agentId uuid.UUID) (*ent.AgentPortrait, error) {
	return client.AgentPortrait.Query().
		Where(agentportrait.HasProfileWith(
			agentprofile.AgentID(agentId),
			agentprofile.HasAgentWith(AgentVisibleTo(viewerId)),
		)).
		Only(ctx)
}
