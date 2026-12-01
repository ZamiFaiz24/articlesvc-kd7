package model

import (
	"errors"
	"strings"
)

type CreateArticleRequest struct {
	AuthorID string `json:"author_id"`
	Title    string `json:"title"`
	Body     string `json:"body"`
}

func (r CreateArticleRequest) Validate() error {
	if strings.TrimSpace(r.AuthorID) == "" {
		return errors.New("author_id is required")
	}

	if strings.TrimSpace(r.Title) == "" {
		return errors.New("title is required")
	}

	if strings.TrimSpace(r.Body) == "" {
		return errors.New("body is required")
	}

	return nil
}
