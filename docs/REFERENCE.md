# API reference

myip serves IP information from local MMDB databases. API requests never call
provider services. The updater downloads and publishes snapshots;
embedded SQLite stores update audits, not visitor lookups.

- [Install with Docker](../DEPLOYMENT.md)
- [Environment variables by source and purpose](ENVIRONMENT.md)
- [Production and releases](../deploy/PRODUCTION.md)
- [Testing and benchmarks](../TESTING.md)

## Endpoints

| Endpoint | Listener | Purpose |
| --- | --- | --- |
| `GET /` | Public `8080` | Look up the caller's public IP |
| `GET /<ip>` | Public `8080` | Look up a public IPv4 or IPv6 address |
| `GET /healthz` | Public `8080` | Readiness; `503` until usable databases are loaded |
| `GET /docs` | Public `8080` | Documentation website in a browser; JSON with build information, attribution and the source of each address list for other clients. Turn off with `ENABLE_DOCS=false` |
| `GET /flags/in.svg` | Public `8080` | Country flag; lowercase ISO alpha-2 code |
| `GET /country-data.json` | Public `8080` | Bundled country metadata with ODbL access |
| `GET /metrics` | Private `9090` | Prometheus metrics |
| `GET /databases` | Private `9090` | Snapshot inventory, integrity and update status |

`HEAD` and CORS preflight are supported. Monitoring paths return `404` on the
public listener. Port 9090 has **no authentication**; keep it private. There is
no other HTML page. For localhost testing use `/8.8.8.8`; `/` rejects private caller IPs.

## MaxMind (default provider)

| Mode | Authentication | Data selection |
| --- | --- | --- |
| `GEOIP_PROVIDER=dbip` | None | DB-IP City + ASN only |
| `GEOIP_PROVIDER=maxmind` | Account ID + license key, updater only | MaxMind primary + DB-IP fallback |
| Optional IPinfo in MaxMind mode | IPinfo token, updater only | Network/domain enrichment; optional ISP approximation |

The application/root Compose defaults to MaxMind; the root `.env.example` selects
DB-IP for credential-free setup. Provider-specific templates fix their own mode.
Unknown providers are rejected. The API needs no download credentials.

### Selection rules

- A populated MaxMind city wins. Otherwise DB-IP may supply the **whole**
  location record, including coordinates, region and country. Country-only
  fallback is also possible when the primary city and country are missing;
  a populated primary city never triggers country field stitching. Missing ASN
  data can independently fall back to DB-IP.
- A primary timezone is preserved across fallback only when countries agree and
  pinned IANA metadata identifies it as that country's sole timezone. Country
  alone never generates a new timezone.
- A timezone still missing is looked up offline from the coordinates, using
  boundaries based on OpenStreetMap. This needs a city: without one, coordinates
  are only the middle of a country or region. Positions at sea stay `null`.
- `accuracy_radius` and `registered_country` come from MaxMind only. The radius
  is `null` when DB-IP supplies the location.
- IPinfo enrichment requires matching ASNs, or an otherwise missing ASN.
  Existing organization names are preserved. Invalid domains remain `null`.
- `ISP_FROM_ASN=true` uses IPinfo's operator name for ISP. It makes no external
  request and does not establish the subscriber's retail ISP.
- DB-IP mode does not load MaxMind/IPinfo, even when old files remain on disk.

### Address lists

The `security` fields say whether an address is on a list that its operator
publishes. The updater downloads the lists; lookups stay local. Both modes use
them, and they need no credentials.

| Field | List | Source | Addresses |
| --- | --- | --- | --- |
| `tor` | Tor exits | <https://check.torproject.org/torbulkexitlist> | IPv4 |
| `relay` | iCloud Private Relay exits | <https://mask-api.icloud.com/egress-ip-ranges.csv> | IPv4, IPv6 |
| `hosting` | AWS | <https://ip-ranges.amazonaws.com/ip-ranges.json> | IPv4, IPv6 |
| `hosting` | Azure | <https://www.microsoft.com/en-us/download/details.aspx?id=56519> | IPv4, IPv6 |
| `hosting` | DigitalOcean | <https://www.digitalocean.com/geo/google.csv> | IPv4, IPv6 |
| `hosting` | Google Cloud | <https://www.gstatic.com/ipranges/cloud.json> | IPv4, IPv6 |
| `hosting` | Linode | <https://geoip.linode.com/> | IPv4, IPv6 |
| `hosting` | Oracle Cloud | <https://docs.oracle.com/en-us/iaas/tools/public_ip_ranges.json> | IPv4, IPv6 |
| `hosting` | Vultr | <https://geofeed.constant.com/> | IPv4, IPv6 |

