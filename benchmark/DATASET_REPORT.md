# Dataset Report

## Dataset Overview

The benchmark dataset was seeded into PostgreSQL database `articlesvc`.

| Metric | Actual Count |
|---|---:|
| Total articles | 1,000,005 |
| Total authors | 2,566 |
| Benchmark articles | 1,000,000 |
| Additional test articles | 5 |

## Author Distribution

| Author Group | Authors | Articles |
|---|---:|---:|
| Main author | 1 | 300,000 |
| Medium authors | 10 | 200,000 |
| Other benchmark authors | 50 | 250,000 |
| Long-tail authors | 2,500 | 250,000 |
| Other / test authors | 3 | 5 |
| Authors without articles | 2 | 0 |
| **Total** | **2,566** | **1,000,005** |

## Dataset Characteristics

- The main author owns 300,000 articles, representing 30% of the 1,000,000 benchmark articles.
- 10 medium authors own 20,000 articles each.
- 50 other benchmark authors own 5,000 articles each.
- 2,500 long-tail authors own 100 articles each.
- Two authors share the same name to validate non-unique author-name filtering.
- The benchmark dataset contains mixed Indonesian and English content.
- Five additional articles were created during API and integration testing.

## Verification

The article and author counts were verified directly against PostgreSQL using SQL aggregate queries.

The dataset meets the assessment requirement of at least 1,000,000 articles.