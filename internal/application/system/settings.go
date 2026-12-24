package system

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/google/uuid"

	"lum/ent"
	"lum/internal/domain/auth"
	"lum/internal/domain/catalog"
	"lum/internal/domain/documents"
	"lum/internal/domain/sharing"
)

// Key names a setting the administrator may change while lum runs, as the
// configuration file spells it.
type Key string

const (
	KeyInstanceName           Key = "instance.name"
	KeyRegistration           Key = "auth.registration"
	KeyUserVisibility         Key = "auth.user_visibility"
	KeyDocumentDownload       Key = "documents.download"
	KeyDocumentIdentification Key = "documents.identification"
	KeyReadingVisibility      Key = "reading.visibility"
	KeyAnnotationVisibility   Key = "annotations.visibility"
	KeyLibraryLayout          Key = "library.layout"
	KeyLibraryTemplate        Key = "library.template"
	KeyMetadataSources        Key = "metadata.sources"
	KeyAgentSources           Key = "metadata.agent_sources"
	KeyReaderFetchAhead       Key = "reader.fetch_ahead"
	KeyReaderFetchBehind      Key = "reader.fetch_behind"
)

// Keys lists every setting the administrator may change while lum runs.
var Keys = []Key{
	KeyInstanceName,
	KeyRegistration,
	KeyUserVisibility,
	KeyDocumentDownload,
	KeyDocumentIdentification,
	KeyReadingVisibility,
	KeyAnnotationVisibility,
	KeyLibraryLayout,
	KeyLibraryTemplate,
	KeyMetadataSources,
	KeyAgentSources,
	KeyReaderFetchAhead,
	KeyReaderFetchBehind,
}

// Settings are the instance settings in force.
type Settings struct {
	// InstanceName is what clients show for this lum, such as the name of
	// the library that runs it.
	InstanceName     string
	Registration     auth.Registration
	UserVisibility   auth.UserVisibility
	DocumentDownload sharing.DownloadPolicy
	// DocumentIdentification says who may tell lum which publication a
	// Document is.
	DocumentIdentification sharing.IdentificationPolicy
	// ReadingVisibility says whether users may see one another's readings.
	// AnnotationVisibility says whether users may see one another's highlights and notes.
	ReadingVisibility    sharing.ReadingVisibility
	AnnotationVisibility sharing.AnnotationVisibility
	Library              documents.LibrarySettings
	// MetadataSources are the external catalogs cataloging asks, in order of
	// preference; none turns lookups off.
	MetadataSources []documents.MetadataSourceName
	// AgentSources are the external sources of agents' portraits,
	// biographies and quotes, in order of preference; none turns them off.
	AgentSources []catalog.AgentSourceName
	// ReaderFetch is how many pages the reader may fetch beyond the one
	// shown; each user may fetch less.
	ReaderFetch documents.ReaderFetch
}

// Configured is what the defaults, the configuration file and the environment
// give, with the keys the file or the environment set: those win over what
// the administrator saves, so declarative deployments stay the source of
// truth.
type Configured struct {
	Settings Settings
	Locked   map[Key]bool
}

// rowId is the primary key of the one SystemSettings row, so a second row
// cannot exist.
var rowId = uuid.Nil

// Current returns the settings in force: what the administrator saved, for
// the keys the configuration leaves open, and the configured value for the
// rest.
func Current(ctx context.Context, client *ent.Client, configured Configured) (Settings, error) {
	saved, err := client.SystemSettings.Get(ctx, rowId)
	if ent.IsNotFound(err) {
		return configured.Settings, nil
	}
	if err != nil {
		return Settings{}, err
	}
	return withSaved(configured, saved), nil
}

