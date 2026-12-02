package repository

import (
	"context"
	"fmt"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"articlesvc-kd7/internal/config"
	"articlesvc-kd7/internal/database"
	"articlesvc-kd7/internal/model"

	"github.com/joho/godotenv"
)

func TestArticleRepositoryCreate(t *testing.T) {
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("Failed to get test file location")
	}

	projectRoot := filepath.Join(filepath.Dir(filename), "../..")
	envPath := filepath.Join(projectRoot, ".env")

	env, err := godotenv.Read(envPath)
	if err != nil {
		t.Fatalf("Failed to read .env file: %v", err)
	}

	cfg := &config.Config{
		AppPort:    env["APP_PORT"],
		DBHost:     env["DB_HOST"],
		DBPort:     env["DB_PORT"],
		DBUser:     env["DB_USER"],
		DBPassword: env["DB_PASSWORD"],
		DBName:     env["DB_NAME"],
		DBSSLMode:  env["DB_SSLMODE"],
	}

	db, err := database.Connect(cfg)
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}

	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("Failed to close database connection: %v", err)
		}
	})

	repo := NewArticleRepository(db)

	t.Cleanup(func() {
		_, err := db.Exec(
			"DELETE FROM articles_kd7 WHERE author_id = $1 AND title = $2",
			"author-test-001",
			"Testing Article Repository",
		)
		if err != nil {
			t.Errorf("Failed to clean up test article: %v", err)
		}
	})

	req := model.CreateArticleRequest{
		AuthorID: "author-test-001",
		Title:    "Testing Article Repository",
		Body:     "This is an integration test for creating an article.",
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	article, err := repo.Create(ctx, req)
	if err != nil {
		t.Fatalf("Failed to create article: %v", err)
	}

	if article.ID == "" {
		t.Error("Expected article ID to be generated")
	}

	if article.AuthorID != req.AuthorID {
		t.Errorf("Expected author ID %q, got %q", req.AuthorID, article.AuthorID)
	}

	if article.Title != req.Title {
		t.Errorf("Expected title %q, got %q", req.Title, article.Title)
	}

	if article.Body != req.Body {
		t.Errorf("Expected body %q, got %q", req.Body, article.Body)
	}

	if article.CreatedAt.IsZero() {
		t.Error("Expected created_at to be populated")
	}

	t.Logf("Successfully created article with ID: %s", article.ID)
}

func TestArticleRepositoryList(t *testing.T) {
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("Failed to get test file location")
	}

	projectRoot := filepath.Join(filepath.Dir(filename), "../..")
	env, err := godotenv.Read(filepath.Join(projectRoot, ".env"))
	if err != nil {
		t.Fatalf("Failed to read .env file: %v", err)
	}

	cfg := &config.Config{
		AppPort:    env["APP_PORT"],
		DBHost:     env["DB_HOST"],
		DBPort:     env["DB_PORT"],
		DBUser:     env["DB_USER"],
		DBPassword: env["DB_PASSWORD"],
		DBName:     env["DB_NAME"],
		DBSSLMode:  env["DB_SSLMODE"],
	}

	db, err := database.Connect(cfg)
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}

	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("Failed to close database connection: %v", err)
		}
	})

	repo := NewArticleRepository(db)

	var articleIDs []string

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	authorID := "author-test-list-001"
	authorName := "Repository List Test Author"

	_, err = db.ExecContext(ctx, `
        INSERT INTO authors (id, name)
        VALUES ($1, $2)
    `, authorID, authorName)
	if err != nil {
		t.Fatalf("Failed to create test author: %v", err)
	}

	t.Cleanup(func() {
		for _, id := range articleIDs {
			_, err := db.Exec(
				"DELETE FROM articles_kd7 WHERE id = $1",
				id,
			)
			if err != nil {
				t.Errorf("Failed to clean up article: %v", err)
			}
		}

		_, err := db.Exec(
			"DELETE FROM authors WHERE id = $1",
			authorID,
		)
		if err != nil {
			t.Errorf("Failed to clean up test author: %v", err)
		}
	})

	older, err := repo.Create(ctx, model.CreateArticleRequest{
		AuthorID: authorID,
		Title:    "Older Test Article",
		Body:     "This is the older test article.",
	})
	if err != nil {
		t.Fatalf("Failed to create older article: %v", err)
	}
	articleIDs = append(articleIDs, older.ID)

	newer, err := repo.Create(ctx, model.CreateArticleRequest{
		AuthorID: authorID,
		Title:    "Newer Test Article",
		Body:     "This is the newer test article.",
	})
	if err != nil {
		t.Fatalf("Failed to create newer article: %v", err)
	}
	articleIDs = append(articleIDs, newer.ID)

	_, err = db.Exec(`
        UPDATE articles_kd7
        SET created_at = CASE
			WHEN id = $1 THEN TIMESTAMPTZ '2026-01-01 10:00:00+07'
			WHEN id = $2 THEN TIMESTAMPTZ '2026-01-02 10:00:00+07'
        END
        WHERE id IN ($1, $2)
    `, older.ID, newer.ID)
	if err != nil {
		t.Fatalf("Failed to update test article timestamps: %v", err)
	}

	articles, err := repo.List(ctx, ArticleListParams{
		AuthorName: authorName,
		Limit:      20,
	})
	if err != nil {
		t.Fatalf("Failed to list articles: %v", err)
	}

	olderIndex, newerIndex := -1, -1

	for i, article := range articles {
		if article.ID == older.ID {
			olderIndex = i
		}
		if article.ID == newer.ID {
			newerIndex = i
		}
	}

	if olderIndex == -1 || newerIndex == -1 {
		t.Fatal("Expected test articles to appear in the list")
	}

	if newerIndex >= olderIndex {
		t.Error("Expected newer article to appear before older article")
	}

	t.Logf("Successfully listed %d articles", len(articles))
}

