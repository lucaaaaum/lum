package handlers

import (
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"

	"charm.land/log/v2"
	"github.com/danielgtaylor/huma/v2"

	"lum/internal/domain/documents"
)

type GetCoverRequest struct {
	DocumentPath
	Width int `query:"width" enum:"320,640" doc:"Answers a copy of the cover this many pixels wide, as a JPEG, for screens that show many. An image already that narrow, or that lum cannot draw, comes as it is, as it does without a width"`
}

func (h *DocumentsHandler) mapCoverEndpoint(read router) {
	get(read, "/{document_id}/cover", h.GetCover, contentResponses(
		"The image on the cover of the document, as its file declares it, or a smaller copy of it. Every user who sees the document may get it, whatever the download policy. Answers 404 when the file has no cover or lum cannot read its format yet.",
		"image/*",
	))
}

// GetCover makes a small cover the first time someone asks for it, once the
// unit of work ends, since drawing takes far longer than reading.
func (h *DocumentsHandler) GetCover(ctx context.Context, request *GetCoverRequest) (*ContentResponse, error) {
	format, file, err := h.readableFile(ctx, request.DocumentId)
	if err != nil {
		return nil, err
	}
	var path string
	if request.Width > 0 {
		path = documents.SmallCoverPath(file.Sha256, request.Width)
		if small := h.storedCover(ctx, path); small != nil {
			return &ContentResponse{Body: func(ctx huma.Context) { sendContent(ctx, small) }}, nil
		}
	}
	var cover *documents.Content
	err = h.readFile(ctx, file, func(stored documents.StoredFile) error {
		var err error
		cover, err = format.Cover(ctx, stored, file.Size)
		return err
	})
	if errors.Is(err, documents.ErrNotInPublication) {
		return nil, huma.Error404NotFound("The document has no cover")
	}
	if err != nil {
		return nil, err
	}
	return &ContentResponse{Body: func(ctx huma.Context) {
		if path != "" {
			if small := h.makeSmallCover(ctx.Context(), cover, path, request.Width); small != nil {
				cover = small
			}
		}
		sendContent(ctx, cover)
	}}, nil
}

// storedCover ignores an empty file, which another request is still writing.
func (h *DocumentsHandler) storedCover(ctx context.Context, path string) *documents.Content {
	stored, err := h.storageService.Open(ctx, path)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			log.Errorf("failed to open the small cover %q: %v", path, err)
		}
		return nil
	}
	defer stored.Close()
	body, err := io.ReadAll(stored)
	if err != nil || len(body) == 0 {
		return nil
	}
	return &documents.Content{MediaType: documents.SmallCoverMediaType, Body: body}
}

// makeSmallCover answers nothing when the original must go instead. A copy
// that cannot be kept is still sent, and made again the next time.
func (h *DocumentsHandler) makeSmallCover(ctx context.Context, cover *documents.Content, path string, width int) *documents.Content {
	small, err := h.scaler.Scale(cover.Body, width)
	if err != nil {
		if !errors.Is(err, documents.ErrNotScalable) {
			log.Errorf("failed to draw the small cover %q: %v", path, err)
		}
		return nil
	}
	err = h.storageService.Store(context.WithoutCancel(ctx), path, bytes.NewReader(small.Body))
	if err != nil && !errors.Is(err, fs.ErrExist) {
		log.Errorf("failed to store the small cover %q: %v", path, err)
	}
	return small
}
