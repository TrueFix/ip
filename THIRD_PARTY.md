# Third-party data and attribution

## Geolocation databases (downloaded at runtime, not redistributed here)

- **MaxMind GeoLite2 City and ASN:** GeoLite2 data created by MaxMind,
  available from https://www.maxmind.com/ . Subject to the current GeoLite EULA,
  attribution, update and deletion requirements. Read:
  https://www.maxmind.com/en/geolite2/eula and
  https://dev.maxmind.com/geoip/geolite2-free-geolocation-data/ .
- **DB-IP Lite City and ASN:** IP Geolocation by DB-IP,
  https://db-ip.com/ . CC BY 4.0; monthly free editions have reduced coverage.
  https://db-ip.com/db/lite.php and https://creativecommons.org/licenses/by/4.0/ .
  Applications displaying results must include a link to DB-IP. API responses
  include attribution Link headers; `/docs` also identifies the provider.
  Downstream sites must provide visible attribution on pages showing the data.
- **IPinfo Lite (optional):** IP address data powered by IPinfo,
  https://ipinfo.io/lite and https://ipinfo.io/developers/ipinfo-lite-database .
  Full downloads require a free token. CC BY-SA 4.0:
  https://creativecommons.org/licenses/by-sa/4.0/ . Review attribution and
  share-alike obligations when incorporating outputs in a public service. API
  responses include an IPinfo attribution Link when data contributes. IPinfo
  provides AS names/domains, not independently verified retail ISP names.

- **Address lists (on by default):** published by the
  [Tor Project](https://check.torproject.org/torbulkexitlist),
  [Apple](https://mask-api.icloud.com/egress-ip-ranges.csv),
  [AWS](https://ip-ranges.amazonaws.com/ip-ranges.json),
  [Microsoft Azure](https://www.microsoft.com/en-us/download/details.aspx?id=56519),
  [DigitalOcean](https://www.digitalocean.com/geo/google.csv),
  [Google Cloud](https://www.gstatic.com/ipranges/cloud.json),
  [Linode](https://geoip.linode.com/),
  [Oracle Cloud](https://docs.oracle.com/en-us/iaas/tools/public_ip_ranges.json) and
  [Vultr](https://geofeed.constant.com/) about their own networks. We found no
  separate data license for these files; the operators' own terms apply. The
  updater keeps only the address blocks.

Do not commit credentials or production MMDB files. Confirm the current terms
permit your public lookup service and downstream usage before launch.

## Country metadata

Contains information from **mledoze/countries**, made available under the
**Open Database License (ODbL) 1.0**:
https://github.com/mledoze/countries .

The unmodified snapshot is `internal/assets/countries.json`, publicly accessible
at `/country-data.json` when deployed. Its commit is recorded in
`internal/assets/sources.json`. The license is in `licenses/countries-ODbL.txt`.
This dataset is licensed separately from the application source. EU membership
is an explicitly maintained country-code list in `internal/geo/model.go`.

## Flag assets

**flag-icons** by lipis and contributors, MIT:
https://github.com/lipis/flag-icons . Bundled 4:3 SVGs are in
`internal/assets/flags/`; pinned commit in `internal/assets/sources.json`.
License and copyright notice: `licenses/flag-icons-MIT.txt`.

## Timezone compatibility metadata

`internal/assets/zone.tab` is an unmodified, public-domain IANA timezone table
from https://github.com/eggert/tz . Its pinned commit is in
`internal/assets/sources.json`; the public-domain notice is in the file header.
Used only to decide whether a primary timezone is compatible with a fallback
location in a single-timezone country. Runtime timezone calculations still use
Go's embedded IANA timezone database.

## Timezone boundaries

Missing timezones are looked up in simplified timezone boundaries from
**timezone-boundary-builder**, https://github.com/evansiroky/timezone-boundary-builder ,
which contain information from **OpenStreetMap contributors**, made available under the
**Open Database License (ODbL) 1.0**: https://www.openstreetmap.org/copyright .
All myip programs embed the data unmodified, as packaged in
https://github.com/ringsaturn/tzf-dist at the version in `go.mod`. The license
text is the same as in `licenses/countries-ODbL.txt`. API responses include an
OpenStreetMap attribution Link when a timezone came from these boundaries.

## Subdivision codes

`internal/assets/subdivisions.json` is generated from **wooorm/iso-3166**'s
`2.js`, MIT licensed: https://github.com/wooorm/iso-3166 . Copyright and license
are preserved in `licenses/iso-3166-MIT.txt`. The commit and transformation are
recorded in `internal/assets/sources.json`; regenerate using
`scripts/update-subdivisions.py`. Only unambiguous, country-scoped first-level
names are used to supplement missing provider region codes.
`internal/assets/region-aliases.json`, maintained in this repository, adds the
English names that differ from ISO's, such as Bavaria for Bayern.

## Test databases

Small synthetic MaxMind test fixtures (not production geolocation data) are
included under Apache 2.0 in `internal/geo/testdata/`. See that directory's
`SOURCE.txt` and `LICENSE-APACHE`.

## Documentation website

The website served at `/docs` bundles the **Atkinson Hyperlegible Next** and
**Atkinson Hyperlegible Mono** fonts (SIL Open Font License 1.1), **React** (MIT) and
styles generated by **Tailwind CSS** (MIT). Exact versions are in
`site/package-lock.json`. The built website is embedded in the API binaries and image.
Licenses: `licenses/atkinson-hyperlegible-next-OFL.txt`,
`licenses/atkinson-hyperlegible-mono-OFL.txt`, `licenses/react-MIT.txt` and
`licenses/tailwindcss-MIT.txt`.

## Go dependencies

Versioned in `go.mod` and `go.sum`; upstream licenses remain applicable. Notably
MaxMind DB readers (ISC), Prometheus client libraries (Apache 2.0), the tzf
timezone finder (MIT) and Go extended libraries (BSD-style). The updater and API embed the client library
of MaxMind's geoipupdate (Apache 2.0 or MIT). The geoipupdate program itself is
built from the same pinned v8.0.0 module only in the updater image.
Tests generate synthetic network databases with MaxMind's mmdbwriter
(Apache 2.0); these fixtures are not real IPinfo data.
The updater and API embed modernc.org/sqlite (BSD-style wrapper with SQLite's
public-domain engine and separately licensed dependencies); dependency versions
and upstream licenses remain applicable. SQLite is used for audit metadata only.
