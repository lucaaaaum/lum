package system

import (
	"lum/internal/domain/auth"
	"lum/internal/domain/catalog"
	"lum/internal/domain/documents"
	"lum/internal/domain/sharing"
)

// SystemSettingsDto groups the settings as the configuration file does, each with
// its value in force and whether the file or the environment locks it.
type SystemSettingsDto struct {
	Instance    InstanceSettingsDto    `json:"instance"`
	Auth        AuthSettingsDto        `json:"auth"`
	Documents   DocumentsSettingsDto   `json:"documents"`
	Reading     ReadingSettingsDto     `json:"reading"`
	Annotations AnnotationsSettingsDto `json:"annotations"`
	Library     LibrarySettingsDto     `json:"library"`
	Metadata    MetadataSettingsDto    `json:"metadata"`
	Reader      ReaderSettingsDto      `json:"reader"`
}

type InstanceSettingsDto struct {
	Name TextSettingDto `json:"name" doc:"What clients show for this lum, such as the name of the library that runs it"`
}

type AuthSettingsDto struct {
	Registration   RegistrationSettingDto   `json:"registration" doc:"Who may create an account once the administrator's exists"`
	UserVisibility UserVisibilitySettingDto `json:"user_visibility" doc:"Whether users see one another's accounts"`
}

type DocumentsSettingsDto struct {
	Download       DocumentDownloadSettingDto       `json:"download" doc:"Whether users who see a Document may download its whole file"`
	Identification DocumentIdentificationSettingDto `json:"identification" doc:"Who may tell lum which publication a Document is, among the users who see it: the administrator alone (admin), its owner (owner), its owner and whoever they let (owner_choice), or anyone (everyone)"`
}

type ReadingSettingsDto struct {
	Visibility ReadingVisibilitySettingDto `json:"visibility" doc:"Whether users may see one another's readings (status, rating and progress) of the documents they see"`
}

type AnnotationsSettingsDto struct {
	Visibility AnnotationVisibilitySettingDto `json:"visibility" doc:"Whether users may see one another's public highlights and notes on the documents they see"`
}

type LibrarySettingsDto struct {
	Layout   LibraryLayoutSettingDto `json:"layout" doc:"Where stored files go and whether they follow changes to the catalog"`
	Template TextSettingDto          `json:"template" doc:"Where the layout places a cataloged file, with fields such as {author} and {title}"`
}

type MetadataSettingsDto struct {
	Sources      MetadataSourcesSettingDto `json:"sources" doc:"External catalogs that fill in what a file leaves out, in order of preference; none turns lookups off"`
	AgentSources AgentSourcesSettingDto    `json:"agent_sources" doc:"External sources of agents' portraits, biographies and quotes, in order of preference; none turns their lookups off"`
}

type ReaderSettingsDto struct {
	FetchAhead  PagesSettingDto `json:"fetch_ahead" doc:"How many pages forward the reader may fetch beyond the one shown, a page being a screen when scrolling; each user may fetch less"`
	FetchBehind PagesSettingDto `json:"fetch_behind" doc:"How many pages back the reader may fetch beyond the one shown, a page being a screen when scrolling; each user may fetch less"`
}

type RegistrationSettingDto struct {
	Value  auth.Registration `json:"value" enum:"closed,admin_invitations,invitations,open"`
	Locked bool              `json:"locked" doc:"Whether the configuration file or the environment sets this setting, so it cannot be changed through the API"`
}

type UserVisibilitySettingDto struct {
	Value  auth.UserVisibility `json:"value" enum:"public,private,user_choice"`
	Locked bool                `json:"locked" doc:"Whether the configuration file or the environment sets this setting, so it cannot be changed through the API"`
}

type DocumentDownloadSettingDto struct {
	Value  sharing.DownloadPolicy `json:"value" enum:"allowed,forbidden,owner_choice"`
	Locked bool                   `json:"locked" doc:"Whether the configuration file or the environment sets this setting, so it cannot be changed through the API"`
}

type DocumentIdentificationSettingDto struct {
	Value  sharing.IdentificationPolicy `json:"value" enum:"admin,owner,owner_choice,everyone"`
	Locked bool                         `json:"locked" doc:"Whether the configuration file or the environment sets this setting, so it cannot be changed through the API"`
}

type ReadingVisibilitySettingDto struct {
	Value  sharing.ReadingVisibility `json:"value" enum:"user_choice,private"`
	Locked bool                      `json:"locked" doc:"Whether the configuration file or the environment sets this setting, so it cannot be changed through the API"`
}

type AnnotationVisibilitySettingDto struct {
	Value  sharing.AnnotationVisibility `json:"value" enum:"user_choice,private"`
	Locked bool                         `json:"locked" doc:"Whether the configuration file or the environment sets this setting, so it cannot be changed through the API"`
}

