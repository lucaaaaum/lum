package documents

import (
	"slices"
	"strings"
)

// Accessibility is what a publication says about how it can be read, as
// EPUB Accessibility 1.1 asks a package document to say it: the schema.org
// accessibility properties and the standard it conforms to, with who
// certified that. Values are the vocabularies' own terms, never translated.
type Accessibility struct {
	// AccessModes are the senses the content needs, such as textual or
	// visual (schema:accessMode).
	AccessModes []string `json:"access_modes,omitempty"`
	// AccessModesSufficient are the sets of senses that are each enough to
	// take in the whole content, such as textual alone, or textual and
	// visual together (schema:accessModeSufficient).
	AccessModesSufficient [][]string `json:"access_modes_sufficient,omitempty"`
	// Features help reading, such as alternativeText or tableOfContents
	// (schema:accessibilityFeature).
	Features []string `json:"features,omitempty"`
	// Hazards may harm some readers, such as flashing, or tell there are
	// none (schema:accessibilityHazard).
	Hazards []string `json:"hazards,omitempty"`
	// Summary is the publisher's own account, in the publication's language
	// (schema:accessibilitySummary).
	Summary string `json:"summary,omitempty"`
	// ConformsTo names the standards the publication claims to meet, such as
	// "EPUB Accessibility 1.1 - WCAG 2.2 Level AA" (dcterms:conformsTo).
	ConformsTo []string `json:"conforms_to,omitempty"`
	// CertifiedBy is who checked the claim, with their credential and the
	// address of their report (a11y:certifiedBy, a11y:certifierCredential,
	// a11y:certifierReport).
	CertifiedBy         string `json:"certified_by,omitempty"`
	CertifierCredential string `json:"certifier_credential,omitempty"`
	CertifierReport     string `json:"certifier_report,omitempty"`
}

// The schema.org vocabularies, by their terms in lower case, so a file that
// writes "aria" or "TableOfContents" still matches.
var (
	accessModes = terms(
		"auditory", "chartOnVisual", "chemOnVisual", "colorDependent", "diagramOnVisual",
		"mathOnVisual", "musicOnVisual", "tactile", "textOnVisual", "textual", "visual",
	)
	sufficientModes = terms("auditory", "tactile", "textual", "visual")
	features        = terms(
		"alternativeText", "annotations", "ARIA", "audioDescription", "bookmarks", "braille",
		"captions", "ChemML", "citations", "closedCaptions", "describedMath",
		"displayTransformability", "fullRubyAnnotations", "highContrastAudio",
		"highContrastDisplay", "horizontalWriting", "index", "largePrint", "latex",
		"longDescription", "MathML", "none", "openCaptions", "pageBreakMarkers",
		"pageNavigation", "printPageNumbers", "readingOrder", "rubyAnnotations", "signLanguage",
		"structuralNavigation", "synchronizedAudioText", "tableOfContents", "taggedPDF",
		"tactileGraphic", "tactileObject", "timingControl", "transcript", "ttsMarkup",
		"unlocked", "verticalWriting", "withAdditionalWordSegmentation",
		"withoutAdditionalWordSegmentation",
	)
	hazards = terms(
		"flashing", "motionSimulation", "sound", "noFlashingHazard", "noMotionSimulationHazard",
		"noSoundHazard", "unknownFlashingHazard", "unknownMotionSimulationHazard",
		"unknownSoundHazard", "unknown", "none",
	)
)

func terms(values ...string) map[string]string {
	byKey := make(map[string]string, len(values))
	for _, value := range values {
		byKey[strings.ToLower(value)] = value
	}
	return byKey
}

// Clean keeps only the vocabularies' terms, spelled as they define them,
// each once, and collapses the free text. A file that says
// pageBreakMarkers in its older form, printPageNumbers, says the same.
func (a *Accessibility) Clean() {
	a.AccessModes = known(a.AccessModes, accessModes)
	var sufficient [][]string
	for _, set := range a.AccessModesSufficient {
		set = known(set, sufficientModes)
		slices.Sort(set)
		if len(set) > 0 && !slices.ContainsFunc(sufficient, func(other []string) bool { return slices.Equal(other, set) }) {
			sufficient = append(sufficient, set)
		}
	}
	a.AccessModesSufficient = sufficient
	a.Features = known(a.Features, features)
	a.Hazards = known(a.Hazards, hazards)
	a.Summary = collapseSpaces(a.Summary)
	var conformsTo []string
	for _, claim := range a.ConformsTo {
		if claim = collapseSpaces(claim); claim != "" && !slices.Contains(conformsTo, claim) {
			conformsTo = append(conformsTo, claim)
		}
	}
	a.ConformsTo = conformsTo
	a.CertifiedBy = collapseSpaces(a.CertifiedBy)
	a.CertifierCredential = collapseSpaces(a.CertifierCredential)
	a.CertifierReport = strings.TrimSpace(a.CertifierReport)
}

func known(values []string, vocabulary map[string]string) []string {
	var kept []string
	for _, value := range values {
		term, ok := vocabulary[strings.ToLower(strings.TrimSpace(value))]
		if ok && !slices.Contains(kept, term) {
			kept = append(kept, term)
		}
	}
	return kept
}

// Empty tells that the publication says nothing about its accessibility.
func (a Accessibility) Empty() bool {
	return len(a.AccessModes) == 0 && len(a.AccessModesSufficient) == 0 && len(a.Features) == 0 &&
		len(a.Hazards) == 0 && a.Summary == "" && len(a.ConformsTo) == 0 && a.CertifiedBy == ""
}

// ReadableWithoutSight tells that text alone is enough to take in the whole
// publication, so read aloud or a braille display can read all of it, as the
// W3C's Accessibility Metadata Display Guide reads the metadata.
func (a Accessibility) ReadableWithoutSight() bool {
	return slices.ContainsFunc(a.AccessModesSufficient, func(set []string) bool {
		return slices.Equal(set, []string{"textual"})
	})
}

// PrerecordedAudio tells that the publication can be listened to as a
// recording, alongside its text or alone.
func (a Accessibility) PrerecordedAudio() bool {
	return slices.Contains(a.Features, "synchronizedAudioText") ||
		slices.ContainsFunc(a.AccessModesSufficient, func(set []string) bool {
			return slices.Equal(set, []string{"auditory"})
		})
}

// HazardFree tells that the publication declares none of the hazards
// schema.org names: none at all, or no flashing, motion simulation and
// sound hazard one by one.
func (a Accessibility) HazardFree() bool {
	if slices.Contains(a.Hazards, "none") {
		return true
	}
	return slices.Contains(a.Hazards, "noFlashingHazard") &&
		slices.Contains(a.Hazards, "noMotionSimulationHazard") &&
		slices.Contains(a.Hazards, "noSoundHazard")
}
