package documents

import (
	"context"
	"fmt"

	"lum/ent"
	"lum/ent/manifestation"
	"lum/ent/manifestationidentifier"
	documentsdomain "lum/internal/domain/documents"
	"lum/internal/domain/identifiers"
)

type MetadataToEntityMapper struct {
	metadataServices []documentsdomain.MetadataService
}

func NewMetadataToEntityMapper() MetadataToEntityMapper {
	return MetadataToEntityMapper{
		metadataServices: []documentsdomain.MetadataService{},
	}
}

func (mem MetadataToEntityMapper) GetManifestationFromMetadata(ctx context.Context, entClient *ent.Client, meta documentsdomain.Metadata) (*ent.Manifestation, error) {
	isbn := meta.GetISBN()
	title := meta.GetTitle()
	if isbn == "" || title == "" {
		return nil, nil
	}

	existing, err := entClient.Manifestation.
		Query().
		Where(manifestation.HasIdentifiersWith(
			manifestationidentifier.SchemeEQ(identifiers.SchemeISBN),
			manifestationidentifier.IdentifierEQ(isbn),
		)).
		Only(ctx)
	if err == nil {
		return existing, nil
	}
	if !ent.IsNotFound(err) {
		return nil, fmt.Errorf("failed to query manifestation by ISBN: %w", err)
	}

	created, err := entClient.Manifestation.Create().
		SetTitle(title).
		SetNillableSubtitle(nonEmpty(meta.Subtitle)).
		SetNillableDescription(nonEmpty(meta.Description)).
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to create manifestation: %w", err)
	}

	if _, err := entClient.ManifestationIdentifier.Create().
		SetManifestation(created).
		SetScheme(identifiers.SchemeISBN).
		SetIdentifier(isbn).
		Save(ctx); err != nil {
		return nil, fmt.Errorf("failed to create manifestation ISBN: %w", err)
	}

	return created, nil
}

// Unknown values stay NULL, never "".
func nonEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
