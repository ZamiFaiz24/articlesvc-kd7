CREATE INDEX idx_articles_kd7_search
ON articles_kd7
USING GIN (
    (
        to_tsvector(
            'indonesian'::regconfig,
            title || ' ' || body
        )
        ||
        to_tsvector(
            'english'::regconfig,
            title || ' ' || body
        )
    )
);