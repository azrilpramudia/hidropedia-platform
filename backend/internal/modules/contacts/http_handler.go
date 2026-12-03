package contacts

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/azrilpramudia/hidropedia-platform/pkg/response"
	"github.com/gin-gonic/gin"
)

const maxContactBodyBytes = 32 * 1024

type HTTPHandler struct {
	service *Service
	logger  *slog.Logger
}

func NewHTTPHandler(service *Service, logger *slog.Logger) *HTTPHandler {
	return &HTTPHandler{service: service, logger: logger}
}

func (h *HTTPHandler) Submit(c *gin.Context) {
	var request struct {
		Input
		Website string `json:"website"`
	}
	if decode(c, &request) != nil {
		invalid(c, "body")
		return
	}
	if strings.TrimSpace(request.Website) != "" {
		response.WriteSuccess(c, http.StatusAccepted, gin.H{"accepted": true})
		return
	}
	if _, err := h.service.Submit(c.Request.Context(), request.Input); err != nil {
		h.fail(c, err)
		return
	}
	response.WriteSuccess(c, http.StatusCreated, gin.H{"accepted": true})
}

func (h *HTTPHandler) List(c *gin.Context) {
	filters := Filters{Page: queryInt(c, "page", 1), PageSize: queryInt(c, "page_size", 20), Status: c.Query("status")}
	if filters.Status != "" && filters.Status != "new" && filters.Status != "read" && filters.Status != "archived" {
		invalid(c, "status")
		return
	}
	items, page, err := h.service.List(c.Request.Context(), filters)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items, "meta": gin.H{"page": page.Number, "page_size": page.Size, "total_items": page.Total, "total_pages": page.Pages}})
}

func (h *HTTPHandler) Get(c *gin.Context) {
	if !validID(c.Param("id")) {
		notFound(c)
		return
	}
	item, err := h.service.Get(c.Request.Context(), c.Param("id"))
	if err != nil {
		h.fail(c, err)
		return
	}
	response.WriteSuccess(c, http.StatusOK, item)
}

func (h *HTTPHandler) UpdateStatus(c *gin.Context) {
	if !validID(c.Param("id")) {
		notFound(c)
		return
	}
	var request struct {
		Status string `json:"status"`
	}
	if decode(c, &request) != nil {
		invalid(c, "body")
		return
	}
	if err := h.service.UpdateStatus(c.Request.Context(), c.Param("id"), request.Status); err != nil {
		h.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *HTTPHandler) Delete(c *gin.Context) {
	if !validID(c.Param("id")) {
		notFound(c)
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
	case errors.Is(err, ErrValidation):
		response.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "The request is invalid.", nil)
	case errors.Is(err, ErrNotFound):
		notFound(c)
	default:
		h.logger.ErrorContext(c.Request.Context(), "contact operation failed", "request_id", c.GetString("request_id"), "error", err)
		response.WriteInternalError(c)
	}
}

func decode(c *gin.Context, target any) error {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxContactBodyBytes)
	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return errors.New("request must contain one JSON object")
	}
	return nil
}
func invalid(c *gin.Context, field string) {
	response.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "The request is invalid.", []response.FieldError{{Field: field, Message: "Provide a valid contact request."}})
}
func notFound(c *gin.Context) {
	response.WriteError(c, http.StatusNotFound, "NOT_FOUND", "The contact message was not found.", nil)
}
func queryInt(c *gin.Context, key string, fallback int) int {
	n, err := strconv.Atoi(c.Query(key))
	if err != nil {
		return fallback
	}
	return n
}
func validID(value string) bool {
	if len(value) != 36 || value[8] != '-' || value[13] != '-' || value[18] != '-' || value[23] != '-' {
		return false
	}
	_, err := hex.DecodeString(strings.ReplaceAll(value, "-", ""))
	return err == nil
}
