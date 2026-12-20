<p align="center">
  <img src="https://raw.githubusercontent.com/egonelbre/gophers/master/vector/adventure/hiking.svg" width="220" alt="The Go gopher hiking">
</p>

<h1 align="center">Gopher Proxy</h1>

Gopher Proxy is a lightweight HTTP reverse proxy and load balancer written in Go. One listener can serve multiple applications: the request hostname selects a named upstream, and that upstream's balancer picks a healthy backend from its pool. The proxy forwards the request and relays the response to the client.

It supports HTTP and HTTPS listeners, active health checks, and five balancing algorithms. Configuration lives in a YAML file; no database is required.

## Quick start

With **Go 1.27 or later**, create a `config.yaml` in the repository root:

```yaml
proxy:
  address: "127.0.0.1:8080"

routes:
  "127.0.0.1": app

upstreams:
  - name: app
    algorithm: round_robin_weighted
    pool:
      backends:
        - url: "http://127.0.0.1:9001"
          weight: 1
        - url: "http://127.0.0.1:9002"
          weight: 1
```

Start two HTTP services on ports `9001` and `9002`, or replace the backend URLs with services you already have running. Then start the proxy:

```sh
go run ./cmd/proxy
```

Open `http://127.0.0.1:8080` or run `curl http://127.0.0.1:8080`. The `127.0.0.1` route selects `app`, and the equal weights give both healthy backends the same share of requests.

## Configuration

By default, the proxy looks for `config.yaml`, then `config.yml`, in the working directory. Set the `CONFIG_PATH` environment variable to load a different YAML file. Omitted settings keep their defaults; unknown keys are rejected.

### Routes and upstreams

- **`routes`** maps incoming hostnames to upstream names. Use exact hostnames without ports or wildcards. Matching ignores case, a trailing dot, and the port on the incoming request. An unmatched hostname returns **404**; there is no fallback upstream.
- **`upstreams`** defines the named backend pools. Each upstream needs a unique `name` and at least one entry in `pool.backends`. If a route matches but no backend is available, the proxy returns **503**.
- **`pool.backends`** entries require an absolute HTTP or HTTPS `url`. Set a positive `weight` for weighted algorithms; other algorithms ignore it. The optional `id` is a UUID unique within the pool. If omitted, the proxy generates one at startup.

| `algorithm` | How it selects a backend |
| --- | --- |
| `round_robin_weighted` (default) | Cycles smoothly in proportion to configured weights. |
| `round_robin` | Cycles through available backends in pool order. |
| `least_connections_weighted` | Picks the lowest in-flight request count divided by weight; ties use smooth weighted selection. |
| `least_connections` | Picks the fewest in-flight requests; ties favor the first backend in pool order. |
| `random` | Gives each available backend an equal chance. |

### Health checks

Configure probes per upstream under `pool.prober`. Probes use the backend's configured URL, and consecutive successes or failures determine when a backend goes online or offline.

| Setting | Default |
| --- | --- |
| `enabled` | `true` |
| `interval` / `timeout` | `5s` / `2s` |
| `method` | `GET` |
| `expected_statuses` | `{200: {}}` |
| `failure_threshold` / `success_threshold` | `1` / `1` |

Use a YAML map for expected statuses, for example `expected_statuses: {200: {}, 204: {}}`.

### Listener and outbound transport defaults

The `proxy` section controls the client-facing listener. The `transport` section controls outbound connections for forwarded requests; health probes use their own client and timeout.

| Section | Setting | Default |
| --- | --- | --- |
| `proxy` | `address` | `":8080"` |
| `proxy` | `read_timeout` / `read_header_timeout` | `30s` / `5s` |
| `proxy` | `write_timeout` / `idle_timeout` | `0s` (no write deadline) / `120s` |
| `proxy` | `max_header_bytes` / `shutdown_timeout` | `1048576` (1 MiB) / `30s` |
| `transport` | `dial_timeout` / `keep_alive` | `5s` / `30s` |
| `transport` | `tls_handshake_timeout` / `response_header_timeout` | `10s` / `30s` |
| `transport` | `expect_continue_timeout` / `idle_conn_timeout` | `1s` / `90s` |
| `transport` | `max_idle_conns` / `max_idle_conns_per_host` | `100` / `32` |
| `transport` | `max_conns_per_host` | `0` (no limit) |
| `transport` | `force_attempt_http2` | `true` |
| `transport` | `disable_keep_alives` / `disable_compression` | Both `false` |

The listener serves HTTP by default. To serve HTTPS on the same address, set `tls.enabled: true` and provide PEM file paths in `tls.cert_file` and `tls.key_file`. Relative paths are resolved from the working directory. Backend connections use the scheme in each backend URL and are independent of listener TLS.

## Project links

- [Architecture](docs/architecture.md)
- [MIT license](LICENSE)
- Gopher illustration by [Egon Elbre](https://github.com/egonelbre/gophers)
