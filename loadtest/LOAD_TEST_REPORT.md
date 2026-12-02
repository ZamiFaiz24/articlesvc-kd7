# Load Test Report

## Test Environment

- API: Article Service (Go)
- Database: PostgreSQL
- Load testing tool: k6 v2.4.0
- Endpoint: `GET /articles`
- Test environment: Local machine
- Test type: Constant Virtual Users (VUs)

## Test Results

| Metric | 10 VUs | 25 VUs | 50 VUs |
|---|---:|---:|---:|
| Duration | 30s | 60s | 60s |
| Total requests | 4,931 | 8,383 | 10,457 |
| Throughput | 163.76 req/s | 138.64 req/s | 171.37 req/s |
| Average latency | 60 ms | 177.94 ms | 288.02 ms |
| Median latency | 27.61 ms | 54.07 ms | 19.55 ms |
| p90 latency | 168.90 ms | 531.15 ms | 1.24 s |
| p95 latency | 196.82 ms | 615.49 ms | 1.36 s |
| Maximum latency | 407.79 ms | 1.87 s | 4.69 s |
| Failed requests | 0% | 0% | 0% |
| Successful checks | 100% | 100% | 100% |

## Observations

- All three test scenarios completed without failed HTTP requests.
- All response checks passed, including HTTP status 200 and the presence of an array in the `data` field.
- At 50 VUs, the average and tail latency increased compared with the 10 VU test.
- Throughput did not increase consistently with the number of VUs. This indicates that adding concurrent clients does not necessarily improve request throughput in this local test environment.

## Limitations

- The tests were performed locally, with k6, the Go API, and PostgreSQL running on the same machine.
- These results represent a development-machine benchmark, not production capacity.
- No distributed load generators or production-like infrastructure were used.
- The results should be interpreted as supplementary performance observations, not a maximum-capacity measurement.

## Raw Results

Raw k6 JSON outputs are available in `loadtest/results/`:

- `baseline.json` — 10 VUs, 30 seconds.
- `25vus.json` — 25 VUs, 60 seconds.
- `50vus.json` — 50 VUs, 60 seconds.

## Conclusion

The Article Service handled all tested requests successfully under 10, 25, and 50 concurrent virtual users, with no failed HTTP requests or failed response checks.

However, latency increased at higher concurrency, particularly at the 95th percentile. Further testing on dedicated hardware and production-like infrastructure would be required to establish reliable capacity limits.