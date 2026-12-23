// Vikunja is a to-do list application to facilitate your life.
// Copyright 2018-present Vikunja and contributors. All rights reserved.
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package apiv2

import (
	"context"
	"fmt"
	"net/http"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/models"
	webfiles "code.vikunja.io/api/pkg/web/files"
	"code.vikunja.io/api/pkg/web/handler"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humaecho"
)

// models.TicketAttachment.ReadAll returns []*models.TicketAttachment.
type ticketAttachmentListBody struct {
	Body Paginated[*models.TicketAttachment]
}

type ticketAttachmentUploadInput struct {
	TicketID int64 `path:"ticket" doc:"The id of the ticket to attach the files to."`
	// Accept any upload; the byte-level mime detection happens in files.CreateWithSession,
	// so there is no part content-type allow-list to enforce here (unlike the avatar endpoint).
	RawBody huma.MultipartFormFiles[struct {
		Files []huma.FormFile `form:"files" required:"true" doc:"One or more files to upload as ticket attachments. Send multiple parts under the same \"files\" field to upload several at once."`
	}]
}

type ticketAttachmentUploadBody struct {
	Body *webfiles.AttachmentUploadResult
}

// RegisterTicketAttachmentRoutes wires ticket-attachment list/upload/download/delete onto
// the Huma API. The whole resource is gated by the service.enableticketattachments config
// flag; the check runs here (not at init()) because RegisterAll fires after config loads.
func RegisterTicketAttachmentRoutes(api huma.API) {
	if !config.ServiceEnableTicketAttachments.GetBool() {
		return
	}

	tags := []string{"ticket"}

	Register(api, huma.Operation{
		OperationID: "ticket-attachments-list",
		Summary:     "List a ticket's attachments",
		Description: "Returns the attachment metadata for one ticket, paginated. Requires read access to the ticket. The file bytes are not included; fetch them from the download endpoint.",
		Method:      http.MethodGet,
		Path:        "/tickets/{ticket}/attachments",
		Tags:        tags,
	}, ticketAttachmentsList)

	Register(api, withUploadLimits(huma.Operation{
		OperationID: "ticket-attachments-upload",
		Summary:     "Upload ticket attachments",
		Description: "Uploads one or more files as attachments to a ticket via multipart/form-data under the \"files\" field. Requires write access to the ticket. Each file is processed independently: a file that fails (for example, exceeding the configured size limit) is reported in the errors list while the others still succeed, so the request returns 201 even on a partial upload. The max size per file is the server's configured file size limit.",
		Method:      http.MethodPost,
		Path:        "/tickets/{ticket}/attachments",
		Tags:        tags,
	}), ticketAttachmentsUpload)

	Register(api, huma.Operation{
		OperationID: "ticket-attachments-download",
		Summary:     "Download a ticket attachment",
		Description: "Returns the raw bytes of one attachment. Requires read access to the ticket. For a downscaled image, use the preview endpoint.",
		Method:      http.MethodGet,
		Path:        "/tickets/{ticket}/attachments/{attachment}",
		Tags:        tags,
		// Spell out the binary response; a bare []byte Body would otherwise be
		// modeled as a base64 JSON string instead of binary file data.
		Responses: map[string]*huma.Response{
			"default": defaultErrorResponse(api),
			"200": {
				Description: "The attachment file bytes. The Content-Type header carries the file's mime type.",
				Content: map[string]*huma.MediaType{
					"application/octet-stream": {
						Schema: &huma.Schema{Type: huma.TypeString, Format: "binary"},
					},
				},
			},
		},
	}, ticketAttachmentsDownload)

	Register(api, huma.Operation{
		OperationID: "ticket-attachments-preview",
		Summary:     "Get a preview of a ticket attachment",
		Description: "Returns a downscaled preview of an image attachment, as a JPEG or, when the image has transparency, as a PNG. Requires read access to the ticket. Never returns the original: when no preview can be made of the attachment (not an image, undecodable, or too large) the request fails with 422 and code 4038. Fails with 503 and code 4037 when the server is too busy generating other previews.",
		Method:      http.MethodGet,
		Path:        "/tickets/{ticket}/attachments/{attachment}/preview",
		Tags:        tags,
		Responses: map[string]*huma.Response{
			"default": defaultErrorResponse(api),
			"200": {
				Description: "The preview image bytes.",
				Content: map[string]*huma.MediaType{
					"image/jpeg": {
						Schema: &huma.Schema{Type: huma.TypeString, Format: "binary"},
					},
					"image/png": {
						Schema: &huma.Schema{Type: huma.TypeString, Format: "binary"},
					},
				},
			},
			"422": {
				Description: "The attachment has no preview (code 4038), or size is missing or invalid.",
				Content:     defaultErrorResponse(api).Content,
			},
		},
	}, ticketAttachmentsPreview)

	Register(api, huma.Operation{
		OperationID: "ticket-attachments-delete",
		Summary:     "Delete a ticket attachment",
		Description: "Deletes one attachment and its underlying file. Requires write access to the ticket. The attachment must belong to the ticket in the path.",
		Method:      http.MethodDelete,
		Path:        "/tickets/{ticket}/attachments/{attachment}",
		Tags:        tags,
	}, ticketAttachmentsDelete)
}

