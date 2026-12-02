package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"articlesvc-kd7/internal/model"
)

type ArticleRepository struct {
	db *sql.DB
}

type ArticleListParams struct {
    AuthorName      string
    SearchQuery     string
    Limit           int
    CursorCreatedAt *time.Time
    CursorID        string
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

func (r *ArticleRepository) List(
    ctx context.Context,
    params ArticleListParams,
) ([]model.Article, error) {
    query := `
		SELECT
			a.id,
			a.author_id,
			a.title,
			a.body,
			a.created_at
		FROM articles_kd7 a
		JOIN authors au ON au.id = a.author_id
		WHERE
			($1 = '' OR au.name = $1)
			AND (
				$2 = ''
				OR (
					(
						to_tsvector(
							'indonesian'::regconfig,
							a.title || ' ' || a.body
						)
						||
						to_tsvector(
							'english'::regconfig,
							a.title || ' ' || a.body
						)
					) @@ websearch_to_tsquery('indonesian', $2)
					OR
					(
						(
							to_tsvector(
								'indonesian'::regconfig,
								a.title || ' ' || a.body
							)
							||
							to_tsvector(
								'english'::regconfig,
								a.title || ' ' || a.body
							)
						) @@ websearch_to_tsquery('english', $2)
					)
				)
			)
			AND (
				$3::timestamptz IS NULL
				OR (a.created_at, a.id) < ($3, $4)
			)
		ORDER BY a.created_at DESC, a.id DESC
		LIMIT $5
	`

    rows, err := r.db.QueryContext(
		ctx, query, params.AuthorName, params.SearchQuery, params.CursorCreatedAt, params.CursorID, params.Limit)
    if err != nil {
        return nil, fmt.Errorf("list articles: %w", err)
    }
    defer rows.Close()

    var articles []model.Article

    for rows.Next() {
        var article model.Article

        err := rows.Scan(
            &article.ID,
            &article.AuthorID,
            &article.Title,
            &article.Body,
            &article.CreatedAt,
        )
        if err != nil {
            return nil, fmt.Errorf("scan article: %w", err)
        }

        articles = append(articles, article)
    }

    if err := rows.Err(); err != nil {
        return nil, fmt.Errorf("iterate articles: %w", err)
    }

    return articles, nil
}