func withSaved(configured Configured, saved *ent.SystemSettings) Settings {
	settings := configured.Settings
	locked := configured.Locked
	override(&settings.InstanceName, saved.InstanceName, locked[KeyInstanceName])
	override(&settings.Registration, saved.Registration, locked[KeyRegistration])
	override(&settings.UserVisibility, saved.UserVisibility, locked[KeyUserVisibility])
	override(&settings.DocumentDownload, saved.DocumentDownload, locked[KeyDocumentDownload])
	override(&settings.DocumentIdentification, saved.DocumentIdentification, locked[KeyDocumentIdentification])
	override(&settings.ReadingVisibility, saved.ReadingVisibility, locked[KeyReadingVisibility])
	override(&settings.AnnotationVisibility, saved.AnnotationVisibility, locked[KeyAnnotationVisibility])
	override(&settings.Library.Layout, saved.LibraryLayout, locked[KeyLibraryLayout])
	override(&settings.ReaderFetch.Ahead, saved.ReaderFetchAhead, locked[KeyReaderFetchAhead])
	override(&settings.ReaderFetch.Behind, saved.ReaderFetchBehind, locked[KeyReaderFetchBehind])
	if saved.LibraryTemplate != nil && !locked[KeyLibraryTemplate] {
		if template, err := documents.ParsePathTemplate(*saved.LibraryTemplate); err == nil {
			settings.Library.Template = template
		}
	}
	if saved.MetadataSources != nil && !locked[KeyMetadataSources] {
		settings.MetadataSources = saved.MetadataSources
	}
	if saved.AgentSources != nil && !locked[KeyAgentSources] {
		settings.AgentSources = saved.AgentSources
	}
	return settings
}

func override[T any](setting *T, saved *T, locked bool) {
	if saved != nil && !locked {
		*setting = *saved
	}
}

// Changes holds the settings the administrator changes; nil fields stay as
// they are.
type Changes struct {
	InstanceName           *string
	Registration           *auth.Registration
	UserVisibility         *auth.UserVisibility
	DocumentDownload       *sharing.DownloadPolicy
	DocumentIdentification *sharing.IdentificationPolicy
	ReadingVisibility      *sharing.ReadingVisibility
	AnnotationVisibility   *sharing.AnnotationVisibility
	LibraryLayout          *documents.LibraryLayout
	LibraryTemplate        *documents.PathTemplate
	MetadataSources        *[]documents.MetadataSourceName
	AgentSources           *[]catalog.AgentSourceName
	ReaderFetchAhead       *int
	ReaderFetchBehind      *int
}

// LockedError reports changes to settings the configuration file or the
// environment set, which the administrator cannot override.
type LockedError struct {
	Keys []Key
}

func (e *LockedError) Error() string {
	keys := make([]string, len(e.Keys))
	for i, key := range e.Keys {
		keys[i] = string(key)
	}
	return "set by the configuration file or the environment: " + strings.Join(keys, ", ")
}

// ErrUnknownMetadataSource is returned for a metadata source lum does not
// know.
var ErrUnknownMetadataSource = errors.New("unknown metadata source")

