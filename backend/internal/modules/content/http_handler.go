package content

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/azrilpramudia/hidropedia-platform/internal/modules/auth"
	"github.com/azrilpramudia/hidropedia-platform/pkg/response"
	"github.com/gin-gonic/gin"
)

const maxContentBodyBytes = 2_100_000

type HTTPHandler struct {
	service *Service
	logger  *slog.Logger
}

func NewHTTPHandler(service *Service, logger *slog.Logger) *HTTPHandler {
	return &HTTPHandler{service: service, logger: logger}
}

func decodeContent(c *gin.Context, target any) error {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxContentBodyBytes)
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

func (h *HTTPHandler) fail(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrValidation):
		response.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "The request is invalid.", []response.FieldError{{Field: "content", Message: "One or more content fields are invalid."}})
	case errors.Is(err, ErrNotFound):
		response.WriteError(c, http.StatusNotFound, "NOT_FOUND", "The requested resource was not found.", nil)
	case errors.Is(err, ErrConflict):
		response.WriteError(c, http.StatusConflict, "SLUG_ALREADY_EXISTS", "A resource with this name or slug already exists.", nil)
	case errors.Is(err, ErrInUse):
		response.WriteError(c, http.StatusConflict, "RESOURCE_IN_USE", "The category is assigned to one or more articles.", nil)
	default:
		h.logger.ErrorContext(c.Request.Context(), "content request failed", "request_id", c.GetString("request_id"), "error", err)
		response.WriteInternalError(c)
	}
}

func invalidBody(c *gin.Context) {
	response.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "The request is invalid.", []response.FieldError{{Field: "body", Message: "Provide a valid content request."}})
}

func queryFilters(c *gin.Context) Filters {
	return Filters{Page: queryInt(c, "page", 1), PageSize: queryInt(c, "page_size", 12), Query: c.Query("q"), Category: c.Query("category"), Tag: c.Query("tag"), Sort: c.DefaultQuery("sort", "newest"), Status: c.Query("status")}
}

func queryInt(c *gin.Context, key string, fallback int) int {
	value, err := strconv.Atoi(c.Query(key))
	if err != nil {
		return fallback
	}
	return value
}

func currentAdmin(c *gin.Context) (string, bool) {
	principal, ok := auth.PrincipalFromContext(c)
	return principal.ID, ok
}
