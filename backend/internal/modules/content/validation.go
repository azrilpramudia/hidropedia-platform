package content

import (
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

func ValidateArticle(input ArticleInput) error {
	if length(strings.TrimSpace(input.Title)) < 1 || length(input.Title) > 200 {
		return fmt.Errorf("title must be between 1 and 200 characters")
	}
	if !validSlug(input.Slug, 220) {
		return fmt.Errorf("slug must be URL-safe and at most 220 characters")
	}
	if input.Excerpt != nil && length(*input.Excerpt) > 500 {
		return fmt.Errorf("excerpt must be at most 500 characters")
	}
	if strings.TrimSpace(input.Content) == "" || len(input.Content) > 2_000_000 {
		return fmt.Errorf("content is required and must be at most 2 MB")
	}
	if input.SEOTitle != nil && length(*input.SEOTitle) > 200 {
		return fmt.Errorf("seo_title must be at most 200 characters")
	}
	if input.SEODescription != nil && length(*input.SEODescription) > 320 {
		return fmt.Errorf("seo_description must be at most 320 characters")
	}
	if input.CategoryID != nil && !validUUID(*input.CategoryID) {
		return fmt.Errorf("category_id must be a UUID")
	}
	if input.CoverMediaID != nil && !validUUID(*input.CoverMediaID) {
		return fmt.Errorf("cover_media_id must be a UUID")
	}
	if len(input.TagIDs) > 50 {
		return fmt.Errorf("tag_ids must contain at most 50 items")
	}
	for _, tagID := range input.TagIDs {
		if !validUUID(tagID) {
			return fmt.Errorf("tag_ids must contain UUIDs")
		}
	}
	return nil
}

func ValidateCategory(input CategoryInput) error {
	if length(strings.TrimSpace(input.Name)) < 1 || length(input.Name) > 100 {
		return fmt.Errorf("name must be between 1 and 100 characters")
	}
	if !validSlug(input.Slug, 120) {
		return fmt.Errorf("slug must be URL-safe and at most 120 characters")
	}
	if input.Description != nil && length(*input.Description) > 2000 {
		return fmt.Errorf("description must be at most 2000 characters")
	}
	return nil
}

func ValidateTag(input TagInput) error {
	if length(strings.TrimSpace(input.Name)) < 1 || length(input.Name) > 80 {
		return fmt.Errorf("name must be between 1 and 80 characters")
	}
	if !validSlug(input.Slug, 100) {
		return fmt.Errorf("slug must be URL-safe and at most 100 characters")
	}
	return nil
}

func validSlug(value string, max int) bool {
	return length(value) <= max && slugPattern.MatchString(value)
}

func validUUID(value string) bool {
	if len(value) != 36 || value[8] != '-' || value[13] != '-' || value[18] != '-' || value[23] != '-' {
		return false
	}
	_, err := hex.DecodeString(strings.ReplaceAll(value, "-", ""))
	return err == nil
}

func length(value string) int { return utf8.RuneCountInString(value) }
