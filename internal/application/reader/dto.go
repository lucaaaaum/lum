package reader

import (
	"github.com/google/uuid"

	"lum/ent"
	"lum/internal/domain/documents"
	"lum/internal/domain/reader"
)

type ProfileDto struct {
	Id          uuid.UUID       `json:"id" doc:"Unique identifier of the profile (UUIDv7)"`
	Name        string          `json:"name" doc:"Name the user gave the profile, such as the device it is for"`
	Flow        ProfileFlowDto  `json:"flow" doc:"How the reader moves through a book: pages turned one at a time, or continuous scrolling"`
	FetchAhead  ProfilePagesDto `json:"fetch_ahead" doc:"How many pages forward the reader fetches beyond the one shown, a page being a screen when scrolling; never more than the instance allows"`
	FetchBehind ProfilePagesDto `json:"fetch_behind" doc:"How many pages back the reader fetches beyond the one shown, a page being a screen when scrolling; never more than the instance allows"`
}

type ProfileFlowDto struct {
	Value      reader.Flow `json:"value" enum:"paged,scrolled"`
	Customized bool        `json:"customized" doc:"Whether the profile sets this setting; otherwise it takes its default"`
}

type ProfilePagesDto struct {
	Value      int  `json:"value" minimum:"0"`
	Customized bool `json:"customized" doc:"Whether the profile sets this setting; otherwise it takes the user's own setting"`
}

// ProfileFromEntity shows each setting in force: the profile's own, else the
// System Default, or, for how far the reader fetches, the user's setting,
// never more than the instance's limit.
func ProfileFromEntity(profile *ent.ReaderProfile, account *ent.UserSettings, limit documents.ReaderFetch) *ProfileDto {
	flow := reader.SystemDefault().Flow
	if profile.Flow != nil {
		flow = *profile.Flow
	}
	fetch := limit.Within(
		firstOf(profile.FetchAhead, account.ReaderFetchAhead),
		firstOf(profile.FetchBehind, account.ReaderFetchBehind),
	)
	return &ProfileDto{
		Id:          profile.ID,
		Name:        profile.Name,
		Flow:        ProfileFlowDto{Value: flow, Customized: profile.Flow != nil},
		FetchAhead:  ProfilePagesDto{Value: fetch.Ahead, Customized: profile.FetchAhead != nil},
		FetchBehind: ProfilePagesDto{Value: fetch.Behind, Customized: profile.FetchBehind != nil},
	}
}

func firstOf(values ...*int) *int {
	for _, value := range values {
		if value != nil {
			return value
		}
	}
	return nil
}