type LibraryLayoutSettingDto struct {
	Value  documents.LibraryLayout `json:"value" enum:"organized,fixed,flat"`
	Locked bool                    `json:"locked" doc:"Whether the configuration file or the environment sets this setting, so it cannot be changed through the API"`
}

type TextSettingDto struct {
	Value  string `json:"value"`
	Locked bool   `json:"locked" doc:"Whether the configuration file or the environment sets this setting, so it cannot be changed through the API"`
}

type PagesSettingDto struct {
	Value  int  `json:"value" minimum:"0"`
	Locked bool `json:"locked" doc:"Whether the configuration file or the environment sets this setting, so it cannot be changed through the API"`
}

type MetadataSourcesSettingDto struct {
	Value  []documents.MetadataSourceName `json:"value" enum:"openlibrary"`
	Locked bool                           `json:"locked" doc:"Whether the configuration file or the environment sets this setting, so it cannot be changed through the API"`
}

type AgentSourcesSettingDto struct {
	Value  []catalog.AgentSourceName `json:"value" enum:"openlibrary,wikimedia"`
	Locked bool                      `json:"locked" doc:"Whether the configuration file or the environment sets this setting, so it cannot be changed through the API"`
}

func FromSettings(settings Settings, configured Configured) *SystemSettingsDto {
	locked := configured.Locked
	sources := settings.MetadataSources
	if sources == nil {
		sources = []documents.MetadataSourceName{}
	}
	agentSources := settings.AgentSources
	if agentSources == nil {
		agentSources = []catalog.AgentSourceName{}
	}
	return &SystemSettingsDto{
		Instance: InstanceSettingsDto{
			Name: TextSettingDto{Value: settings.InstanceName, Locked: locked[KeyInstanceName]},
		},
		Auth: AuthSettingsDto{
			Registration:   RegistrationSettingDto{Value: settings.Registration, Locked: locked[KeyRegistration]},
			UserVisibility: UserVisibilitySettingDto{Value: settings.UserVisibility, Locked: locked[KeyUserVisibility]},
		},
		Documents: DocumentsSettingsDto{
			Download:       DocumentDownloadSettingDto{Value: settings.DocumentDownload, Locked: locked[KeyDocumentDownload]},
			Identification: DocumentIdentificationSettingDto{Value: settings.DocumentIdentification, Locked: locked[KeyDocumentIdentification]},
		},
		Reading: ReadingSettingsDto{
			Visibility: ReadingVisibilitySettingDto{Value: settings.ReadingVisibility, Locked: locked[KeyReadingVisibility]},
		},
		Annotations: AnnotationsSettingsDto{
			Visibility: AnnotationVisibilitySettingDto{Value: settings.AnnotationVisibility, Locked: locked[KeyAnnotationVisibility]},
		},
		Library: LibrarySettingsDto{
			Layout:   LibraryLayoutSettingDto{Value: settings.Library.Layout, Locked: locked[KeyLibraryLayout]},
			Template: TextSettingDto{Value: settings.Library.Template.String(), Locked: locked[KeyLibraryTemplate]},
		},
		Metadata: MetadataSettingsDto{
			Sources:      MetadataSourcesSettingDto{Value: sources, Locked: locked[KeyMetadataSources]},
			AgentSources: AgentSourcesSettingDto{Value: agentSources, Locked: locked[KeyAgentSources]},
		},
		Reader: ReaderSettingsDto{
			FetchAhead:  PagesSettingDto{Value: settings.ReaderFetch.Ahead, Locked: locked[KeyReaderFetchAhead]},
			FetchBehind: PagesSettingDto{Value: settings.ReaderFetch.Behind, Locked: locked[KeyReaderFetchBehind]},
		},
	}
}

// PublicSystemSettingsDto holds only the settings in force that every signed-in
// user may see, grouped as in SystemSettingsDto, so a client offers a choice
// only where the instance leaves it to the user.
type PublicSystemSettingsDto struct {
	Auth        PublicAuthSettingsDto        `json:"auth"`
	Documents   PublicDocumentsSettingsDto   `json:"documents"`
	Reading     PublicReadingSettingsDto     `json:"reading"`
	Annotations PublicAnnotationsSettingsDto `json:"annotations"`
	Reader      PublicReaderSettingsDto      `json:"reader"`
}

type PublicAuthSettingsDto struct {
	UserVisibility auth.UserVisibility `json:"user_visibility" enum:"public,private,user_choice" doc:"Whether users see one another's accounts"`
}

type PublicDocumentsSettingsDto struct {
	Download       sharing.DownloadPolicy       `json:"download" enum:"allowed,forbidden,owner_choice" doc:"Whether users who see a Document may download its whole file"`
	Identification sharing.IdentificationPolicy `json:"identification" enum:"admin,owner,owner_choice,everyone" doc:"Who may tell lum which publication a Document is, among the users who see it: the administrator alone (admin), its owner (owner), its owner and whoever they let (owner_choice), or anyone (everyone)"`
}

