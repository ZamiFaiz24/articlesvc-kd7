CREATE TABLE authors (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL
);

CREATE TABLE articles_kd7 (
    id TEXT PRIMARY KEY,
    author_id TEXT NOT NULL,
    title TEXT NOT NULL,
    body TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_articles_author
        FOREIGN KEY (author_id)
        REFERENCES authors(id)
);