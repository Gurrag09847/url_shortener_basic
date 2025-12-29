package shortener

import "time"

type CreateURLRequest struct {
	URL string `json:"url"`
}

type UpdateURLRequest CreateURLRequest

type URL struct {
	ID        int       `json:"id" db:"id"`
	URL       string    `json:"url" db:"url"`
	ShortCode string    `json:"short_code" db:"short_code"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type URLStats struct {
	ID          int       `json:"id" db:"id"`
	URL         string    `json:"url" db:"url"`
	ShortCode   string    `json:"short_code" db:"short_code"`
	AccessCount int       `json:"access_count" db:"access_count"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}
