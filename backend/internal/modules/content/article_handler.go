package content

import (
	"net/http"

	"github.com/azrilpramudia/hidropedia-platform/pkg/response"
	"github.com/gin-gonic/gin"
)

func (h *HTTPHandler) PublicArticles(c *gin.Context) {
	items, page, err := h.service.ListArticles(c.Request.Context(), queryFilters(c), false)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items, "meta": gin.H{"page": page.Number, "page_size": page.Size, "total_items": page.Total, "total_pages": page.Pages}})
}

func (h *HTTPHandler) PublicArticle(c *gin.Context) {
	item, err := h.service.GetArticle(c.Request.Context(), c.Param("slug"), false)
	if err != nil {
		h.fail(c, err)
		return
	}
	response.WriteSuccess(c, http.StatusOK, item)
}

func (h *HTTPHandler) AdminArticles(c *gin.Context) {
	filters := queryFilters(c)
	if filters.Status != "" && filters.Status != "draft" && filters.Status != "published" && filters.Status != "archived" {
		response.WriteError(c, http.StatusBadRequest, "VALIDATION_ERROR", "The request is invalid.", []response.FieldError{{Field: "status", Message: "Use draft, published, or archived."}})
		return
	}
	items, page, err := h.service.ListArticles(c.Request.Context(), filters, true)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items, "meta": gin.H{"page": page.Number, "page_size": page.Size, "total_items": page.Total, "total_pages": page.Pages}})
}

func (h *HTTPHandler) AdminArticle(c *gin.Context) {
	if !validUUID(c.Param("id")) {
		notFound(c)
		return
	}
	item, err := h.service.GetArticle(c.Request.Context(), c.Param("id"), true)
	if err != nil {
		h.fail(c, err)
		return
	}
	response.WriteSuccess(c, http.StatusOK, item)
}

func (h *HTTPHandler) CreateArticle(c *gin.Context) {
	var input ArticleInput
	if decodeContent(c, &input) != nil {
		invalidBody(c)
		return
	}
	authorID, ok := currentAdmin(c)
	if !ok {
		notFound(c)
		return
	}
	item, err := h.service.SaveArticle(c.Request.Context(), "", authorID, input, true)
	if err != nil {
		h.fail(c, err)
		return
	}
	response.WriteSuccess(c, http.StatusCreated, item)
}

func (h *HTTPHandler) UpdateArticle(c *gin.Context) {
	articleID := c.Param("id")
	if !validUUID(articleID) {
		notFound(c)
		return
	}
	var input ArticleInput
	if decodeContent(c, &input) != nil {
		invalidBody(c)
		return
	}
	item, err := h.service.SaveArticle(c.Request.Context(), articleID, "", input, false)
	if err != nil {
		h.fail(c, err)
		return
	}
	response.WriteSuccess(c, http.StatusOK, item)
}

func (h *HTTPHandler) DeleteArticle(c *gin.Context) {
	if !validUUID(c.Param("id")) {
		notFound(c)
		return
	}
	if err := h.service.DeleteArticle(c.Request.Context(), c.Param("id")); err != nil {
		h.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *HTTPHandler) PublishArticle(c *gin.Context)   { h.setArticleStatus(c, "published") }
func (h *HTTPHandler) UnpublishArticle(c *gin.Context) { h.setArticleStatus(c, "draft") }
func (h *HTTPHandler) ArchiveArticle(c *gin.Context) {
	if !validUUID(c.Param("id")) {
		notFound(c)
		return
	}
	if err := h.service.ArchiveArticle(c.Request.Context(), c.Param("id")); err != nil {
		h.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
func (h *HTTPHandler) setArticleStatus(c *gin.Context, status string) {
	if !validUUID(c.Param("id")) {
		notFound(c)
		return
	}
	if err := h.service.SetArticleStatus(c.Request.Context(), c.Param("id"), status); err != nil {
		h.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *HTTPHandler) CategoryDetail(c *gin.Context) {
	category, err := h.service.GetCategory(c.Request.Context(), c.Param("slug"), true, true)
	if err != nil {
		h.fail(c, err)
		return
	}
	filters := queryFilters(c)
	filters.Category = category.Slug
	articles, page, err := h.service.ListArticles(c.Request.Context(), filters, false)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"category": category, "articles": articles}, "meta": pageMeta(page)})
}

func notFound(c *gin.Context) {
	response.WriteError(c, http.StatusNotFound, "NOT_FOUND", "The requested resource was not found.", nil)
}
func pageMeta(page Page) gin.H {
	return gin.H{"page": page.Number, "page_size": page.Size, "total_items": page.Total, "total_pages": page.Pages}
}
