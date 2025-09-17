package model

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/lib/pq"
)

// Post represents a blog post
type Post struct {
	ID        int       `json:"id" db:"id"`
	Title     string    `json:"title" db:"title"`
	Content   string    `json:"content" db:"content"`
	Tags      Tags      `json:"tags" db:"tags"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// CreatePostRequest represents the request payload for creating a post
type CreatePostRequest struct {
	Title   string   `json:"title" validate:"required,min=1,max=255"`
	Content string   `json:"content" validate:"required,min=1"`
	Tags    []string `json:"tags"`
}

// UpdatePostRequest represents the request payload for updating a post
type UpdatePostRequest struct {
	Title   *string  `json:"title,omitempty" validate:"omitempty,min=1,max=255"`
	Content *string  `json:"content,omitempty" validate:"omitempty,min=1"`
	Tags    []string `json:"tags,omitempty"`
}

// PostResponse represents the response for a post with related posts
type PostResponse struct {
	Post         *Post   `json:"post"`
	RelatedPosts []*Post `json:"related_posts,omitempty"`
}

// Tags is a custom type for handling PostgreSQL TEXT[] arrays
type Tags []string

// Value implements the driver.Valuer interface for database storage
func (t Tags) Value() (driver.Value, error) {
	if t == nil {
		return nil, nil
	}
	return pq.Array([]string(t)).Value()
}

// Scan implements the sql.Scanner interface for database retrieval
func (t *Tags) Scan(value interface{}) error {
	var pa pq.StringArray
	if err := pa.Scan(value); err != nil {
		return err
	}
	*t = Tags(pa)
	return nil
}

// MarshalJSON implements json.Marshaler
func (t Tags) MarshalJSON() ([]byte, error) {
	return json.Marshal([]string(t))
}

// UnmarshalJSON implements json.Unmarshaler
func (t *Tags) UnmarshalJSON(data []byte) error {
	var tags []string
	if err := json.Unmarshal(data, &tags); err != nil {
		return err
	}
	*t = Tags(tags)
	return nil
}

// String returns a string representation of tags
func (t Tags) String() string {
	return strings.Join([]string(t), ", ")
}

// ActivityLog represents an activity log entry
type ActivityLog struct {
	ID       int       `json:"id" db:"id"`
	Action   string    `json:"action" db:"action"`
	PostID   int       `json:"post_id" db:"post_id"`
	LoggedAt time.Time `json:"logged_at" db:"logged_at"`
}

// SearchResponse represents the response for search queries
type SearchResponse struct {
	Posts []Post `json:"posts"`
	Total int    `json:"total"`
}

// ElasticsearchPost represents a post document in Elasticsearch
type ElasticsearchPost struct {
	ID      int    `json:"id"`
	Title   string `json:"title"`
	Content string `json:"content"`
	Tags    Tags   `json:"tags"`
}

// ToElasticsearchPost converts a Post to ElasticsearchPost
func (p *Post) ToElasticsearchPost() *ElasticsearchPost {
	return &ElasticsearchPost{
		ID:      p.ID,
		Title:   p.Title,
		Content: p.Content,
		Tags:    p.Tags,
	}
}

// Validate validates the CreatePostRequest
func (r *CreatePostRequest) Validate() error {
	if strings.TrimSpace(r.Title) == "" {
		return fmt.Errorf("title is required")
	}
	if len(r.Title) > 255 {
		return fmt.Errorf("title must be less than 255 characters")
	}
	if strings.TrimSpace(r.Content) == "" {
		return fmt.Errorf("content is required")
	}
	return nil
}

// Validate validates the UpdatePostRequest
func (r *UpdatePostRequest) Validate() error {
	if r.Title != nil {
		if strings.TrimSpace(*r.Title) == "" {
			return fmt.Errorf("title cannot be empty")
		}
		if len(*r.Title) > 255 {
			return fmt.Errorf("title must be less than 255 characters")
		}
	}
	if r.Content != nil && strings.TrimSpace(*r.Content) == "" {
		return fmt.Errorf("content cannot be empty")
	}
	return nil
}