type PublicReadingSettingsDto struct {
	Visibility sharing.ReadingVisibility `json:"visibility" enum:"user_choice,private" doc:"Whether users may see one another's readings (status, rating and progress) of the documents they see"`
}

type PublicAnnotationsSettingsDto struct {
	Visibility sharing.AnnotationVisibility `json:"visibility" enum:"user_choice,private" doc:"Whether users may see one another's public highlights and notes on the documents they see"`
}

type PublicReaderSettingsDto struct {
	FetchAhead  int `json:"fetch_ahead" minimum:"0" doc:"How many pages forward the reader may fetch beyond the one shown, the most a user may choose"`
	FetchBehind int `json:"fetch_behind" minimum:"0" doc:"How many pages back the reader may fetch beyond the one shown, the most a user may choose"`
}

func PublicFromSettings(settings Settings) *PublicSystemSettingsDto {
	return &PublicSystemSettingsDto{
		Auth:        PublicAuthSettingsDto{UserVisibility: settings.UserVisibility},
		Documents:   PublicDocumentsSettingsDto{Download: settings.DocumentDownload, Identification: settings.DocumentIdentification},
		Reading:     PublicReadingSettingsDto{Visibility: settings.ReadingVisibility},
		Annotations: PublicAnnotationsSettingsDto{Visibility: settings.AnnotationVisibility},
		Reader:      PublicReaderSettingsDto{FetchAhead: settings.ReaderFetch.Ahead, FetchBehind: settings.ReaderFetch.Behind},
	}
}

// SystemSettingsChangesDto is what the administrator sends to change settings,
// grouped as the configuration file does; settings left out stay as they are.
type SystemSettingsChangesDto struct {
	Instance *struct {
		Name *string `json:"name,omitempty" minLength:"1" maxLength:"100" doc:"What clients show for this lum, such as the name of the library that runs it"`
	} `json:"instance,omitempty"`
	Auth *struct {
		Registration   *auth.Registration   `json:"registration,omitempty" enum:"closed,admin_invitations,invitations,open" doc:"Who may create an account once the administrator's exists"`
		UserVisibility *auth.UserVisibility `json:"user_visibility,omitempty" enum:"public,private,user_choice" doc:"Whether users see one another's accounts"`
	} `json:"auth,omitempty"`
	Documents *struct {
		Download       *sharing.DownloadPolicy       `json:"download,omitempty" enum:"allowed,forbidden,owner_choice" doc:"Whether users who see a Document may download its whole file"`
		Identification *sharing.IdentificationPolicy `json:"identification,omitempty" enum:"admin,owner,owner_choice,everyone" doc:"Who may tell lum which publication a Document is, among the users who see it: the administrator alone (admin), its owner (owner), its owner and whoever they let (owner_choice), or anyone (everyone)"`
	} `json:"documents,omitempty"`
	Reading *struct {
		Visibility *sharing.ReadingVisibility `json:"visibility,omitempty" enum:"user_choice,private" doc:"Whether users may see one another's readings (status, rating and progress) of the documents they see"`
	} `json:"reading,omitempty"`
	Annotations *struct {
		Visibility *sharing.AnnotationVisibility `json:"visibility,omitempty" enum:"user_choice,private" doc:"Whether users may see one another's public highlights and notes on the documents they see"`
	} `json:"annotations,omitempty"`
	Library *struct {
		Layout   *documents.LibraryLayout `json:"layout,omitempty" enum:"organized,fixed,flat" doc:"Where stored files go and whether they follow changes to the catalog"`
		Template *string                  `json:"template,omitempty" maxLength:"1000" doc:"Where the layout places a cataloged file, with fields such as {author} and {title}"`
	} `json:"library,omitempty"`
	Metadata *struct {
		Sources      *[]documents.MetadataSourceName `json:"sources,omitempty" enum:"openlibrary" doc:"External catalogs that fill in what a file leaves out, in order of preference; an empty list turns lookups off"`
		AgentSources *[]catalog.AgentSourceName      `json:"agent_sources,omitempty" enum:"openlibrary,wikimedia" doc:"External sources of agents' portraits, biographies and quotes, in order of preference; an empty list turns their lookups off"`
	} `json:"metadata,omitempty"`
	Reader *struct {
		FetchAhead  *int `json:"fetch_ahead,omitempty" minimum:"0" doc:"How many pages forward the reader may fetch beyond the one shown, a page being a screen when scrolling; each user may fetch less"`
		FetchBehind *int `json:"fetch_behind,omitempty" minimum:"0" doc:"How many pages back the reader may fetch beyond the one shown, a page being a screen when scrolling; each user may fetch less"`
	} `json:"reader,omitempty"`
}
