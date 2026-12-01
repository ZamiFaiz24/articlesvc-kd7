package repository

import (
	"context"
	"database/sql"
	"fmt"

	"articlesvc-kd7/internal/model"
)

type ArticleRepository struct {
	db *sql.DB
}

func NewArticleRepository(db *sql.DB) *ArticleRepository {
	return &ArticleRepository{
		db: db,
	}
}

func (r *ArticleRepository) Create(
	ctx context.Context,
	req model.CreateArticleRequest,
) (model.Article, error) {
	query := `
		INSERT INTO articles_kd7 (
			id,
			author_id,
			title,
			body
		)
		VALUES (
			gen_random_uuid()::text,
			$1,
			$2,
			$3
		)
		RETURNING id, author_id, title, body, created_at
	`

	var article model.Article

	err := r.db.QueryRowContext(
		ctx,
		query,
		req.AuthorID,
		req.Title,
		req.Body,
	).Scan(
		&article.ID,
		&article.AuthorID,
		&article.Title,
		&article.Body,
		&article.CreatedAt,
	)

	if err != nil {
		return model.Article{}, fmt.Errorf("create article: %w", err)
	}

	return article, nil
}
