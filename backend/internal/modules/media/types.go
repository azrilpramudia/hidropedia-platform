package media

import (
	"context"
	"time"
)

type Item struct {
	ID           string    `json:"id"`
	OriginalName string    `json:"original_name"`
	ObjectKey    string    `json:"-"`
	URL          string    `json:"url"`
	MIMEType     string    `json:"mime_type"`
	SizeBytes    int64     `json:"size_bytes"`
	AltText      *string   `json:"alt_text"`
	Width        int       `json:"width"`
	Height       int       `json:"height"`
	CreatedAt    time.Time `json:"created_at"`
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
}
type ImageInfo struct {
	MIMEType  string
	Extension string
	Width     int
	Height    int
}

type Repository interface {
	Create(context.Context, string, string, string, string, int64, *string, int, int) (Item, error)
	Get(context.Context, string) (Item, error)
	List(context.Context, Filters) ([]Item, int, error)
	DeleteUnreferenced(context.Context, string, func(string) error) error
}
