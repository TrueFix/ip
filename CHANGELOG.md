# Changelog

## v2.0.1 — 2026-12-28

- Update SQLite, used for update history, to modernc.org/sqlite v1.64.0, flock to v0.13.2 and golang.org/x/text to v0.45.0.
- Update the runtime image to Alpine 3.25 and build the documentation website with Node.js 26.
- Upgrade the pinned Go setup and Docker login Actions.

## v2.0.0 — 2026-12-28

- **Breaking:** remove built-in rate limiting, its `RATELIMIT_ENABLE` and `RATE_LIMIT_*` settings (now ignored) and the `myip_rate_limit_*` metrics. Limit public traffic at your reverse proxy.
- Build with Go 1.27.5, which fixes known vulnerabilities in Go's standard library, and require it for builds from source.
- Fetch new databases from the enabled sources each time a native `myip` starts, in the background. Set `UPDATE_ON_START=false` to turn it off; the Docker image does, because its updater container already fetches on start.
- Read `.env` from the current directory in the native `myip`, `updater` and `bench` commands. Exported variables take priority.
- Download MaxMind databases without the separate `geoipupdate` program, and say whether a failure was caused by credentials, permissions, the daily limit or the network. Only the legacy `GEOIPUPDATE_CONFIG_FILE` still needs the program.
- Use only the matching `CHANGELOG.md` version section for GitHub release notes, including reruns.
- Use the previous DB-IP release until the current month's is published, and keep the last verified DB-IP/IPinfo files, retrying hourly, when their updates fail, stall or are invalid in MaxMind mode.
- Stop reporting an integrity failure when the updater removes a superseded snapshot before the API has loaded its replacement.
- Report why update auditing failed and document how to recover lost audit history.
- Serve a documentation website at `/docs` in browsers, with a live lookup, tested examples, a field reference and a page naming the source of every security flag. Other clients still receive JSON, which links to the same sources under `security_lists`. Set `ENABLE_DOCS=false` to turn `/docs` off.
- Indent JSON responses with four spaces and stop escaping `&`, `<` and `>`, so they are readable without a formatter.
- Correct calling codes for Vatican City, Western Sahara and Saint Helena.
- Add `security.tor`, `security.relay` and `security.hosting` to lookups, from address lists that the Tor Project, Apple and seven cloud companies publish. Updates now download these lists; set `SECURITY_LISTS=false` to contact none of those sites. v1.0.0 and older cannot read snapshots that contain lists, so follow the [rollback steps](https://github.com/TrueFix/ip/blob/v2.0.0/deploy/PRODUCTION.md#updates-and-rollback) before downgrading.
- Add `accuracy_radius`, `registered_country`, `registered_country_code`, `currency`, `connection.network` and `timezone.current_time` to lookups.
- Fill in missing timezones offline from the city's coordinates, and recognize common English region names for `region_code`. Over 128,000 routed IPv4 addresses in MaxMind mode, missing timezones fell from 36% to 0% and missing region codes from 15% to 2%.
- Add a stable `code`, such as `invalid_ip` or `reserved_ip`, to JSON errors.
- Read only English place names from the databases, so lookups stay about as fast as in v1.0.0 despite the new fields.

## v1.0.0 — 2026-11-04

- Fix loaded-snapshot integrity checks during failed replacement publications and reopen readers after atomic repair.
- Normalize IPv4-mapped trusted-proxy CIDRs and consistently hide private status routes on the public listener.
- Restrict download redirects to HTTPS and approved hosts, suppress credential-bearing referrers, and reclaim definitely unpublished snapshots after late failures.
- Precompute country/flag metadata and cache timezone locations with bounded storage while preserving current DST calculations.
- Gate publishing on tests, dependency audits and production-container smoke checks; verify main/manual runs without publishing.
- Prevent older stable releases from downgrading Docker `latest`; add command lifecycle and failure-path tests.
- Consolidate operational documentation, remove historical session notes, and add one root `llms.txt` guide.
- Publish measured lookup/enrichment benchmarks with reproduction details, and validate documentation links in tests.

## v0.1.4 — 2026-11-04

- Add `RATELIMIT_ENABLE` (default `true`) to disable all built-in limiting with `false`.
- Present configuration in source-specific tables with explicit authentication requirements and local ISP examples.
- Remove Docker-only environment overrides; configure image tags, ports and mounts directly in Compose.
- Interpret `RATE_LIMIT_RPM=0` as zero allowed requests; only `RATELIMIT_ENABLE=false` disables limiting.
- Separate source-specific environment examples and document every runtime/Compose setting.
- Reduce the root environment example to credential-free DB-IP with optional overrides commented out.
- Add a short deployment guide and standalone DB-IP/MaxMind Compose templates.
- Require both MaxMind credentials at Compose validation time for the hybrid template.
- Remove the redundant minimal Compose file.
- Allow switching database providers without comparing their independent build dates.

## v0.1.3 — 2026-11-04

- Expand raw API releases to 20 OS/CPU targets across Linux, macOS and Windows.
- Generate release uploads from the checksum manifest so every built target is included.

## v0.1.2 — 2026-11-04

- Publish standalone API binaries instead of release archives and bundled helpers.

## v0.1.1 — 2026-11-04

- Update the MaxMind database reader to v1.13.1 and flock to v0.13.1.
- Update the runtime image to Alpine 3.24.
- Upgrade the pinned checkout, QEMU, Buildx, Docker login and build/push Actions.
- Keep `latest` as the default Compose image tag for both services.

## v0.1.0 — 2026-11-04

Initial release.

- Local IPv4/IPv6 lookups with MaxMind, DB-IP fallback and optional IPinfo.
- SQLite update audits, checksummed snapshots and conditional downloads.
- Trusted-proxy handling, RPM/RPS limits and private Prometheus metrics.
- One Docker Hub image for the API and updater.
- Static Linux releases for amd64, arm64, ARMv7, 386 and RISC-V 64.
- Automatic Docker Hub and GitHub Release publishing on version tags.