func TestArticleRepositoryListByAuthor(t *testing.T) {
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("Failed to get test file location")
	}

	projectRoot := filepath.Join(filepath.Dir(filename), "../..")
	env, err := godotenv.Read(filepath.Join(projectRoot, ".env"))
	if err != nil {
		t.Fatalf("Failed to read .env file: %v", err)
	}

	cfg := &config.Config{
		AppPort:    env["APP_PORT"],
		DBHost:     env["DB_HOST"],
		DBPort:     env["DB_PORT"],
		DBUser:     env["DB_USER"],
		DBPassword: env["DB_PASSWORD"],
		DBName:     env["DB_NAME"],
		DBSSLMode:  env["DB_SSLMODE"],
	}

	db, err := database.Connect(cfg)
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}

	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("Failed to close database connection: %v", err)
		}
	})

	repo := NewArticleRepository(db)

	var articleIDs []string

	authorIDs := []string{
		"author-test-list-duplicate-001",
		"author-test-list-duplicate-002",
	}

	testAuthorName := "Repository Test Duplicate Author"

	t.Cleanup(func() {
		for _, id := range articleIDs {
			_, err := db.Exec(
				"DELETE FROM articles_kd7 WHERE id = $1",
				id,
			)
			if err != nil {
				t.Errorf("Failed to clean up article: %v", err)
			}
		}

		for _, authorID := range authorIDs {
			_, err := db.Exec(
				"DELETE FROM authors WHERE id = $1",
				authorID,
			)
			if err != nil {
				t.Errorf("Failed to clean up test author: %v", err)
			}
		}
	})

	for _, authorID := range authorIDs {
		_, err := db.Exec(
			"INSERT INTO authors (id, name) VALUES ($1, $2)",
			authorID,
			testAuthorName,
		)
		if err != nil {
			t.Fatalf("Failed to create test author: %v", err)
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	for i, authorID := range authorIDs {
		article, err := repo.Create(ctx, model.CreateArticleRequest{
			AuthorID: authorID,
			Title:    fmt.Sprintf("Duplicate Author Article %d", i+1),
			Body:     "Testing duplicate author names.",
		})
		if err != nil {
			t.Fatalf("Failed to create test article: %v", err)
		}

		articleIDs = append(articleIDs, article.ID)
	}

	articles, err := repo.List(ctx, ArticleListParams{
		AuthorName: testAuthorName,
		Limit:      20,
	})
	if err != nil {
		t.Fatalf("Failed to list articles by author: %v", err)
	}

	if len(articles) != 2 {
		t.Fatalf("Expected 2 articles, got %d", len(articles))
	}

	foundAuthors := make(map[string]bool)

	for _, article := range articles {
		foundAuthors[article.AuthorID] = true
	}

	for _, authorID := range authorIDs {
		if !foundAuthors[authorID] {
			t.Errorf("Expected articles from author %s", authorID)
		}
	}

	t.Logf("Successfully filtered articles from %d authors with the same name", len(foundAuthors))
}

func TestArticleRepositorySearch(t *testing.T) {
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("Failed to get test file location")
	}

	projectRoot := filepath.Join(filepath.Dir(filename), "../..")
	envPath := filepath.Join(projectRoot, ".env")

	env, err := godotenv.Read(envPath)
	if err != nil {
		t.Fatalf("Failed to read .env file: %v", err)
	}

	cfg := &config.Config{
		AppPort:    env["APP_PORT"],
		DBHost:     env["DB_HOST"],
		DBPort:     env["DB_PORT"],
		DBUser:     env["DB_USER"],
		DBPassword: env["DB_PASSWORD"],
		DBName:     env["DB_NAME"],
		DBSSLMode:  env["DB_SSLMODE"],
	}

	db, err := database.Connect(cfg)
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}

	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("Failed to close database connection: %v", err)
		}
	})

	repo := NewArticleRepository(db)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	article, err := repo.Create(ctx, model.CreateArticleRequest{
		AuthorID: "author-test-001",
		Title:    "Multilingual Search Test",
		Body:     "Petani sedang bertani. The team developed software.",
	})
	if err != nil {
		t.Fatalf("Failed to create test article: %v", err)
	}

	t.Cleanup(func() {
		_, err := db.Exec(
			"DELETE FROM articles_kd7 WHERE id = $1",
			article.ID,
		)
		if err != nil {
			t.Errorf("Failed to clean up test article: %v", err)
		}
	})

	// Test Indonesian keyword search.
	indonesianResults, err := repo.List(ctx, ArticleListParams{
		SearchQuery: "pertanian",
		Limit:       20,
	})
	if err != nil {
		t.Fatalf("Failed Indonesian search: %v", err)
	}

	if !containsArticle(indonesianResults, article.ID) {
		t.Error("Expected Indonesian search to find the test article")
	}

	// Test English keyword search.
	englishResults, err := repo.List(ctx, ArticleListParams{
		SearchQuery: "developing",
		Limit:       20,
	})
	if err != nil {
		t.Fatalf("Failed English search: %v", err)
	}

	if !containsArticle(englishResults, article.ID) {
		t.Error("Expected English search to find the test article")
	}

	t.Log("Successfully searched articles using Indonesian and English keywords")
}

