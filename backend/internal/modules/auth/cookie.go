package auth

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func CookieNames(secure bool) (string, string) {
	if secure {
		return "__Host-hidropedia_session", "__Host-hidropedia_csrf"
	}
	return "hidropedia_session", "hidropedia_csrf"
}

func SetCookies(c *gin.Context, token, csrfToken string, ttl time.Duration, secure bool) {
	sessionName, csrfName := CookieNames(secure)
	maxAge := int(ttl.Seconds())
	setCookie(c, &http.Cookie{Name: sessionName, Value: token, Path: "/", MaxAge: maxAge, HttpOnly: true, Secure: secure, SameSite: http.SameSiteStrictMode})
	setCookie(c, &http.Cookie{Name: csrfName, Value: csrfToken, Path: "/", MaxAge: maxAge, HttpOnly: false, Secure: secure, SameSite: http.SameSiteStrictMode})
}

func ClearCookies(c *gin.Context, secure bool) {
	sessionName, csrfName := CookieNames(secure)
	for _, name := range []string{sessionName, csrfName} {
		setCookie(c, &http.Cookie{Name: name, Value: "", Path: "/", MaxAge: -1, Expires: time.Unix(1, 0), HttpOnly: name == sessionName, Secure: secure, SameSite: http.SameSiteStrictMode})
	}
}

func setCookie(c *gin.Context, cookie *http.Cookie) {
	if cookie.MaxAge > 0 {
		cookie.Expires = time.Now().Add(time.Duration(cookie.MaxAge) * time.Second)
	}
	c.Writer.Header().Add("Set-Cookie", cookie.String())
}
