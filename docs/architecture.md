# Gopher Proxy — Architecture

Gopher Proxy is an in-memory HTTP reverse proxy and load balancer. An **upstream** is a named group of backend servers. The upstream's **balancer** decides which eligible server should handle a request, and its **health prober** checks whether those servers are available. The balancer and prober work with the same **backend pool**.

## Package responsibilities

| Package | Responsibility |
| --- | --- |
| [`config`](../internal/config) | Defines the configuration model, loads YAML over defaults, and validates settings. Startup uses these settings to assemble the runtime objects. |
| [`upstream`](../internal/upstream) | Groups the pool, balancer, and prober. Owns probe startup and cancellation, and produces inspection snapshots. |
| [`gateway`](../internal/gateway) | Serves as the listener's single HTTP handler. It matches the request hostname to a configured route and looks up the live upstream. |
| [`proxy`](../internal/proxy) | Serves HTTP, selects a backend through the supplied balancer, and forwards through a shared reverse proxy and transport. |
| [`backend`](../internal/backend) | Holds each target URL and runtime state such as health, weight, and active requests. The pool owns the ordered collection of backend members. |
| [`balancer`](../internal/balancer) | Selects a backend from one pool. It owns selection policy, not HTTP forwarding or health checks. |
| [`health`](../internal/health) | Periodically probes the servers in one pool and updates their availability based on consecutive successes or failures. |

## Startup and request flow

[`cmd/proxy`](../cmd/proxy/main.go) loads configuration, creates the outbound transport, and registers each upstream's pool, balancer, and prober with the gateway. Registering an upstream starts its prober if enabled. The top-level `routes` map associates each incoming hostname with a named upstream. Hostnames match exactly apart from case, a trailing dot, and the request port. The gateway does not match paths or fall back to the first upstream.

The listener applies the `proxy` timeouts and header limit. On interrupt or termination it stops accepting new connections and waits up to `proxy.shutdown_timeout` for active HTTP requests to finish. A timeout of zero gives requests no grace period. The `transport` settings apply to forwarded requests; health probes use their own client and timeout.

Each backend can specify an optional UUID in `id`, unique within its pool. When omitted, the proxy generates one at startup.

The listener serves HTTP by default. To serve HTTPS on the same configured address, set `tls.enabled: true` and supply PEM files in `tls.cert_file` and `tls.key_file`. Relative paths are resolved from the process's working directory. If the certificate or key cannot be loaded, startup fails rather than falling back to HTTP. This setting does not change how the proxy connects to backends.

```mermaid
flowchart LR
    Client <-->|HTTP or HTTPS| Gateway[Gateway]
    Gateway -->|matches hostname and supplies balancer| Handler[Proxy handler]
    Handler -->|asks for a backend| Balancer[Balancer]
    Balancer -->|reads members and state| Pool[Backend pool]
    Pool -->|holds| Backend[Backend]
    Handler -->|forwards to the selected URL| ReverseProxy[Shared reverse proxy]
    ReverseProxy <-->|HTTP transport| Server[Target server]
    Prober[Health prober] -->|reads members| Pool
    Prober -->|sends health checks| Server
    Prober -->|updates availability| Backend
```

1. The gateway matches the request host to a route. An unmatched host returns `404 Not Found`. The proxy handler asks the matched upstream's balancer for a backend. All algorithms skip offline backends. Weighted algorithms also skip backends with nonpositive weights. If the matched upstream is missing or no backend is eligible, the handler returns `503 Service Unavailable`.
2. The handler increments the selected backend's active-request count, forwards to its URL through the shared reverse proxy, and decrements the count when forwarding returns.
3. Health checks run independently of client requests. The prober reads pool membership and sets the live backend online or offline once a threshold is reached. Certain forwarding failures can also mark a backend offline. Future selections read the updated state without calling the prober directly.

## Balancing algorithms

Set `algorithm` on each upstream:

| Value | Selection |
| --- | --- |
| `round_robin` | Cycles through online backends in pool order. |
| `round_robin_weighted` (default) | Smooth weighted round robin. |
| `least_connections` | Fewest active requests; ties favor the first backend in pool order. |
| `least_connections_weighted` | Lowest active requests divided by weight, with smooth weighted selection for ties. |
| `random` | Gives every online backend the same chance on each pick. |

Only the weighted algorithms require a positive backend `weight` in configuration. The other three ignore it.

If you explicitly configured `round_robin` or `least_connections` when those names referred to the weighted modes, add the `_weighted` suffix to keep that behavior.

## Summary for agents

- Keep these decisions separate: the gateway maps hostnames to named upstreams, the upstream groups runtime components, the balancer picks a server from one pool, and the proxy package handles HTTP forwarding.
- The pool protects membership with a lock. A membership snapshot copies the list, not the backends it points to, so the balancer and prober see the same live backend state. Each backend protects its availability with a mutex and uses atomic operations for its in-flight request count and balancing score. Balancers with a mutable score or cursor lock across selection and cloning. Configured weights do not change once the backends are shared.
- Distinguish live objects used to serve traffic from inspection copies. The gateway's management lookup and listing operations return upstream snapshots, which clone the balancer and its pool without sharing the running prober. The forwarding handler looks up the live balancer instead.
- The gateway normalizes names. Removing an upstream cancels health probes, not in-flight proxied requests. Do not infer a host- or path-based routing policy from upstream names alone.
