The internal component handles receiving requests from the upstream connection and then routing to the internal downstream location based on the setup of the upstream consumer.

| Directory | Responsibility |
|---|---|
| `api/` | HTTP server, handlers, routes |
| `transaction/` | Transaction processing and validation |
| `upstream/` | Simulated external APIs and dependencies |
| `gateway/` | Request routing, rate limiting, proxying |
| `resilience/` | Retries, timeouts, circuit breakers |
| `observability/` | Metrics, logging, tracing |