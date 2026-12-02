# Article Service

Build ID: kd7

A RESTful Article Service built with Go and PostgreSQL, designed to support article creation, listing, author filtering, multilingual keyword search, and cursor-based pagination.

## Project Status

The core API implementation, database integration, automated tests, benchmark dataset, query plan analysis, and supplementary load testing have been completed.

The project uses PostgreSQL as its primary database and standard SQL queries through Go's database driver without an ORM.

## Features

- Create articles with author validation.
- List articles in descending order by creation time.
- Filter articles by author name, including multiple authors with identical names.
- Search article titles and bodies using Indonesian and English full-text search.
- Cursor-based pagination using `created_at` and `id` for stable ordering.
- Request validation and appropriate HTTP status codes.
- Basic health check endpoint.

## API Endpoints

| Method | Endpoint | Description |
|---|---|---|
| POST | `/articles` | Create a new article |
| GET | `/articles` | List articles |
| GET | `/health` | Check API health |

### Article Listing Parameters

| Parameter | Description |
|---|---|
| `query` | Search article title and body |
| `author` | Filter articles by author name |
| `limit` | Number of articles per page (1–100) |
| `cursor` | Cursor for retrieving the next page |

## Technology Stack

- Go
- PostgreSQL
- pgx (PostgreSQL driver)
- SQL (without ORM)
- REST API / JSON
- k6 (supplementary load testing)

## Database Design

The application uses two primary tables:

- `authors`: stores author information.
- `articles_kd7`: stores article information and references its author.

Database migrations are available in the `migration/` directory.

## Setup and Installation

### Prerequisites

- Go
- PostgreSQL
- Git

### 1. Clone the repository

```bash
git clone https://github.com/ZamiFaiz24/articlesvc-kd7.git
cd articlesvc-kd7
```

### 2. Create the database

Create a PostgreSQL database named `articlesvc`.

### 3. Configure environment variables

Create a `.env` file in the project root:

```env
APP_PORT=8080
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=articlesvc
DB_SSLMODE=disable
```

Replace `DB_USER` and `DB_PASSWORD` with your local PostgreSQL credentials.

### 4. Run database migrations

Execute the migration files in order:

```bash
psql -U postgres -d articlesvc -f migration/001_create_initial_schema.sql
psql -U postgres -d articlesvc -f migration/002_create_article_search_index.sql
```

### 5. Run the application

```bash
go run ./cmd/api
```

The API will be available at:

```text
http://localhost:8080
```

## Testing

Run all automated tests:

```bash
go test -count=1 ./...
```

The project includes unit tests and database integration tests for its core functionality.

## Benchmark and Performance Evaluation

The assessment includes a benchmark dataset containing 1,000,000 benchmark articles, with additional test records.

The dataset includes:
- A main author representing approximately 30% of benchmark articles.
- Medium-volume and long-tail authors.
- Multiple authors sharing the same name.
- Mixed Indonesian and English article content.

Query execution plans and benchmark details are documented in:

- [Dataset Report](benchmark/DATASET_REPORT.md)
- [Unfiltered List Query Plan](benchmark/query-plans/01-unfiltered-list.txt)
- [Large Author Query Plan](benchmark/query-plans/02-large-author.txt)
- [Long-tail Author Query Plan](benchmark/query-plans/03-long-tail-author.txt)
- [Keyword Search Query Plan](benchmark/query-plans/04-keyword-search.txt)

Supplementary load testing was performed using k6 with 10, 25, and 50 virtual users.

See [Load Test Report](loadtest/LOAD_TEST_REPORT.md) for the results and analysis.

## Benchmark Environment

Details about the benchmark environment, including hardware and software specifications, are available in [Benchmark Environment](benchmark/ENVIRONMENT.md).

## Documentation

- [Technical Design Decisions](docs/TECHNICAL_DESIGN_DECISIONS.md)
- [AI Usage and Failure Report](docs/AI_USAGE_REPORT.md)
- [Benchmark Dataset Report](benchmark/DATASET_REPORT.md)
- [Load Test Report](loadtest/LOAD_TEST_REPORT.md)

## Source Brief

PDF parsed directly.

## AI Usage

AI tools were used during the assessment for technical discussion, architecture exploration, implementation guidance, debugging, test design, and documentation.

An actual AI-assisted failure case and its corrective action are documented in [AI Usage Report](docs/AI_USAGE_REPORT.md).

### Assessment Requirements and Technical Questions

The following questions were discussed during development:

1. **Database selection:** Should the service use PostgreSQL or an external search engine?  
   **Decision:** PostgreSQL was selected as the primary database without an external search engine.

2. **Author filtering:** How should articles be filtered when multiple authors share the same name?  
   **Decision:** Retrieve all matching author IDs rather than selecting only one author.

3. **Multilingual search:** How should Indonesian and English article content be searched?  
   **Decision:** Use PostgreSQL full-text search with Indonesian and English configurations.

4. **Pagination:** Should the API use OFFSET or cursor-based pagination?  
   **Decision:** Use keyset pagination with `created_at` and `id` as stable ordering keys.

5. **Search indexing:** Which indexing strategy should support keyword search?  
   **Decision:** Use a GIN index for full-text search and evaluate query planner behavior through actual execution plans.

6. **Testing strategy:** How should API and database behavior be verified?  
   **Decision:** Implement unit and integration tests, inspect real query plans, and perform supplementary k6 load testing.

### Assessment-Specific Naming Requirements

The following naming requirements were applied:

- Go module: `articlesvc-kd7`
- Main article table: `articles_kd7`
- README Build ID: `kd7`