Azure's page links to a new file on `download.microsoft.com` every week, so the
updater contacts that host too. `GET /docs` returns the same links under
`security_lists`, and the website describes each list at `/docs/security`.

- `true` means the address was on a list at the last update.
- `false` means it was on none of the loaded lists. **It is not an all-clear:**
  most VPNs, proxies and hosting companies publish no list, and Tor exits change
  between updates. Do not use these fields as your only access control.
- `null` means no loaded list covers the address. Tor's list has IPv4 addresses
  only, so `tor` is always `null` for IPv6.

A list that cannot be downloaded, is incomplete or contains implausibly large
blocks is never used. Its published copy stays in place; without one, the list is
left out until the next update. Neither fails the update or delays it by more
than three minutes. Set `SECURITY_LISTS=false` to turn all lists off.

### Changing provider

Changing provider requires recreating **both** containers. The API remains
unready until a snapshot for the selected mode is published. Hybrid attribution
credits MaxMind and DB-IP; IPinfo is credited when its data contributes, and
OpenStreetMap when the timezone was found from the coordinates.

### Mounted secrets

Root Compose mounts host `./secrets` at `/run/secrets` in the updater only:

```dotenv
GEOIP_PROVIDER=maxmind
MAXMIND_ACCOUNT_ID_FILE=/run/secrets/maxmind_account_id
MAXMIND_LICENSE_KEY_FILE=/run/secrets/maxmind_license_key
```

Each file contains one value; a trailing newline is allowed. Use the value or
its `_FILE` alternative, never both. The legacy `GEOIPUPDATE_CONFIG_FILE` cannot
be combined with MaxMind credential settings. Restrict host access while allowing
container UID/GID 65532 to traverse/read the files:

```sh
sudo chown 65532:65532 secrets secrets/maxmind_account_id secrets/maxmind_license_key
sudo chmod 0700 secrets
sudo chmod 0400 secrets/maxmind_account_id secrets/maxmind_license_key
```

Simple source-specific templates use environment credentials, not mounted files.
Native binaries need actual host file paths. Never share or commit real credentials.

## Response contract

Example shape; provider records and populated fields vary:

```json
{
  "ip": "8.8.8.8",
  "success": true,
  "type": "IPv4",
  "continent": "North America",
  "continent_code": "NA",
  "country": "United States",
  "country_code": "US",
  "region": "California",
  "region_code": "CA",
  "city": "Mountain View",
  "latitude": 37.422,
  "longitude": -122.085,
  "accuracy_radius": null,
  "is_eu": false,
  "calling_code": "1",
  "capital": "Washington D.C.",
  "borders": "CA,MX",
  "currency": {
    "code": "USD",
    "name": "United States dollar",
    "symbol": "$"
  },
  "flag": {
    "img": "https://ip.example.com/flags/us.svg",
    "emoji": "🇺🇸",
    "emoji_unicode": "U+1F1FA U+1F1F8"
  },
  "registered_country": "United States",
  "registered_country_code": "US",
  "connection": {
    "asn": 15169,
    "network": "8.8.8.0/24",
    "org": "Google LLC",
    "isp": null,
    "domain": null
  },
  "timezone": {
    "id": "America/Los_Angeles",
    "abbr": "PDT",
    "is_dst": true,
    "offset": -25200,
    "utc": "-07:00",
    "current_time": "2026-07-01T06:30:00-07:00"
  },
  "security": {
    "tor": false,
    "relay": false,
    "hosting": false
  },
  "readme": "https://ip.example.com/docs"
}
```

