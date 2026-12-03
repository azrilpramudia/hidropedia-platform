package auth

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/mail"
	"strings"
	"unicode/utf8"

	"github.com/azrilpramudia/hidropedia-platform/pkg/response"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

const maxAuthBodyBytes = 16 * 1024
const PrincipalContextKey = "authenticated_principal"

type HTTPHandler struct {
	service *Service
	logger  *slog.Logger
	secure  bool
}

func NewHTTPHandler(service *Service, logger *slog.Logger, secureCookies bool) *HTTPHandler {
	return &HTTPHandler{service: service, logger: logger, secure: secureCookies}
}

func (h *HTTPHandler) Login(c *gin.Context) {
	var request struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := decodeRequest(c, &request); err != nil {
		response.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "The request is invalid.", []response.FieldError{{Field: "body", Message: "Provide a valid login request."}})
		return
	}
	request.Email = strings.ToLower(strings.TrimSpace(request.Email))
	if !validEmail(request.Email) || utf8.RuneCountInString(request.Password) == 0 || utf8.RuneCountInString(request.Password) > 128 {
		response.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "The request is invalid.", []response.FieldError{{Field: "credentials", Message: "Email or password format is invalid."}})
		return
	}

	result, err := h.service.Login(c.Request.Context(), request.Email, request.Password)
	if errors.Is(err, ErrInvalidCredentials) {
		response.WriteError(c, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Email or password is invalid.", nil)
		return
	}
	if err != nil {
		h.logError(c, "admin login failed", err)
		response.WriteInternalError(c)
		return
	}
	SetCookies(c, result.Token, result.CSRFToken, h.service.sessionTTL, h.secure)
	response.WriteSuccess(c, http.StatusOK, userPayload(result.Principal, result.CSRFToken))
}

func (h *HTTPHandler) Me(c *gin.Context) {
	principal, ok := PrincipalFromContext(c)
	if !ok {
		response.WriteError(c, http.StatusUnauthorized, "UNAUTHENTICATED", "Authentication is required.", nil)
		return
	}
	csrfCookieName := csrfName(h.secure)
	csrfToken, _ := c.Cookie(csrfCookieName)
	response.WriteSuccess(c, http.StatusOK, userPayload(principal, csrfToken))
}

func (h *HTTPHandler) Refresh(c *gin.Context) {
	principal, ok := PrincipalFromContext(c)
	if !ok {
		response.WriteError(c, http.StatusUnauthorized, "UNAUTHENTICATED", "Authentication is required.", nil)
		return
	}
	sessionName, _ := CookieNames(h.secure)
	rawToken, _ := c.Cookie(sessionName)
	result, err := h.service.Refresh(c.Request.Context(), principal, rawToken)
	if errors.Is(err, ErrInvalidSession) || errors.Is(err, pgx.ErrNoRows) {
		response.WriteError(c, http.StatusUnauthorized, "UNAUTHENTICATED", "The session is no longer valid.", nil)
		return
	}
	if err != nil {
		h.logError(c, "admin session refresh failed", err)
		response.WriteInternalError(c)
		return
	}
	SetCookies(c, result.Token, result.CSRFToken, h.service.sessionTTL, h.secure)
	response.WriteSuccess(c, http.StatusOK, userPayload(result.Principal, result.CSRFToken))
}

func (h *HTTPHandler) Logout(c *gin.Context) {
	principal, ok := PrincipalFromContext(c)
	if !ok {
		response.WriteError(c, http.StatusUnauthorized, "UNAUTHENTICATED", "Authentication is required.", nil)
		return
	}
	sessionName, _ := CookieNames(h.secure)
	rawToken, _ := c.Cookie(sessionName)
	if err := h.service.Logout(c.Request.Context(), principal, rawToken); err != nil {
		h.logError(c, "admin logout failed", err)
		response.WriteInternalError(c)
		return
	}
	ClearCookies(c, h.secure)
	c.Status(http.StatusNoContent)
}

func (h *HTTPHandler) logError(c *gin.Context, message string, err error) {
	h.logger.ErrorContext(c.Request.Context(), message, "request_id", c.GetString("request_id"), "error", err)
}

func userPayload(principal Principal, csrfToken string) gin.H {
	return gin.H{
		"id":         principal.ID,
		"name":       principal.Name,
		"email":      principal.Email,
		"roles":      principal.Roles,
		"csrf_token": csrfToken,
	}
}

func decodeRequest(c *gin.Context, target any) error {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxAuthBodyBytes)
	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
		return errors.New("request must contain one JSON object")
	}
	return nil
}

func validEmail(value string) bool {
	if len(value) > 255 {
		return false
	}
	address, err := mail.ParseAddress(value)
	return err == nil && address.Address == value
}

func csrfName(secure bool) string {
	_, name := CookieNames(secure)
	return name
}

func PrincipalFromContext(c *gin.Context) (Principal, bool) {
	value, ok := c.Get(PrincipalContextKey)
	if !ok {
		return Principal{}, false
	}
	principal, ok := value.(Principal)
	return principal, ok
}
