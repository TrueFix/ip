![myip — Your IP. Your infrastructure.](docs/assets/readme-banner.png)

<p align="center">
  A fast, self-hosted IP intelligence API. Local lookups. No per-request upstream calls.
</p>

<p align="center">
  <a href="docs/REFERENCE.md">Documentation</a> ·
  <a href="DEPLOYMENT.md">Deployment</a> ·
  <a href="docs/ENVIRONMENT.md">Configuration</a> ·
  <a href="llms.txt">LLM guide</a>
</p>

## ✨ Small API. Solid foundations.

- **IPv4 + IPv6** — location, network, country, currency and timezone information.
- **Security flags** — Tor exits, iCloud Private Relay and cloud servers, from the operators' own lists.
- **Local-first** — MaxMind + DB-IP, with optional IPinfo enrichment.
- **Verified updates** — SHA-256 inventories, atomic snapshots and SQLite audit history.
- **Built to operate** — Docker, Prometheus, trusted proxies and private metrics.

Built with Go’s standard `net/http` and `http.ServeMux`. No external database server required.

## 🚀 Quick start

Requires Docker and Docker Compose—no source checkout or Go installation.

```bash
mkdir -p myip && cd myip
curl -fsSLo compose.yml https://raw.githubusercontent.com/TrueFix/ip/main/deploy/compose.dbip.yml
docker compose pull
docker compose up -d
curl http://localhost:8080/8.8.8.8
```

The first database download takes a little time; `/healthz` returns `503` until ready.
Localhost itself is not a public IP, so use an explicit IP for local testing.

No credentials or `.env` needed for this DB-IP template. For MaxMind, use the
[easy deployment guide](DEPLOYMENT.md)—its template requires both credentials
before Compose will start.

Source-specific `.env` examples and every setting explained:
[Environment variables](docs/ENVIRONMENT.md).

Both containers use **[mayankfawkes/ip](https://hub.docker.com/r/mayankfawkes/ip)**
(amd64/arm64). Pin a release by editing both Compose image tags; `latest` tracks
stable releases.

### Choose your data

| Source | Authentication | Role |
| --- | --- | --- |
| [DB-IP](deploy/compose.dbip.yml) | None | Standalone location + ASN |
| [MaxMind](deploy/compose.maxmind.yml) | Account ID + license key | Primary location + ASN, with DB-IP fallback |
| Optional IPinfo Lite | Download token, plus MaxMind credentials | Network/domain enrichment |
| [Address lists](docs/REFERENCE.md#address-lists) | None | `security` flags in both modes; turn off with `SECURITY_LISTS=false` |

Locations are approximate. Missing data stays `null`—never guessed.
See the [configuration guide](docs/REFERENCE.md#configuration) for credentials and options.

## 🔌 Endpoints

| Route | Purpose | Port |
| --- | --- | --- |
| `GET /` | Look up the caller | `8080` |
| `GET /<ip>` | Look up any public IPv4 or IPv6 | `8080` |
| `GET /docs` | Documentation website in a browser, JSON otherwise; turn off with `ENABLE_DOCS=false` | `8080` |
| `GET /healthz` | Readiness | `8080` |
| `GET /metrics` | Prometheus metrics | `9090` · private |
| `GET /databases` | File inventory and update status | `9090` · private |

Response links automatically follow the request’s host and scheme. No base URL configuration needed.

## 🛡️ Before going public

Keep port **9090 private**, configure HTTPS and trust only your actual reverse proxy.
There is **no built-in rate limiting**: anyone who can reach the API can send unlimited
requests. Limit traffic at your reverse proxy; the [Nginx example](deploy/nginx.conf) shows how.

Keep `.env`, tokens and downloaded data out of Git. Data defaults to `./data` locally and `/data` in Docker.

Follow the [production checklist](deploy/PRODUCTION.md) before exposing the service.

## ⚡ Benchmarks

Warm local lookups on **AMD Ryzen 7 5800XT, Linux amd64, Go 1.27.5**
(2026-12-28), using a downloaded MaxMind + DB-IP + IPinfo snapshot with address
lists and the normal lookup path. Median of three runs per IP: 10,000 lookups after 1,000 warm-ups.

| IP / sample | p50 | p95 | p99 |
| --- | ---: | ---: | ---: |
| `8.8.8.8` | 6.80 µs | 9.19 µs | 14.45 µs |
| `1.1.1.1` | 7.11 µs | 8.69 µs | 13.02 µs |
| IPv6 Airtel sample | 6.07 µs | 7.61 µs | 10.07 µs |

Precomputed country/flag metadata and a bounded timezone cache reduced a separate
warm mixed-enrichment benchmark from **13.49 µs to 0.58 µs/op** (6,293 → 214 B/op).
That improvement is enrichment-only, not a 23× speedup for the entire API. With
currency and local time added since, it takes 0.88 µs/op (310 B/op).

These exclude HTTP/JSON, network, startup and downloads; they are **not HTTP
throughput or production latency guarantees**. See [reproduction commands](TESTING.md#benchmarking).

## 🛠️ Development

Requires the Go version in `go.mod` and Python 3.

```bash
make hooks
make check
make audit
```

The documentation website in `site/` is built into the API and served at `/docs`.
Run `make site` (Node.js 22.12 or newer) before building or running the API from source;
without it `/docs` returns JSON only. `make site-dev` serves it with live reload.

See [testing](TESTING.md), [contributing](CONTRIBUTING.md) and the [API reference](docs/REFERENCE.md).

Prefer binaries? [GitHub Releases](https://github.com/TrueFix/ip/releases) provide
raw API executables and SHA-256 checksums—no archives or helper executables.

| OS | Targets |
| --- | --- |
| Linux | 15 variants, including x86, ARM, MIPS, PowerPC, RISC-V, LoongArch and s390x |
| macOS | Intel and Apple Silicon |
| Windows | x86, x64 and ARM64 (`.exe`) |

Static Linux builds work across compatible distros without glibc/musl-specific
packages. See the [full target list](scripts/release-targets.txt). Raw binaries
need provisioned databases; Docker remains easiest for automatic updates.

---

[MIT license](LICENSE) · [Data licenses & attribution](THIRD_PARTY.md) · [Security](SECURITY.md)
