# Benchmark Environment

## Hardware

| Component | Specification |
|---|---|
| Laptop | Lenovo IdeaPad 3 14ITL6 |
| Processor | Intel Core i3-1115G4 @ 3.00 GHz |
| Physical Cores | 2 |
| Logical Processors | 4 |
| Installed RAM | 8 GB |
| Detected Usable RAM | 7.79 GB |
| Storage | 512 GB NVMe SSD |

## Software

| Component | Version / Configuration |
|---|---|
| Operating System | Windows 10 Home Single Language, 64-bit |
| Go | 1.27.4 |
| PostgreSQL | 16 |
| k6 | 2.4.0 |
| API | Go Article Service |
| Database | `articlesvc` |

## Benchmark Notes

- PostgreSQL, the Go API, and k6 were executed locally.
- Query execution plans were collected using PostgreSQL `EXPLAIN (ANALYZE, BUFFERS)`.
- Load testing was performed against `http://localhost:8080/articles`.
- Hardware and local execution conditions should be considered when interpreting benchmark results.
- These results are intended for assessment and development evaluation, not as production capacity guarantees.