package content

import (
	"net/http"

	"github.com/azrilpramudia/hidropedia-platform/pkg/response"
	"github.com/gin-gonic/gin"
)

func (h *HTTPHandler) PublicCategories(c *gin.Context) {
	items, err := h.service.ListCategories(c.Request.Context(), true)
	if err != nil {
		h.fail(c, err)
		return
	}
	response.WriteSuccess(c, http.StatusOK, items)
}
func (h *HTTPHandler) AdminCategories(c *gin.Context) {
	items, err := h.service.ListCategories(c.Request.Context(), false)
	if err != nil {
		h.fail(c, err)
		return
	}
	response.WriteSuccess(c, http.StatusOK, items)
}
func (h *HTTPHandler) AdminCategory(c *gin.Context) {
	if !validUUID(c.Param("id")) {
		notFound(c)
		return
	}
	item, err := h.service.GetCategory(c.Request.Context(), c.Param("id"), false, false)
	if err != nil {
		h.fail(c, err)
		return
	}
	response.WriteSuccess(c, http.StatusOK, item)
}
func (h *HTTPHandler) CreateCategory(c *gin.Context) {
	var input CategoryInput
	if decodeContent(c, &input) != nil {
		invalidBody(c)
		return
	}
	item, err := h.service.SaveCategory(c.Request.Context(), "", input)
	if err != nil {
		h.fail(c, err)
		return
	}
	response.WriteSuccess(c, http.StatusCreated, item)
}
func (h *HTTPHandler) UpdateCategory(c *gin.Context) {
	key := c.Param("id")
	if !validUUID(key) {
		notFound(c)
		return
	}
	var input CategoryInput
	if decodeContent(c, &input) != nil {
		invalidBody(c)
		return
	}
	item, err := h.service.SaveCategory(c.Request.Context(), key, input)
	if err != nil {
		h.fail(c, err)
		return
	}
	response.WriteSuccess(c, http.StatusOK, item)
}
func (h *HTTPHandler) DeleteCategory(c *gin.Context) {
	if !validUUID(c.Param("id")) {
		notFound(c)
		return
	}
	if err := h.service.DeleteCategory(c.Request.Context(), c.Param("id")); err != nil {
		h.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *HTTPHandler) PublicTags(c *gin.Context) {
	items, err := h.service.ListTags(c.Request.Context(), true)
	if err != nil {
		h.fail(c, err)
		return
	}
	response.WriteSuccess(c, http.StatusOK, items)
}
func (h *HTTPHandler) AdminTags(c *gin.Context) {
	items, err := h.service.ListTags(c.Request.Context(), false)
	if err != nil {
		h.fail(c, err)
		return
	}
	response.WriteSuccess(c, http.StatusOK, items)
}
func (h *HTTPHandler) CreateTag(c *gin.Context) {
	var input TagInput
	if decodeContent(c, &input) != nil {
		invalidBody(c)
		return
	}
	item, err := h.service.SaveTag(c.Request.Context(), "", input)
	if err != nil {
		h.fail(c, err)
		return
	}
	response.WriteSuccess(c, http.StatusCreated, item)
}
func (h *HTTPHandler) UpdateTag(c *gin.Context) {
	key := c.Param("id")
	if !validUUID(key) {
		notFound(c)
		return
	}
	var input TagInput
	if decodeContent(c, &input) != nil {
		invalidBody(c)
		return
	}
	item, err := h.service.SaveTag(c.Request.Context(), key, input)
	if err != nil {
		h.fail(c, err)
		return
	}
	response.WriteSuccess(c, http.StatusOK, item)
}
func (h *HTTPHandler) DeleteTag(c *gin.Context) {
	if !validUUID(c.Param("id")) {
		notFound(c)
		return
	}
	if err := h.service.DeleteTag(c.Request.Context(), c.Param("id")); err != nil {
		h.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *HTTPHandler) TagDetail(c *gin.Context) {
	tag, err := h.service.GetTag(c.Request.Context(), c.Param("slug"), true, true)
	if err != nil {
		h.fail(c, err)
		return
	}
	filters := queryFilters(c)
	filters.Tag = tag.Slug
	articles, page, err := h.service.ListArticles(c.Request.Context(), filters, false)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"tag": tag, "articles": articles}, "meta": pageMeta(page)})
}
