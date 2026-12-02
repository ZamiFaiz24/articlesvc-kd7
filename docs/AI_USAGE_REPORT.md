# AI Usage & Failure Report

## 1. AI Usage

AI tools were used during the development of this assessment for:

- Exploring backend architecture and technical design decisions.
- Discussing PostgreSQL indexing and query optimization.
- Reviewing Go implementation and debugging errors.
- Assisting with test design and documentation.

AI-generated suggestions were treated as recommendations and were validated through code execution, SQL queries, PostgreSQL execution plans, and automated tests.

## 2. Actual AI Failure Case: PostgreSQL Timestamp Type Mismatch

### Context

During repository integration testing, AI assistance was used to develop tests for repository functions.

The testing process started with `Create()` to verify that articles could be successfully inserted into PostgreSQL. After the create test passed, the process continued with `List()` to verify article retrieval and ordering by creation time.

### User Interaction Context

The interaction was conducted incrementally. The initial intention was to add repository integration tests, starting with `Create()` and continuing with `List()`.

The following interaction context is a reconstruction of the development objective, not a verbatim prompt:

> I want to start adding integration tests for the repository functions. Let's begin with the `Create()` function to verify that articles can be successfully stored in the database. After that test passes, continue with the `List()` function to verify article retrieval and ordering by creation time.

### AI-Generated Suggestion

While preparing `TestArticleRepositoryList()`, AI suggested updating test article timestamps using a SQL `CASE` expression:

```sql
UPDATE articles_kd7
SET created_at = CASE
    WHEN id = $1 THEN '2026-01-01 10:00:00+07'
    WHEN id = $2 THEN '2026-01-02 10:00:00+07'
END
WHERE id IN ($1, $2);
```

### Actual Error

When the repository integration tests were executed, PostgreSQL rejected the timestamp update:

```text
ERROR: column "created_at" is of type timestamp with time zone
but expression is of type text (SQLSTATE 42804)
```

The test output showed:

```text
--- PASS: TestArticleRepositoryCreate
--- FAIL: TestArticleRepositoryList
```

### Root Cause

The timestamp string literals in the `CASE` expression were interpreted as `text`, causing a type mismatch with the `created_at` column, which uses `TIMESTAMPTZ`.

### Corrective Action

The timestamp literals were explicitly typed using `TIMESTAMPTZ`:

```sql
UPDATE articles_kd7
SET created_at = CASE
    WHEN id = $1 THEN TIMESTAMPTZ '2026-01-01 10:00:00+07'
    WHEN id = $2 THEN TIMESTAMPTZ '2026-01-02 10:00:00+07'
END
WHERE id IN ($1, $2);
```

### Verification

After applying the correction, the repository integration tests were executed again:

```text
=== RUN   TestArticleRepositoryCreate
--- PASS: TestArticleRepositoryCreate

=== RUN   TestArticleRepositoryList
article_test.go:211: Successfully listed 2 articles
--- PASS: TestArticleRepositoryList

PASS
ok articlesvc-kd7/internal/repository
```

Both repository integration tests passed after the correction.

### Lesson Learned

AI-generated SQL should not be assumed to be correct. PostgreSQL type compatibility must be checked, especially when using expressions such as `CASE` with timestamp values.

The suggested query was tested against the actual PostgreSQL database, the error was identified from the database response, and the statement was corrected using explicit type declarations.

## 3. Validation Approach

Throughout the assessment, AI suggestions were validated using:

- `go test` for Go unit and integration tests.
- PostgreSQL queries and `EXPLAIN (ANALYZE, BUFFERS)` for database behavior.
- Bruno for HTTP API testing.
- k6 for supplementary load testing.

AI was used as a development assistant, not as a substitute for implementation, testing, or technical verification.

### Supporting Evidence

The following evidence supports the reported AI-assisted debugging process.

#### 1. AI-Generated Suggestion

![AI-generated repository test suggestion](evidence/ai-test-suggestion.png)

#### 2. PostgreSQL Type Mismatch Error

The following error was encountered during the repository integration test:

```text
ERROR: column "created_at" is of type timestamp with time zone
but expression is of type text (SQLSTATE 42804)
```

This error was recorded from the actual test execution output.

#### 3. Successful Test Execution

After correcting the timestamp literals to use the `TIMESTAMPTZ` type, the repository integration tests passed:

```text
=== RUN   TestArticleRepositoryCreate
--- PASS: TestArticleRepositoryCreate
=== RUN   TestArticleRepositoryList
--- PASS: TestArticleRepositoryList
PASS
ok articlesvc-kd7/internal/repository
```

The error and successful test outputs are documented as text because separate screenshots were not captured at the time.