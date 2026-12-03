package content

import "time"

type Article struct {
	ID             string     `json:"id"`
	Title          string     `json:"title"`
	Slug           string     `json:"slug"`
	Excerpt        *string    `json:"excerpt"`
	Content        string     `json:"content,omitempty"`
	Status         string     `json:"status,omitempty"`
	Category       *Category  `json:"category"`
	Tags           []Tag      `json:"tags"`
	Author         *Author    `json:"author,omitempty"`
	CoverImage     *Cover     `json:"cover_image"`
	SEOTitle       *string    `json:"seo_title,omitempty"`
	SEODescription *string    `json:"seo_description,omitempty"`
	PublishedAt    *time.Time `json:"published_at"`
	CreatedAt      time.Time  `json:"created_at,omitempty"`
	UpdatedAt      time.Time  `json:"updated_at,omitempty"`
}

type Category struct {
	ID          string  `json:"id,omitempty"`
	Name        string  `json:"name"`
	Slug        string  `json:"slug"`
	Description *string `json:"description"`
}

type Tag struct {
	ID   string `json:"id,omitempty"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type Author struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Cover struct {
	URL     string  `json:"url"`
	AltText *string `json:"alt_text"`
}

type Page struct {
	Number int `json:"page"`
	Size   int `json:"page_size"`
	Total  int `json:"total_items"`
	Pages  int `json:"total_pages"`
}

type Filters struct {
	Page     int
	PageSize int
	Query    string
	Category string
	Tag      string
	Sort     string
	Status   string
}

type ArticleInput struct {
	Title          string   `json:"title"`
	Slug           string   `json:"slug"`
	Excerpt        *string  `json:"excerpt"`
	Content        string   `json:"content"`
	CategoryID     *string  `json:"category_id"`
	TagIDs         []string `json:"tag_ids"`
	CoverMediaID   *string  `json:"cover_media_id"`
	SEOTitle       *string  `json:"seo_title"`
	SEODescription *string  `json:"seo_description"`
}

type CategoryInput struct {
	Name        string  `json:"name"`
	Slug        string  `json:"slug"`
	Description *string `json:"description"`
}

type TagInput struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}
