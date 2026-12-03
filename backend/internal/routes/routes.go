package routes

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/azrilpramudia/hidropedia-platform/internal/handler/health"
	"github.com/azrilpramudia/hidropedia-platform/internal/middleware"
	"github.com/azrilpramudia/hidropedia-platform/internal/modules/auth"
	"github.com/azrilpramudia/hidropedia-platform/internal/modules/contacts"
	"github.com/azrilpramudia/hidropedia-platform/internal/modules/content"
	"github.com/azrilpramudia/hidropedia-platform/internal/modules/media"
	"github.com/gin-gonic/gin"
)

func New(logger *slog.Logger, allowedOrigins []string, healthHandler *health.Handler, authHandler *auth.HTTPHandler, contentHandler *content.HTTPHandler, mediaHandler *media.HTTPHandler, contactHandler *contacts.HTTPHandler, sessionService middleware.SessionAuthenticator, secureCookies bool) (*gin.Engine, error) {
	router := gin.New()
	if err := router.SetTrustedProxies(nil); err != nil {
		return nil, fmt.Errorf("configure trusted proxies: %w", err)
	}
	router.Use(
		middleware.RequestID(logger),
		middleware.CORS(allowedOrigins),
		middleware.AccessLog(logger),
		middleware.Recovery(logger),
	)
	router.GET("/health/live", healthHandler.Live)
	router.GET("/health/ready", healthHandler.Ready)

	sessionCookieName, csrfCookieName := auth.CookieNames(secureCookies)
	authRoutes := router.Group("/api/v1/auth")
	authRoutes.POST("/login", middleware.RequireTrustedOrigin(allowedOrigins), middleware.NewLoginRateLimiter(10, 15*time.Minute).Middleware(), authHandler.Login)
	sessionRoutes := authRoutes.Group("")
	sessionRoutes.Use(middleware.RequireAuthentication(sessionService, sessionCookieName, logger))
	sessionRoutes.GET("/me", authHandler.Me)
	sessionRoutes.POST("/refresh", middleware.RequireCSRF(csrfCookieName), authHandler.Refresh)
	sessionRoutes.POST("/logout", middleware.RequireCSRF(csrfCookieName), authHandler.Logout)

	api := router.Group("/api/v1")
	api.GET("/articles", contentHandler.PublicArticles)
	api.GET("/articles/:slug", contentHandler.PublicArticle)
	api.GET("/categories", contentHandler.PublicCategories)
	api.GET("/categories/:slug", contentHandler.CategoryDetail)
	api.GET("/tags", contentHandler.PublicTags)
	api.GET("/tags/:slug", contentHandler.TagDetail)
	api.GET("/media/:id", mediaHandler.GetContent)
	api.POST("/contacts", middleware.NewIPRateLimiter(5, 15*time.Minute).Middleware(), contactHandler.Submit)

	admin := api.Group("/admin")
	admin.Use(middleware.RequireAuthentication(sessionService, sessionCookieName, logger), middleware.RequireRole("admin"))
	admin.GET("/articles", contentHandler.AdminArticles)
	admin.GET("/articles/:id", contentHandler.AdminArticle)
	admin.POST("/articles", middleware.RequireCSRF(csrfCookieName), contentHandler.CreateArticle)
	admin.PATCH("/articles/:id", middleware.RequireCSRF(csrfCookieName), contentHandler.UpdateArticle)
	admin.DELETE("/articles/:id", middleware.RequireCSRF(csrfCookieName), contentHandler.DeleteArticle)
	admin.POST("/articles/:id/publish", middleware.RequireCSRF(csrfCookieName), contentHandler.PublishArticle)
	admin.POST("/articles/:id/unpublish", middleware.RequireCSRF(csrfCookieName), contentHandler.UnpublishArticle)
	admin.POST("/articles/:id/archive", middleware.RequireCSRF(csrfCookieName), contentHandler.ArchiveArticle)
	admin.GET("/categories", contentHandler.AdminCategories)
	admin.POST("/categories", middleware.RequireCSRF(csrfCookieName), contentHandler.CreateCategory)
	admin.GET("/categories/:id", contentHandler.AdminCategory)
	admin.PATCH("/categories/:id", middleware.RequireCSRF(csrfCookieName), contentHandler.UpdateCategory)
	admin.DELETE("/categories/:id", middleware.RequireCSRF(csrfCookieName), contentHandler.DeleteCategory)
	admin.GET("/tags", contentHandler.AdminTags)
	admin.POST("/tags", middleware.RequireCSRF(csrfCookieName), contentHandler.CreateTag)
	admin.PATCH("/tags/:id", middleware.RequireCSRF(csrfCookieName), contentHandler.UpdateTag)
	admin.DELETE("/tags/:id", middleware.RequireCSRF(csrfCookieName), contentHandler.DeleteTag)
	admin.GET("/media", mediaHandler.List)
	admin.GET("/media/:id", mediaHandler.Get)
	admin.POST("/media", middleware.RequireCSRF(csrfCookieName), middleware.NewIPRateLimiter(60, time.Hour).Middleware(), mediaHandler.Upload)
	admin.DELETE("/media/:id", middleware.RequireCSRF(csrfCookieName), mediaHandler.Delete)
	admin.GET("/contacts", contactHandler.List)
	admin.GET("/contacts/:id", contactHandler.Get)
	admin.PATCH("/contacts/:id", middleware.RequireCSRF(csrfCookieName), contactHandler.UpdateStatus)
	admin.DELETE("/contacts/:id", middleware.RequireCSRF(csrfCookieName), contactHandler.Delete)
	return router, nil
}