func init() { AddRouteRegistrar(RegisterTicketAttachmentRoutes) }

func ticketAttachmentsList(ctx context.Context, in *struct {
	TicketID int64 `path:"ticket" doc:"The id of the ticket whose attachments to list."`
	ListParams
}) (*ticketAttachmentListBody, error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	result, _, total, err := handler.DoReadAll(ctx, &models.TicketAttachment{TicketID: in.TicketID}, a, in.Q, in.Page, in.PerPage)
	if err != nil {
		return nil, translateDomainError(err)
	}
	items, ok := result.([]*models.TicketAttachment)
	if !ok {
		return nil, fmt.Errorf("ticketAttachments.ReadAll returned unexpected type %T (expected []*models.TicketAttachment)", result)
	}
	return &ticketAttachmentListBody{Body: NewPaginated(items, total, in.Page, in.PerPage)}, nil
}

// ticketAttachmentsUpload owns auth, the session and the permission check because
// there is no handler.Do* for multipart uploads (see the api-v2-routes skill's
// "Non-CRUDable / custom routes" section).
func ticketAttachmentsUpload(ctx context.Context, in *ticketAttachmentUploadInput) (*ticketAttachmentUploadBody, error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}

	s := db.NewSession()
	defer s.Close()

	formFiles := in.RawBody.Data().Files
	uploads := make([]*models.AttachmentToUpload, 0, len(formFiles))
	for _, file := range formFiles {
		uploads = append(uploads, &models.AttachmentToUpload{Reader: file, Filename: file.Filename, Size: uint64(file.Size)})
	}

	success, failures, err := models.UploadTicketAttachments(s, a, in.TicketID, uploads)
	if err != nil {
		_ = s.Rollback()
		events.CleanupPending(s)
		return nil, translateDomainError(err)
	}

	if err := s.Commit(); err != nil {
		_ = s.Rollback()
		events.CleanupPending(s)
		return nil, translateDomainError(err)
	}
	events.DispatchPending(ctx, s)

	return &ticketAttachmentUploadBody{Body: webfiles.BuildUploadResult(success, failures)}, nil
}

// ticketAttachmentsDownload exists because no handler.Do* fits a file body; bytes
// stream from the StreamResponse callback without buffering — attachments can be large.
func ticketAttachmentsDownload(ctx context.Context, in *struct {
	TicketID     int64 `path:"ticket" doc:"The id of the ticket the attachment belongs to."`
	AttachmentID int64 `path:"attachment" doc:"The id of the attachment to download."`
}) (*huma.StreamResponse, error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}

	file, err := models.GetTicketAttachmentForDownload(a, in.TicketID, in.AttachmentID)
	if err != nil {
		return nil, translateDomainError(err)
	}

	// Reader is independent of the session; stays valid for the StreamResponse callback.
	return &huma.StreamResponse{Body: func(hctx huma.Context) {
		defer func() { _ = file.File.Close() }()
		c := humaecho.Unwrap(hctx)
		webfiles.WriteFileDownload((*c).Response(), (*c).Request(), file)
	}}, nil
}

func ticketAttachmentsPreview(ctx context.Context, in *struct {
	TicketID     int64  `path:"ticket" doc:"The id of the ticket the attachment belongs to."`
	AttachmentID int64  `path:"attachment" doc:"The id of the attachment to preview."`
	Size         string `query:"size" required:"true" enum:"sm,md,lg,xl" doc:"The width of the preview: sm=100px, md=200px, lg=400px, xl=800px. Smaller images are not upscaled."`
}) (*huma.StreamResponse, error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}

	preview, err := models.GetTicketAttachmentPreview(ctx, a, in.TicketID, in.AttachmentID, models.GetPreviewSizeFromString(in.Size))
	if err != nil {
		return nil, translateDomainError(err)
	}

	return &huma.StreamResponse{Body: func(hctx huma.Context) {
		webfiles.WriteAttachmentPreview((*humaecho.Unwrap(hctx)).Response(), preview)
	}}, nil
}

func ticketAttachmentsDelete(ctx context.Context, in *struct {
	TicketID     int64 `path:"ticket" doc:"The id of the ticket the attachment belongs to."`
	AttachmentID int64 `path:"attachment" doc:"The id of the attachment to delete."`
}) (*emptyBody, error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	if err := handler.DoDelete(ctx, &models.TicketAttachment{ID: in.AttachmentID, TicketID: in.TicketID}, a); err != nil {
		return nil, translateDomainError(err)
	}
	return &emptyBody{}, nil
}