func containsArticle(articles []model.Article, id string) bool {
	for _, article := range articles {
		if article.ID == id {
			return true
		}
	}

	return false
}

func TestArticleRepositoryListPagination(t *testing.T) {
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("Failed to get current file path")
	}

	projectRoot := filepath.Dir(filepath.Dir(filepath.Dir(filename)))
	envPath := filepath.Join(projectRoot, ".env")

	env, err := godotenv.Read(envPath)
	if err != nil {
		t.Fatalf("Failed to read .env: %v", err)
	}

	cfg := config.Config{
		DBHost:     env["DB_HOST"],
		DBPort:     env["DB_PORT"],
		DBUser:     env["DB_USER"],
		DBPassword: env["DB_PASSWORD"],
		DBName:     env["DB_NAME"],
		DBSSLMode:  env["DB_SSLMODE"],
	}

	db, err := database.Connect(&cfg)
	if err != nil {
		t.Fatalf("Failed to connect database: %v", err)
	}
	t.Cleanup(func() {
		db.Close()
	})

	repo := NewArticleRepository(db)
	ctx := context.Background()

	authorID := "author-test-pagination-001"
	authorName := "Pagination Test Author"

	_, err = db.ExecContext(ctx, `
        INSERT INTO authors (id, name)
        VALUES ($1, $2)
    `, authorID, authorName)
	if err != nil {
		t.Fatalf("Failed to create test author: %v", err)
	}

	requests := []model.CreateArticleRequest{
		{
			AuthorID: authorID,
			Title:    "Pagination Article A",
			Body:     "Oldest article",
		},
		{
			AuthorID: authorID,
			Title:    "Pagination Article B",
			Body:     "Middle article",
		},
		{
			AuthorID: authorID,
			Title:    "Pagination Article C",
			Body:     "Newest article",
		},
		{
			AuthorID: authorID,
			Title:    "Pagination Article D",
			Body:     "Same timestamp article D",
		},
		{
			AuthorID: authorID,
			Title:    "Pagination Article E",
			Body:     "Same timestamp article E",
		},
	}

	var articleIDs []string

    t.Cleanup(func() {
        for _, id := range articleIDs {
            _, err := db.Exec(
                "DELETE FROM articles_kd7 WHERE id = $1",
                id,
            )
            if err != nil {
                t.Errorf("Failed to clean up article %s: %v", id, err)
            }
        }

        _, err := db.Exec(
            "DELETE FROM authors WHERE id = $1",
            authorID,
        )
        if err != nil {
            t.Errorf("Failed to clean up test author: %v", err)
        }
    })

	for _, req := range requests {
		article, err := repo.Create(ctx, req)
		if err != nil {
			t.Fatalf("Failed to create test article: %v", err)
		}

		articleIDs = append(articleIDs, article.ID)
	}

	timestamps := []time.Time{
		time.Date(2026, 1, 1, 10, 0, 0, 0, time.FixedZone("WIB", 7*60*60)),
		time.Date(2026, 1, 2, 10, 0, 0, 0, time.FixedZone("WIB", 7*60*60)),
		time.Date(2026, 1, 3, 10, 0, 0, 0, time.FixedZone("WIB", 7*60*60)),
		time.Date(2026, 1, 4, 10, 0, 0, 0, time.FixedZone("WIB", 7*60*60)),
		time.Date(2026, 1, 4, 10, 0, 0, 0, time.FixedZone("WIB", 7*60*60)),
	}

	for i, id := range articleIDs {
		_, err := db.ExecContext(
			ctx,
			"UPDATE articles_kd7 SET created_at = $1 WHERE id = $2",
			timestamps[i],
			id,
		)
		if err != nil {
			t.Fatalf("Failed to update article timestamp: %v", err)
		}
	}

	firstPage, err := repo.List(ctx, ArticleListParams{
		AuthorName: authorName,
		Limit:      2,
	})
	if err != nil {
		t.Fatalf("Failed to get first page: %v", err)
	}

	if len(firstPage) != 2 {
		t.Fatalf("Expected 2 articles on first page, got %d", len(firstPage))
	}

	expectedFirstID := articleIDs[3]
	expectedSecondID := articleIDs[4]

	if articleIDs[4] > articleIDs[3] {
		expectedFirstID = articleIDs[4]
		expectedSecondID = articleIDs[3]
	}

	if firstPage[0].ID != expectedFirstID {
		t.Errorf("Unexpected first article: got %s, want %s",
			firstPage[0].ID, expectedFirstID)
	}

	if firstPage[1].ID != expectedSecondID {
		t.Errorf("Unexpected second article: got %s, want %s",
			firstPage[1].ID, expectedSecondID)
	}

	newArticle, err := repo.Create(ctx, model.CreateArticleRequest{
		AuthorID: authorID,
		Title:    "Pagination Article New",
		Body:     "Article inserted after first page was fetched",
	})
	if err != nil {
		t.Fatalf("Failed to create new article: %v", err)
	}

	articleIDs = append(articleIDs, newArticle.ID)

	_, err = db.ExecContext(
		ctx,
		"UPDATE articles_kd7 SET created_at = $1 WHERE id = $2",
		time.Date(2026, 1, 5, 10, 0, 0, 0, time.FixedZone("WIB", 7*60*60)),
		newArticle.ID,
	)
	if err != nil {
		t.Fatalf("Failed to update new article timestamp: %v", err)
	}

	lastArticle := firstPage[len(firstPage)-1]

	secondPage, err := repo.List(ctx, ArticleListParams{
		AuthorName:      authorName,
		Limit:           2,
		CursorCreatedAt: &lastArticle.CreatedAt,
		CursorID:        lastArticle.ID,
	})
	if err != nil {
		t.Fatalf("Failed to get second page: %v", err)
	}

	if len(secondPage) != 2 {
		t.Fatalf("Expected 2 articles on second page, got %d", len(secondPage))
	}

	if secondPage[0].ID != articleIDs[2] {
		t.Errorf("Expected article C first on second page, got %s", secondPage[0].ID)
	}

	if secondPage[1].ID != articleIDs[1] {
		t.Errorf("Expected article B second on second page, got %s", secondPage[1].ID)
	}

	if firstPage[0].ID == secondPage[0].ID ||
		firstPage[1].ID == secondPage[0].ID {
		t.Error("Duplicate article found across pages")
	}
}
