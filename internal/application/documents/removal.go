package documents

import (
	"context"
	"errors"
	"io/fs"

	"charm.land/log/v2"

	"lum/ent"
	"lum/ent/annotation"
	"lum/ent/annotationcollection"
	"lum/ent/document"
	"lum/internal/application/uow"
	documentsdomain "lum/internal/domain/documents"
)

// Remove takes a Document out of the library, with its Readings and its places
// on shelves, and deletes its File when no other Document has it. Annotations,
// and the collections that belong to the Document alone, stay with the users
// who made them, whoever owned the Document. It needs the
// Document's File loaded, and its Manifestation as WithManifestationSummary
// loads it.
func Remove(ctx context.Context, client *ent.Client, storage documentsdomain.StorageService, d *ent.Document) error {
	if err := keepAnnotations(ctx, client, d); err != nil {
		return err
	}
	if err := client.Document.DeleteOne(d).Exec(ctx); err != nil {
		return err
	}
	return deleteUnusedFile(ctx, client, storage, d.Edges.File)
}

func keepAnnotations(ctx context.Context, client *ent.Client, d *ent.Document) error {
	kept, err := hasAnnotationsOrCollections(ctx, client, d)
	if err != nil || !kept {
		return err
	}
	title, authors := namesOf(d)
	removed, err := client.RemovedDocument.Create().
		SetTitle(title).
		SetAuthors(authors).
		SetSha256(d.Edges.File.Sha256).
		Save(ctx)
	if err != nil {
		return err
	}
	err = client.Annotation.Update().
		Where(annotation.DocumentID(d.ID)).
		ClearDocumentID().
		SetRemovedDocumentID(removed.ID).
		Exec(ctx)
	if err != nil {
		return err
	}
	return client.AnnotationCollection.Update().
		Where(annotationcollection.DocumentID(d.ID)).
		ClearDocumentID().
		SetRemovedDocumentID(removed.ID).
		Exec(ctx)
}

func hasAnnotationsOrCollections(ctx context.Context, client *ent.Client, d *ent.Document) (bool, error) {
	annotated, err := client.Annotation.Query().Where(annotation.DocumentID(d.ID)).Exist(ctx)
	if err != nil || annotated {
		return annotated, err
	}
	return client.AnnotationCollection.Query().Where(annotationcollection.DocumentID(d.ID)).Exist(ctx)
}

func namesOf(d *ent.Document) (title string, authors []string) {
	summary := manifestationSummaryOf(d)
	if summary == nil {
		return d.OriginalFilename, nil
	}
	for _, author := range summary.Authors {
		authors = append(authors, author.Name)
	}
	return summary.Title, authors
}

func deleteUnusedFile(ctx context.Context, client *ent.Client, storage documentsdomain.StorageService, f *ent.File) error {
	used, err := client.Document.Query().Where(document.FileID(f.ID)).Exist(ctx)
	if err != nil || used {
		return err
	}
	if err := client.File.DeleteOne(f).Exec(ctx); err != nil {
		return err
	}
	return uow.OnCommit(ctx, func() {
		removeStored(ctx, storage, f.Path)
		removeSmallCovers(ctx, storage, f.Sha256)
	})
}

// removeSmallCovers expects most not to exist, since each is made only once
// someone asks for it.
func removeSmallCovers(ctx context.Context, storage documentsdomain.StorageService, sha256 string) {
	for _, path := range documentsdomain.SmallCoverPaths(sha256) {
		err := storage.Delete(context.WithoutCancel(ctx), path)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			log.Errorf("failed to remove the small cover %q: %v", path, err)
		}
	}
}
