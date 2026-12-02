package handler

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5/pgconn"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"articlesvc-kd7/internal/model"
	"articlesvc-kd7/internal/repository"
)

type mockArticleRepository struct {
	createFunc func(context.Context, model.CreateArticleRequest) (model.Article, error)
	listFunc   func(context.Context, repository.ArticleListParams) ([]model.Article, error)
}

func (m *mockArticleRepository) Create(
	ctx context.Context,
	req model.CreateArticleRequest,
) (model.Article, error) {
	return m.createFunc(ctx, req)
}

func (m *mockArticleRepository) List(
	ctx context.Context,
	params repository.ArticleListParams,
) ([]model.Article, error) {
	return m.listFunc(ctx, params)
}

func TestParseArticleListRequest(t *testing.T) {
	tests := []struct {
		name          string
		query         string
		expectedLimit int
		wantErr       bool
	}{
		{
			name:          "default limit",
			query:         "",
			expectedLimit: 20,
		},
		{
			name:          "custom limit",
			query:         "?limit=50",
			expectedLimit: 50,
		},
		{
			name:    "invalid limit",
			query:   "?limit=abc",
			wantErr: true,
		},
		{
			name:    "limit below minimum",
			query:   "?limit=0",
			wantErr: true,
		},
		{
			name:    "limit above maximum",
			query:   "?limit=101",
			wantErr: true,
		},
		{
			name:          "all parameters",
			query:         "?author=Test+Author&query=pertanian&limit=30&cursor=abc123",
			expectedLimit: 30,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/articles"+tt.query, nil)

			result, err := parseArticleListRequest(req)

			if tt.wantErr {
				if err == nil {
					t.Fatal("Expected an error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if result.Limit != tt.expectedLimit {
				t.Errorf("Expected limit %d, got %d", tt.expectedLimit, result.Limit)
			}
		})
	}
}

func TestParseCursor(t *testing.T) {
	t.Run("empty cursor", func(t *testing.T) {
		result, err := parseCursor("")

		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}

		if result != nil {
			t.Error("Expected nil cursor data")
		}
	})

	t.Run("valid cursor", func(t *testing.T) {
		original := cursorData{
			CreatedAt: time.Date(2026, 1, 3, 10, 0, 0, 0, time.UTC),
			ID:        "article-test-001",
		}

		payload, err := json.Marshal(original)
		if err != nil {
			t.Fatal(err)
		}

		token := base64.RawURLEncoding.EncodeToString(payload)

		result, err := parseCursor(token)
		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}

		if result.ID != original.ID {
			t.Errorf("Expected ID %s, got %s", original.ID, result.ID)
		}
	})

	t.Run("invalid cursor", func(t *testing.T) {
		_, err := parseCursor("invalid-base64")

		if err == nil {
			t.Error("Expected error for invalid cursor")
		}
	})
}

func TestArticleHandlerCreate(t *testing.T) {
	expectedArticle := model.Article{
		ID:        "article-test-001",
		AuthorID:  "author-test-001",
		Title:     "Belajar Go",
		Body:      "Membuat REST API menggunakan Go",
		CreatedAt: time.Date(2026, 1, 3, 10, 0, 0, 0, time.UTC),
	}

	mockRepo := &mockArticleRepository{
		createFunc: func(
			ctx context.Context,
			req model.CreateArticleRequest,
		) (model.Article, error) {
			return expectedArticle, nil
		},
	}

	articleHandler := NewArticleHandler(mockRepo)

	requestBody := `{
		"author_id": "author-test-001",
		"title": "Belajar Go",
		"body": "Membuat REST API menggunakan Go"
	}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/articles",
		strings.NewReader(requestBody),
	)

	recorder := httptest.NewRecorder()

	articleHandler.Create(recorder, req)

	if recorder.Code != http.StatusCreated {
		t.Fatalf(
			"Expected status %d, got %d",
			http.StatusCreated,
			recorder.Code,
		)
	}

	var response model.Article

	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if response.ID != expectedArticle.ID {
		t.Errorf("Expected ID %s, got %s", expectedArticle.ID, response.ID)
	}

	if response.Title != expectedArticle.Title {
		t.Errorf("Expected title %s, got %s", expectedArticle.Title, response.Title)
	}
}

func TestArticleHandlerCreateInvalidRequest(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{
			name: "invalid JSON",
			body: `{"author_id":`,
		},
		{
			name: "missing author ID",
			body: `{"title":"Belajar Go","body":"Artikel Go"}`,
		},
		{
			name: "missing title",
			body: `{"author_id":"author-test-001","body":"Artikel Go"}`,
		},
		{
			name: "missing body",
			body: `{"author_id":"author-test-001","title":"Belajar Go"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := &mockArticleRepository{}

			articleHandler := NewArticleHandler(mockRepo)

			req := httptest.NewRequest(
				http.MethodPost,
				"/articles",
				strings.NewReader(tt.body),
			)

			recorder := httptest.NewRecorder()

			articleHandler.Create(recorder, req)

			if recorder.Code != http.StatusBadRequest {
				t.Errorf(
					"Expected status %d, got %d",
					http.StatusBadRequest,
					recorder.Code,
				)
			}
		})
	}
}

func TestArticleHandlerCreateRepositoryError(t *testing.T) {
	mockRepo := &mockArticleRepository{
		createFunc: func(
			ctx context.Context,
			req model.CreateArticleRequest,
		) (model.Article, error) {
			return model.Article{}, errors.New("database error")
		},
	}

	articleHandler := NewArticleHandler(mockRepo)

	requestBody := `{
		"author_id": "author-test-001",
		"title": "Belajar Go",
		"body": "Artikel Go"
	}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/articles",
		strings.NewReader(requestBody),
	)

	recorder := httptest.NewRecorder()

	articleHandler.Create(recorder, req)

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf(
			"Expected status %d, got %d",
			http.StatusInternalServerError,
			recorder.Code,
		)
	}
}

func TestArticleHandlerCreateAuthorNotFound(t *testing.T) {
	mockRepo := &mockArticleRepository{
		createFunc: func(
			ctx context.Context,
			req model.CreateArticleRequest,
		) (model.Article, error) {
			return model.Article{}, &pgconn.PgError{
				Code: "23503",
			}
		},
	}

	articleHandler := NewArticleHandler(mockRepo)

	requestBody := `{
		"author_id": "author-not-found",
		"title": "Belajar Go",
		"body": "Artikel Go"
	}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/articles",
		strings.NewReader(requestBody),
	)

	recorder := httptest.NewRecorder()

	articleHandler.Create(recorder, req)

	if recorder.Code != http.StatusUnprocessableEntity {
		t.Errorf(
			"Expected status %d, got %d",
			http.StatusUnprocessableEntity,
			recorder.Code,
		)
	}
}