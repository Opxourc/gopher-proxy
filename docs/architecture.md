# Gopher Proxy — Architecture

Gopher Proxy is an in-memory HTTP reverse proxy and load balancer. An **upstream** is a named group of backend servers. The upstream's **balancer** decides which eligible server should handle a request, and its **health prober** checks whether those servers are available. The balancer and prober work with the same **backend pool**.

## Package responsibilities

| Package | Responsibility |
| --- | --- |
| [`config`](../internal/config) | Defines the configuration model, loads YAML over defaults, and validates settings. Startup uses these settings to assemble the runtime objects. |
| [`upstream`](../internal/upstream) | Groups a pool, balancer, and prober under an upstream name. The registry stores and looks up those groups in memory. |
| [`gateway`](../internal/gateway) | Represents the direction toward a single HTTP entry point that also manages named upstreams and their lifecycles. It is not shown as the active request handler in the startup wiring. |
| [`proxy`](../internal/proxy) | Handles incoming HTTP requests with a supplied balancer and builds the shared outbound HTTP transport used by backend reverse proxies. |
| [`backend`](../internal/backend) | Represents a target server, its forwarding proxy, and runtime state such as health, weight, and active requests. The pool owns the ordered collection of backend members. |
| [`balancer`](../internal/balancer) | Selects a backend from one pool. It owns selection policy, not HTTP forwarding or health checks. |
| [`health`](../internal/health) | Periodically probes the servers in one pool and updates their availability based on consecutive successes or failures. |

## Startup and request flow

[`cmd/proxy`](../cmd/proxy/main.go) is the composition point: it loads configuration, creates the outbound transport, and assembles each configured upstream from its backends, a pool, a balancer, and a prober. It registers upstreams by name and starts background probing. The gateway is the direction for bringing named upstream management and HTTP handling together; the current handler illustrates selection **within** an upstream, not how an incoming request is mapped **to** one.

```mermaid
flowchart LR
    Client <-->|HTTP| Handler[Proxy handler]
    Handler -->|asks for a backend| Balancer[Balancer]
    Balancer -->|reads members and state| Pool[Backend pool]
    Pool -->|holds| Backend[Backend]
    Handler -->|delegates forwarding| Backend
    Backend <-->|reverse proxy and transport| Server[Target server]
    Prober[Health prober] -->|reads members| Pool
    Prober -->|sends health checks| Server
    Prober -->|updates availability| Backend
```

1. The proxy handler asks its balancer for a backend. Both algorithms skip unhealthy backends and backends with nonpositive weights. If none are eligible, the handler returns `503 Service Unavailable`.
2. The handler increments the selected backend's active-request count, delegates forwarding to its reverse proxy, and decrements the count when forwarding returns. Smooth weighted round robin distributes picks according to weight. Least connections compares active requests divided by weight and uses smooth weighted selection to break ties.
3. Health checks run independently of client requests. The prober reads pool membership and updates the live backend's health flag once a threshold is reached. Certain forwarding failures can also mark a backend unavailable. Future selections see the updated flag without calling the prober directly.

## Summary for agents

- Keep these decisions separate: the entry layer handles HTTP and upstream lookup, the upstream groups runtime components, the balancer picks a server from one pool, and the backend's reverse proxy forwards the request.
- The pool protects membership with a lock. A membership snapshot copies the list, not the backends it points to, so the balancer and prober see the same live backend state. Health and active-request counts are atomic; balancers lock their selection work when using mutable weights.
- Distinguish live objects used to serve traffic from inspection copies. The upstream registry's listing operation clones the balancer together with its pool; those copies do not represent the running prober or live forwarding transport.
- Treat the gateway as the direction for coordinating named upstreams and their lifecycles. Do not infer a host- or path-based routing policy from upstream names alone.