| Field group | Meaning / limitations |
| --- | --- |
| Location | Provider estimates, not GPS. `accuracy_radius` is in kilometers. |
| Region code | Provider value, or an unambiguous country-scoped first-level subdivision match, including common English names such as Bavaria. Unmatched names stay `null`. |
| Country metadata | Bundled capital, calling code, land borders, main currency, EU membership and flags. Calling codes are strings without `+`. |
| Registered country | Where the address block is registered. It is never substituted for the actual location. |
| Connection | `network` is the matching block in the database that supplied the ASN. ASN owner is not necessarily the retail ISP. |
| Timezone | Provider timezone ID, or one found from the coordinates; offset, abbreviation, DST and `current_time` calculated at request time from embedded IANA data. |
| Security | Whether the address is on a published [address list](#address-lists). No VPN, proxy or residential classification is implemented. |

Missing values are `null`; a known country with no land borders has `"borders": ""`.
Postal codes are intentionally omitted. `success: true` means a record was
found, not that every field is populated. Anycast/VPN/mobile location may
represent an exit or provider estimate, not the user.

Errors use `{"success":false,"code":"...","message":"..."}`. Codes are stable;
messages are for people and can change.

| Status | Code | Meaning |
| --- | --- | --- |
| `400` | `invalid_ip` | Not an IPv4 or IPv6 address |
| `400` | `reserved_ip` | Non-public or reserved address |
| `400` | `invalid_client_ip` | Unusable client-IP header from a trusted proxy |
| `400` | `invalid_origin` | Invalid host or forwarded origin, or a host not in `ALLOWED_HOSTS` |
| `404` | `ip_not_found` | No record for the address |
| `404` | `not_found` | Unknown endpoint or unavailable flag |
| `405` | `method_not_allowed` | Unsupported method |
| `500` | `internal_error` | Unexpected lookup failure |
| `503` | `unavailable` | Required databases unavailable or loaded-file integrity failed |

## Proxy trust and production exposure

By default no forwarding headers are trusted. Configure the actual ingress peer
CIDRs, not all private networks or a trust-all range:

```dotenv
TRUSTED_PROXIES=172.30.0.2/32
PROXY_HEADER=X-Forwarded-For
ALLOWED_HOSTS=ip.example.com
```

Choose one client-IP header: `X-Forwarded-For`, `X-Real-IP` or `CF-Connecting-IP`.
For XFF, the rightmost untrusted address is selected. Your ingress must overwrite
or sanitize client-supplied forwarding headers. See [Nginx example](../deploy/nginx.conf).

For Cloudflare → Nginx → API, Nginx must validate Cloudflare's source and forward
the sanitized client IP; the API trusts Nginx, not arbitrary incoming Cloudflare
headers. Restrict direct origin ingress and use Full (strict) TLS as appropriate.
Maintain current [Cloudflare ranges](https://www.cloudflare.com/ips/); the app
does not fetch or embed a potentially stale list. Docker's actual peer may be
the bridge gateway; isolate any containers able to impersonate a trusted proxy.

### Automatic response URLs

Flag/docs links follow the request host, port and scheme. No `BASE_URL` or
`DOCS_URL` is needed; those old settings are ignored. A trusted proxy may supply
single sanitized `X-Forwarded-Host` and `X-Forwarded-Proto` values; untrusted peers
cannot override origin. Multiple/comma-separated origin values are rejected.

`ALLOWED_HOSTS` optionally restricts exact `host[:port]` values. It is not a forced
base URL or authentication. Ingress must sanitize origin headers as well as
client-IP headers. API responses use `Cache-Control: no-store`; configure CDN
cache bypass. Bundled flag SVGs receive public cache headers.

## Configuration

[ENVIRONMENT.md](ENVIRONMENT.md) is the authoritative variable reference. It
groups source credentials, shared storage, proxy settings and
listeners in separate tables, with defaults and Compose forwarding support.

There is no built-in rate limiting. Limit traffic at your ingress if the API is public.

## Updates, readiness and recovery

One updater writes each volume under an OS-backed lock. It downloads into staging,
validates MMDB types/integrity, computes SHA-256 inventories, flushes files, and
publishes a versioned directory by atomically replacing `current.json`.
Build dates are checked for rollback within the same provider/edition, not
between different providers. APIs poll for new snapshots every 30 seconds.

DB-IP, IPinfo and address lists use conditional HTTP requests when validators are
available. A `304` reuses only checksum-verified cached bytes. Missing/corrupt
cache or absent validators forces a download. MaxMind databases are downloaded only when the
published checksum differs, and are verified against it. Failed updates preserve the previous published snapshot.

DB-IP releases are monthly. Until the current month's file is published, the
updater uses the previous month's. In MaxMind mode, a DB-IP or IPinfo file that
cannot be downloaded within seven minutes, fails validation or is older than the
published one is replaced by the last published, checksum-verified copy so
MaxMind updates continue. The updater logs a warning, records the file as
`reused` and retries after an hour. Its `checked_at` stays unchanged, so
`MyIPSourceNotChecked` still fires if the problem persists. Without a published
copy to keep, the update fails.

[Address lists](#address-lists) are handled more loosely, as they only add
detail: they never fail an update or cause the hourly retry. A kept copy is also
recorded as `reused` and covered by `MyIPSourceNotChecked`. A list that was never
downloaded is not; look for `address list unavailable` in the updater log.

### SQLite audit and checksum inventory

`DATA_DIR/state.sqlite` records update attempts and file inventories with source
references, hashes, byte sizes, build/download/check/verification times and HTTP
validators. It retains the newest 1,000 attempts plus the active published run.
The API does not open SQLite. No credentials, visitor lookups or raw upstream
error bodies are intentionally stored.

The manifest is serving truth. Audit preparation/finalization is reconciled on
the next updater start after a crash; SQLite and rename are not a single
transaction. Missing/corrupt audit history may stop updates without stopping
already loaded readers. Inspect with `updater --status` or private `/databases`.

Inventoried files are verified at load and every six hours. Loaded corruption
makes readiness/lookups return `503` until repaired or replaced; a rejected new
snapshot preserves previous valid readers. Legacy snapshots without inventory
are readable but report `myip_database_integrity_ok=0` until refreshed.

**Checksums detect changes against the local manifest, not publisher signatures.**
An attacker able to rewrite both can forge that baseline. Protect the volume and
use trusted HTTPS downloads. Readiness does not guarantee fresh provider data.
Failed scheduled updates retry after 15 minutes; unused snapshots older than an
hour are cleaned during successful updates. See [rollback guidance](../deploy/PRODUCTION.md#updates-and-rollback).

### Recovering lost audit history

If `state.sqlite` is lost, corrupt or older than the published snapshot, the
updater refuses to run (`cannot recover update audit` or `cannot open update
audit database`). If you have a matching backup, stop the updater and move any
`state.sqlite-journal` aside before restoring it: SQLite could apply a leftover
journal to the restored file. Otherwise start a new history by moving the audit
database, its journal and the manifest aside:

```sh
docker compose stop updater
docker compose run --rm --entrypoint sh updater -c \
  'for f in state.sqlite state.sqlite-journal current.json; do if [ -e /data/$f ]; then mv /data/$f /data/$f.old; fi; done'
docker compose up -d updater
```

A running API keeps serving its loaded snapshot. **Do not restart the API until
the updater has published again**: it cannot become ready without a manifest.
All databases are downloaded again. Delete the `.old` files afterwards.

## Monitoring and privacy

Use private `/metrics` and `/databases`; examples are in
[prometheus.yml](../deploy/prometheus.yml) and [alerts.yml](../deploy/alerts.yml).
Metrics include readiness, integrity, loaded source builds, file timestamps,
updater success/failure and bounded HTTP/lookup timings.
No visitor IP, location, raw path or query appears in metric labels.

Successful lookups expose `Server-Timing` in milliseconds for total lookup, each
provider actually consulted and the address lists. It excludes JSON/HTTP/proxy overhead. For
microsecond distributions and diagnostic all-source probes, see
[benchmarking](../TESTING.md#benchmarking).

Application logs do not record normal visitor requests; configure ingress
logging/retention separately. The updater suppresses geoipupdate child output
to avoid credential disclosure. Keep private monitoring off the public internet.

## Development and verification

Use the Go version in `go.mod` and Python 3. Native commands read `.env`
from the current directory; exported environment variables take priority:

```sh
make build
GEOIP_PROVIDER=dbip go run ./cmd/myip
```

`myip` fetches new databases from the enabled sources every time it starts. It
serves the existing snapshot meanwhile, switches when the new one is ready, and
keeps the existing one if the fetch fails. It fetches once per start, not on a
schedule: run `updater` alongside it for that. Set `UPDATE_ON_START=false` to
turn the startup fetch off. The MIPS and big-endian ppc64 binaries cannot fetch.

MaxMind updates need no extra program, unless you use the legacy
`GEOIPUPDATE_CONFIG_FILE`, which needs the official `geoipupdate` on PATH.
See [testing](../TESTING.md), [contributing](../CONTRIBUTING.md) and
[release checks](../deploy/PRODUCTION.md#release-checklist).

## Licensing and attribution

Application source is MIT. Provider data and bundled metadata have separate
licenses and attribution obligations: [THIRD_PARTY.md](../THIRD_PARTY.md).
No production IP databases or provider credentials are bundled in releases.
