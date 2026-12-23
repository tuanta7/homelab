# Load Balancer

Shows how nginx spreads traffic across 3 backends under different upstream load-balancing modes. Prometheus records each backend's requests so you can compare the modes.

```
             ┌──────────┐      ┌────────┐ mock-1
 :8080  ───▶ │  nginx   │ ───▶ │upstream│ mock-2
             └────┬─────┘      └────────┘ mock-3 (DELAY=300ms)
                  │ :8081/stub_status
          nginx-exporter ◀── prometheus :9090 ──▶ mock-*/metrics
```

The `ip_hash` mode uses only the first three octets of an IPv4 client address. To get stickiness for each client instead, use `hash $http_x_client_id consistent;` (commented in `nginx/ip-hash.conf`).

## Metrics

Prometheus: <http://localhost:9090>

All targets are listed under _Status → Targets_. Run `make load`, then look at the first query in the _Graph_ tab. Switch modes and run the load again to compare.

| Query                                                                                                   | Shows                                   |
| ------------------------------------------------------------------------------------------------------- | --------------------------------------- |
| `sum by (instance) (rate(mock_http_requests_total[1m]))`                                                | Request split across backends           |
| `mock_http_inflight_requests`                                                                           | Concurrent requests for each backend    |
| `histogram_quantile(0.95, sum by (le, instance) (rate(mock_http_request_duration_seconds_bucket[1m])))` | p95 latency for each backend            |
| `nginx_connections_active`                                                                              | Active client connections on nginx      |
| `rate(nginx_http_requests_total[1m])`                                                                   | Total requests per second through nginx |
