package system

import (
	"reflect"
	"strings"
	"testing"

	"lum/internal/domain/auth"
	"lum/internal/domain/catalog"
	"lum/internal/domain/documents"
	"lum/internal/domain/sharing"
)

func TestEnumTagsMatchTheDomain(t *testing.T) {
	changes := reflect.TypeOf(SystemSettingsChangesDto{})
	nested := func(group, field string) reflect.StructField {
		g, _ := changes.FieldByName(group)
		f, _ := g.Type.Elem().FieldByName(field)
		return f
	}
	public := func(group, field string) reflect.StructField {
		g, _ := reflect.TypeOf(PublicSystemSettingsDto{}).FieldByName(group)
		f, _ := g.Type.FieldByName(field)
		return f
	}
	valueOf := func(dto any) reflect.StructField {
		f, _ := reflect.TypeOf(dto).FieldByName("Value")
		return f
	}
	tests := []struct {
		name   string
		field  reflect.StructField
		values []string
	}{
		{"registration", valueOf(RegistrationSettingDto{}), auth.Registration("").Values()},
		{"user visibility", valueOf(UserVisibilitySettingDto{}), auth.UserVisibility("").Values()},
		{"document download", valueOf(DocumentDownloadSettingDto{}), sharing.DownloadPolicy("").Values()},
		{"document identification", valueOf(DocumentIdentificationSettingDto{}), sharing.IdentificationPolicy("").Values()},
		{"reading visibility", valueOf(ReadingVisibilitySettingDto{}), sharing.ReadingVisibility("").Values()},
		{"annotation visibility", valueOf(AnnotationVisibilitySettingDto{}), sharing.AnnotationVisibility("").Values()},
		{"library layout", valueOf(LibraryLayoutSettingDto{}), documents.LibraryLayout("").Values()},
		{"metadata sources", valueOf(MetadataSourcesSettingDto{}), documents.MetadataSourceName("").Values()},
		{"agent sources", valueOf(AgentSourcesSettingDto{}), catalog.AgentSourceName("").Values()},
		{"registration change", nested("Auth", "Registration"), auth.Registration("").Values()},
		{"user visibility change", nested("Auth", "UserVisibility"), auth.UserVisibility("").Values()},
		{"document download change", nested("Documents", "Download"), sharing.DownloadPolicy("").Values()},
		{"document identification change", nested("Documents", "Identification"), sharing.IdentificationPolicy("").Values()},
		{"reading visibility change", nested("Reading", "Visibility"), sharing.ReadingVisibility("").Values()},
		{"annotation visibility change", nested("Annotations", "Visibility"), sharing.AnnotationVisibility("").Values()},
		{"library layout change", nested("Library", "Layout"), documents.LibraryLayout("").Values()},
		{"metadata sources change", nested("Metadata", "Sources"), documents.MetadataSourceName("").Values()},
		{"agent sources change", nested("Metadata", "AgentSources"), catalog.AgentSourceName("").Values()},
		{"public user visibility", public("Auth", "UserVisibility"), auth.UserVisibility("").Values()},
		{"public document download", public("Documents", "Download"), sharing.DownloadPolicy("").Values()},
		{"public document identification", public("Documents", "Identification"), sharing.IdentificationPolicy("").Values()},
		{"public reading visibility", public("Reading", "Visibility"), sharing.ReadingVisibility("").Values()},
		{"public annotation visibility", public("Annotations", "Visibility"), sharing.AnnotationVisibility("").Values()},
	}
	for _, tt := range tests {
		if got, want := tt.field.Tag.Get("enum"), strings.Join(tt.values, ","); got != want {
			t.Errorf("%s enum = %q, want %q", tt.name, got, want)
		}
	}
}

func TestNoMetadataSourceIsAnEmptyList(t *testing.T) {
	settings := configured(KeyLibraryTemplate).Settings
	settings.MetadataSources = nil
	settings.AgentSources = nil
	dto := FromSettings(settings, configured(KeyLibraryTemplate))
	if dto.Metadata.Sources.Value == nil || len(dto.Metadata.Sources.Value) != 0 {
		t.Errorf("sources = %#v, want an empty list, never null", dto.Metadata.Sources.Value)
	}
	if dto.Metadata.AgentSources.Value == nil || len(dto.Metadata.AgentSources.Value) != 0 {
		t.Errorf("agent sources = %#v, want an empty list, never null", dto.Metadata.AgentSources.Value)
	}
	if !dto.Library.Template.Locked || dto.Library.Layout.Locked {
		t.Errorf("template locked = %v, layout locked = %v; want only the template locked", dto.Library.Template.Locked, dto.Library.Layout.Locked)
	}
}

func TestPageCountsHaveNoUpperBound(t *testing.T) {
	changes, _ := reflect.TypeOf(SystemSettingsChangesDto{}).FieldByName("Reader")
	value, _ := reflect.TypeOf(PagesSettingDto{}).FieldByName("Value")
	publicReader, _ := reflect.TypeOf(PublicSystemSettingsDto{}).FieldByName("Reader")
	fields := []reflect.StructField{value}
	for _, name := range []string{"FetchAhead", "FetchBehind"} {
		changed, _ := changes.Type.Elem().FieldByName(name)
		public, _ := publicReader.Type.FieldByName(name)
		fields = append(fields, changed, public)
	}
	for _, field := range fields {
		if _, bounded := field.Tag.Lookup("maximum"); bounded || field.Tag.Get("minimum") != "0" {
			t.Errorf("%s tag = %q, want a minimum of 0 and no maximum", field.Name, field.Tag)
		}
	}
}
