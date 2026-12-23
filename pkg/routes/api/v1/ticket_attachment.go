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

package v1

import (
	"errors"
	"net/http"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/models"
	auth2 "code.vikunja.io/api/pkg/modules/auth"
	webfiles "code.vikunja.io/api/pkg/web/files"

	"github.com/labstack/echo/v5"
)

// UploadTicketAttachment handles everything needed for the upload of a ticket attachment
// @Summary Upload a ticket attachment
// @Description Upload a ticket attachment. You can pass multiple files with the files form param.
// @tags ticket
// @Accept mpfd
// @Produce json
// @Param id path int true "Ticket ID"
// @Param files formData string true "The file, as multipart form file. You can pass multiple."
// @Security JWTKeyAuth
// @Success 200 {object} models.Message "Attachments were uploaded successfully."
// @Failure 403 {object} models.Message "No access to the ticket."
// @Failure 404 {object} models.Message "The ticket does not exist."
// @Failure 500 {object} models.Message "Internal error"
// @Router /tickets/{id}/attachments [put]
func UploadTicketAttachment(c *echo.Context) error {

	var ticketAttachment models.TicketAttachment
	if err := c.Bind(&ticketAttachment); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "No ticket ID provided").Wrap(err)
	}

	auth, err := auth2.GetAuthFromClaims(c)
	if err != nil {
		return err
	}

	s := db.NewSession()
	defer s.Close()

	// Multipart form
	form, err := c.MultipartForm()
	if err != nil {
		_ = s.Rollback()
		events.CleanupPending(s)
		if errors.Is(err, http.ErrNotMultipart) {
			return echo.NewHTTPError(http.StatusBadRequest, "No multipart form provided").Wrap(err)
		}
		return err
	}

	fileHeaders := form.File["files"]
	uploads := make([]*models.AttachmentToUpload, 0, len(fileHeaders))
	var openErrors []error
	for _, file := range fileHeaders {
		f, err := file.Open()
		if err != nil {
			openErrors = append(openErrors, err)
			continue
		}
		defer f.Close()
		uploads = append(uploads, &models.AttachmentToUpload{Reader: f, Filename: file.Filename, Size: uint64(file.Size)})
	}

	success, failures, err := models.UploadTicketAttachments(s, auth, ticketAttachment.TicketID, uploads)
	if err != nil {
		_ = s.Rollback()
		events.CleanupPending(s)
		return err
	}

	if err := s.Commit(); err != nil {
		_ = s.Rollback()
		events.CleanupPending(s)
		return err
	}
	events.DispatchPending(c.Request().Context(), s)

	return c.JSON(http.StatusOK, webfiles.BuildUploadResult(success, append(openErrors, failures...)))
}

// GetTicketAttachment returns a ticket attachment to download for the user
// @Summary Get one attachment.
// @Description Get one attachment for download. **Returns json on error.**
// @tags ticket
// @Produce octet-stream
// @Param id path int true "Ticket ID"
// @Param attachmentID path int true "Attachment ID"
// @Param preview_size query string false "The size of the preview image. Can be sm = 100px, md = 200px, lg = 400px or xl = 800px. If provided, a preview image is returned instead of the attachment: a JPEG, or a PNG when the image has transparency."
// @Security JWTKeyAuth
// @Success 200 {file} blob "The attachment file, or its preview when preview_size is provided."
// @Failure 403 {object} models.Message "No access to this ticket."
// @Failure 404 {object} models.Message "The ticket does not exist."
// @Failure 422 {object} models.Message "preview_size is invalid (code 4039), or the attachment has no preview (code 4038)."
// @Failure 500 {object} models.Message "Internal error"
// @Failure 503 {object} models.Message "Too many previews are being generated, try again later."
// @Router /tickets/{id}/attachments/{attachmentID} [get]
func GetTicketAttachment(c *echo.Context) error {

	var ticketAttachment models.TicketAttachment
	if err := c.Bind(&ticketAttachment); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "No ticket ID provided").Wrap(err)
	}

	auth, err := auth2.GetAuthFromClaims(c)
	if err != nil {
		return err
	}

	if c.QueryParams().Has("preview_size") {
		previewSize := models.GetPreviewSizeFromString(c.QueryParam("preview_size"))
		preview, err := models.GetTicketAttachmentPreview(c.Request().Context(), auth, ticketAttachment.TicketID, ticketAttachment.ID, previewSize)
		if err != nil {
			return err
		}
		webfiles.WriteAttachmentPreview(c.Response(), preview)
		return nil
	}

	file, err := models.GetTicketAttachmentForDownload(auth, ticketAttachment.TicketID, ticketAttachment.ID)
	if err != nil {
		return err
	}
	defer func() { _ = file.File.Close() }()

	webfiles.WriteFileDownload(c.Response(), c.Request(), file)
	return nil
}
