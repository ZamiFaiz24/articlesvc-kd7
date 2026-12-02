package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5/pgconn"
	"net/http"
	"strconv"
	"strings"
	"articlesvc-kd7/internal/model"
	"articlesvc-kd7/internal/repository"
)

type articleRepository interface {
    Create(ctx context.Context, req model.CreateArticleRequest) (model.Article, error)
    List(ctx context.Context, params repository.ArticleListParams) ([]model.Article, error)
}

type ArticleHandler struct {
	repo articleRepository
}

var errInvalidLimit = errors.New("limit must be between 1 and 100")

func NewArticleHandler(repo articleRepository) *ArticleHandler {
	return &ArticleHandler{repo: repo}
}

type articleListRequest struct {
	Author string
	Query  string
	Limit  int
	Cursor string
}

func parseArticleListRequest(r *http.Request) (articleListRequest, error) {
	params := r.URL.Query()

	result := articleListRequest{
		Author: strings.TrimSpace(params.Get("author")),
		Query:  strings.TrimSpace(params.Get("query")),
		Limit:  20,
		Cursor: params.Get("cursor"),
	}

	if limit := params.Get("limit"); limit != "" {
		parsedLimit, err := strconv.Atoi(limit)
		if err != nil || parsedLimit < 1 || parsedLimit > 100 {
			return result, errInvalidLimit
		}

		result.Limit = parsedLimit
	}

	return result, nil
}

func parseCursor(token string) (*cursorData, error) {
	if token == "" {
		return nil, nil
	}

	data, err := decodeCursor(token)
	if err != nil {
		return nil, errors.New("invalid cursor")
	}

	return &data, nil
}

func (h *ArticleHandler) List(w http.ResponseWriter, r *http.Request) {
	// Parse request parameters.
	params, err := parseArticleListRequest(r)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Decode cursor if provided.
	cursor, err := parseCursor(params.Cursor)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Prepare repository parameters.
	repoParams := repository.ArticleListParams{
		AuthorName:  params.Author,
		SearchQuery: params.Query,
		Limit:       params.Limit + 1,
	}

	if cursor != nil {
		repoParams.CursorCreatedAt = &cursor.CreatedAt
		repoParams.CursorID = cursor.ID
	}

	// Fetch articles from repository.
	articles, err := h.repo.List(r.Context(), repoParams)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to retrieve articles")
		return
	}

	// Determine whether another page exists.
	hasNextPage := len(articles) > params.Limit

	if hasNextPage {
		articles = articles[:params.Limit]
	}

	// Generate next cursor.
	var nextCursor *string

	if hasNextPage {
		lastArticle := articles[len(articles)-1]

		token, err := encodeCursor(cursorData{
			CreatedAt: lastArticle.CreatedAt,
			ID:        lastArticle.ID,
		})
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "failed to generate cursor")
			return
		}

		nextCursor = &token
	}

	// Return JSON response.
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"data":        articles,
		"next_cursor": nextCursor,
	})
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		fmt.Printf("failed to encode JSON response: %v\n", err)
	}
}

func writeJSONError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{
		"error": message,
	})
}

func (h *ArticleHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req model.CreateArticleRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid JSON request body")
		return
	}

	if err := req.Validate(); err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	article, err := h.repo.Create(r.Context(), req)
	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			writeJSONError(
				w,
				http.StatusUnprocessableEntity,
				"author_id does not reference an existing author",
			)
			return
		}

		writeJSONError(w, http.StatusInternalServerError, "failed to create article")
		return
	}

	writeJSON(w, http.StatusCreated, article)
}