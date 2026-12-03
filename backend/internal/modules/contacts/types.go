package contacts

import (
	"context"
	"time"
)

type Message struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Subject   string    `json:"subject"`
	Message   string    `json:"message"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Input struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Subject string `json:"subject"`
	Message string `json:"message"`
}
type Filters struct {
	Page     int
	PageSize int
	Status   string
}
type Page struct {
	Number int `json:"page"`
	Size   int `json:"page_size"`
	Total  int `json:"total_items"`
	Pages  int `json:"total_pages"`
}

type Repository interface {
	Create(context.Context, Input) (Message, error)
	List(context.Context, Filters) ([]Message, int, error)
	Get(context.Context, string) (Message, error)
	UpdateStatus(context.Context, string, string) error
	Delete(context.Context, string) error
}