// Update saves changes to the settings and returns the settings in force
// afterwards. It refuses, as a whole, changes that touch a locked setting.
func Update(ctx context.Context, client *ent.Client, configured Configured, changes Changes) (Settings, error) {
	if locked := lockedBy(configured, changes); len(locked) > 0 {
		return Settings{}, &LockedError{Keys: locked}
	}
	var sources []documents.MetadataSourceName
	if changes.MetadataSources != nil {
		var err error
		if sources, err = distinctSources(*changes.MetadataSources); err != nil {
			return Settings{}, err
		}
	}
	var agentSources []catalog.AgentSourceName
	if changes.AgentSources != nil {
		var err error
		if agentSources, err = distinctSources(*changes.AgentSources); err != nil {
			return Settings{}, err
		}
	}
	var template *string
	if changes.LibraryTemplate != nil {
		source := changes.LibraryTemplate.String()
		template = &source
	}

	exists, err := client.SystemSettings.Query().Exist(ctx)
	if err != nil {
		return Settings{}, err
	}
	if exists {
		update := client.SystemSettings.UpdateOneID(rowId).
			SetNillableInstanceName(changes.InstanceName).
			SetNillableRegistration(changes.Registration).
			SetNillableUserVisibility(changes.UserVisibility).
			SetNillableDocumentDownload(changes.DocumentDownload).
			SetNillableDocumentIdentification(changes.DocumentIdentification).
			SetNillableReadingVisibility(changes.ReadingVisibility).
			SetNillableAnnotationVisibility(changes.AnnotationVisibility).
			SetNillableLibraryLayout(changes.LibraryLayout).
			SetNillableLibraryTemplate(template).
			SetNillableReaderFetchAhead(changes.ReaderFetchAhead).
			SetNillableReaderFetchBehind(changes.ReaderFetchBehind)
		if sources != nil {
			update.SetMetadataSources(sources)
		}
		if agentSources != nil {
			update.SetAgentSources(agentSources)
		}
		err = update.Exec(ctx)
	} else {
		create := client.SystemSettings.Create().
			SetID(rowId).
			SetNillableInstanceName(changes.InstanceName).
			SetNillableRegistration(changes.Registration).
			SetNillableUserVisibility(changes.UserVisibility).
			SetNillableDocumentDownload(changes.DocumentDownload).
			SetNillableDocumentIdentification(changes.DocumentIdentification).
			SetNillableReadingVisibility(changes.ReadingVisibility).
			SetNillableAnnotationVisibility(changes.AnnotationVisibility).
			SetNillableLibraryLayout(changes.LibraryLayout).
			SetNillableLibraryTemplate(template).
			SetNillableReaderFetchAhead(changes.ReaderFetchAhead).
			SetNillableReaderFetchBehind(changes.ReaderFetchBehind)
		if sources != nil {
			create.SetMetadataSources(sources)
		}
		if agentSources != nil {
			create.SetAgentSources(agentSources)
		}
		err = create.Exec(ctx)
	}
	if err != nil {
		return Settings{}, err
	}
	return Current(ctx, client, configured)
}

func lockedBy(configured Configured, changes Changes) []Key {
	changed := map[Key]bool{
		KeyInstanceName:           changes.InstanceName != nil,
		KeyRegistration:           changes.Registration != nil,
		KeyUserVisibility:         changes.UserVisibility != nil,
		KeyDocumentDownload:       changes.DocumentDownload != nil,
		KeyDocumentIdentification: changes.DocumentIdentification != nil,
		KeyReadingVisibility:      changes.ReadingVisibility != nil,
		KeyAnnotationVisibility:   changes.AnnotationVisibility != nil,
		KeyLibraryLayout:          changes.LibraryLayout != nil,
		KeyLibraryTemplate:        changes.LibraryTemplate != nil,
		KeyMetadataSources:        changes.MetadataSources != nil,
		KeyAgentSources:           changes.AgentSources != nil,
		KeyReaderFetchAhead:       changes.ReaderFetchAhead != nil,
		KeyReaderFetchBehind:      changes.ReaderFetchBehind != nil,
	}
	var locked []Key
	for _, key := range Keys {
		if changed[key] && configured.Locked[key] {
			locked = append(locked, key)
		}
	}
	return locked
}

// distinctSources keeps the first mention of each source, in order, and
// returns an empty, not nil, list when there is none, since an empty list
// turns lookups off while nil would leave them to the configuration.
func distinctSources[Name interface {
	~string
	Values() []string
}](names []Name) ([]Name, error) {
	sources := []Name{}
	for _, name := range names {
		if !slices.Contains(name.Values(), string(name)) {
			return nil, fmt.Errorf("%w: %q", ErrUnknownMetadataSource, name)
		}
		if !slices.Contains(sources, name) {
			sources = append(sources, name)
		}
	}
	return sources, nil
}
