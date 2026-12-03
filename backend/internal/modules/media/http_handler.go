package media

import (
	"encoding/hex"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/azrilpramudia/hidropedia-platform/internal/modules/auth"
	"github.com/azrilpramudia/hidropedia-platform/pkg/response"
	"github.com/gin-gonic/gin"
)

type HTTPHandler struct {
	service       *Service
	logger        *slog.Logger
	maxUploadSize int64
}

func NewHTTPHandler(service *Service, logger *slog.Logger, maxUploadSize int64) *HTTPHandler {
	return &HTTPHandler{service: service, logger: logger, maxUploadSize: maxUploadSize}
}

func (h *HTTPHandler) Upload(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, h.maxUploadSize+256*1024)
	if err := c.Request.ParseMultipartForm(1 * 1024 * 1024); err != nil {
		h.multipartError(c, err)
		return
	}
	if c.Request.MultipartForm != nil {
		defer c.Request.MultipartForm.RemoveAll()
		for field, files := range c.Request.MultipartForm.File {
			if field != "file" || len(files) != 1 {
				mediaInvalid(c, "file")
				return
			}
		}
		for field, values := range c.Request.MultipartForm.Value {
			if field != "alt_text" || len(values) != 1 {
				mediaInvalid(c, field)
				return
			}
		}
	}
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		mediaInvalid(c, "file")
		return
	}
	defer file.Close()
	if header.Size > h.maxUploadSize {
		h.fail(c, ErrTooLarge)
		return
	}
	data, err := io.ReadAll(io.LimitReader(file, h.maxUploadSize+1))
	if err != nil {
		h.fail(c, err)
		return
	}
	if int64(len(data)) > h.maxUploadSize {
		h.fail(c, ErrTooLarge)
		return
	}
	if len(c.PostForm("alt_text")) > 1200 {
		mediaInvalid(c, "alt_text")
		return
	}
	principal, ok := auth.PrincipalFromContext(c)
	if !ok {
		response.WriteError(c, http.StatusUnauthorized, "UNAUTHENTICATED", "Authentication is required.", nil)
		return
	}
	item, err := h.service.Upload(c.Request.Context(), principal.ID, header.Filename, header.Header.Get("Content-Type"), c.PostForm("alt_text"), data)
	if err != nil {
		h.fail(c, err)
		return
	}
	response.WriteSuccess(c, http.StatusCreated, item)
}

func (h *HTTPHandler) GetContent(c *gin.Context) {
	if !validMediaID(c.Param("id")) {
		mediaNotFound(c)
		return
	}
	item, reader, err := h.service.Open(c.Request.Context(), c.Param("id"))
	if err != nil {
		h.fail(c, err)
		return
	}
	defer reader.Close()
	c.Header("Content-Type", item.MIMEType)
	c.Header("Content-Length", strconv.FormatInt(item.SizeBytes, 10))
	c.Header("Cache-Control", "public, max-age=31536000, immutable")
	c.Header("X-Content-Type-Options", "nosniff")
	if _, err := io.Copy(c.Writer, reader); err != nil {
		h.logger.ErrorContext(c.Request.Context(), "stream media response failed", "request_id", c.GetString("request_id"), "media_id", item.ID, "error", err)
	}
}

func (h *HTTPHandler) List(c *gin.Context) {
	items, page, err := h.service.List(c.Request.Context(), Filters{Page: queryInt(c, "page", 1), PageSize: queryInt(c, "page_size", 20), Query: c.Query("q")})
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items, "meta": gin.H{"page": page.Number, "page_size": page.Size, "total_items": page.Total, "total_pages": page.Pages}})
}

func (h *HTTPHandler) Get(c *gin.Context) {
	if !validMediaID(c.Param("id")) {
		mediaNotFound(c)
		return
	}
	item, err := h.service.Get(c.Request.Context(), c.Param("id"))
	if err != nil {
		h.fail(c, err)
		return
	}
	response.WriteSuccess(c, http.StatusOK, item)
}

func (h *HTTPHandler) Delete(c *gin.Context) {
	if !validMediaID(c.Param("id")) {
		mediaNotFound(c)
		return
	}
	if err := h.service.Delete(c.Request.Context(), c.Param("id")); err != nil {
		h.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *HTTPHandler) fail(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrTooLarge):
		response.WriteError(c, http.StatusRequestEntityTooLarge, "FILE_TOO_LARGE", "The image exceeds the upload size limit.", nil)
	case errors.Is(err, ErrUnsupportedType):
		response.WriteError(c, http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE", "Only valid JPEG, PNG, and WebP images are supported.", nil)
	case errors.Is(err, ErrInvalidDimensions):
		response.WriteError(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "The image dimensions exceed the permitted limits.", nil)
	case errors.Is(err, ErrValidation):
		response.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "The request is invalid.", nil)
	case errors.Is(err, ErrNotFound):
		mediaNotFound(c)
	case errors.Is(err, ErrInUse):
		response.WriteError(c, http.StatusConflict, "MEDIA_IN_USE", "The media is referenced by an article.", nil)
	default:
		h.logger.ErrorContext(c.Request.Context(), "media operation failed", "request_id", c.GetString("request_id"), "error", err)
		response.WriteInternalError(c)
	}
}

func (h *HTTPHandler) multipartError(c *gin.Context, err error) {
	var maxBytes *http.MaxBytesError
	if errors.As(err, &maxBytes) {
		h.fail(c, ErrTooLarge)
		return
	}
	mediaInvalid(c, "file")
}
func mediaInvalid(c *gin.Context, field string) {
	response.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "The request is invalid.", []response.FieldError{{Field: field, Message: "Provide valid media upload data."}})
}
func mediaNotFound(c *gin.Context) {
	response.WriteError(c, http.StatusNotFound, "NOT_FOUND", "The requested media was not found.", nil)
}
func queryInt(c *gin.Context, key string, fallback int) int {
	value, err := strconv.Atoi(c.Query(key))
	if err != nil {
		return fallback
	}
	return value
}

func validMediaID(value string) bool {
	if len(value) != 36 || value[8] != '-' || value[13] != '-' || value[18] != '-' || value[23] != '-' {
		return false
	}
	_, err := hex.DecodeString(strings.ReplaceAll(value, "-", ""))
	return err == nil
}
