/** A group of fields. Each one has its own colour on every page. */
export type Line = 'request' | 'location' | 'connection' | 'timezone' | 'country' | 'security'

export interface Field {
  path: string
  type: string
  text: string
}

export interface FieldGroup {
  line: Line
  title: string
  fields: Field[]
  /** The fields shown on the front page. */
  stops: string[]
}

export const fieldGroups: FieldGroup[] = [
  {
    line: 'request',
    title: 'Request',
    stops: [],
    fields: [
      { path: 'ip', type: 'string', text: 'The address that was looked up.' },
      { path: 'success', type: 'boolean', text: 'true when a record was found. Fields inside it can still be null.' },
      { path: 'type', type: 'string', text: 'IPv4 or IPv6.' },
      { path: 'readme', type: 'string or null', text: 'Link to these docs. Null when the operator has turned them off.' },
    ],
  },
  {
    line: 'location',
    title: 'Location',
    stops: ['city', 'region', 'country', 'continent'],
    fields: [
      { path: 'continent', type: 'string or null', text: 'Continent name in English.' },
      { path: 'continent_code', type: 'string or null', text: 'Two-letter continent code.' },
      { path: 'country', type: 'string or null', text: 'Country name in English.' },
      { path: 'country_code', type: 'string or null', text: 'ISO 3166-1 alpha-2 code.' },
      { path: 'region', type: 'string or null', text: 'State, province or other first-level subdivision.' },
      { path: 'region_code', type: 'string or null', text: 'From the provider, or filled in when the region name matches exactly one ISO 3166-2 entry.' },
      { path: 'city', type: 'string or null', text: 'City name in English. An estimate.' },
      { path: 'latitude', type: 'number or null', text: 'Approximate latitude, not GPS.' },
      { path: 'longitude', type: 'number or null', text: 'Approximate longitude, not GPS.' },
      { path: 'accuracy_radius', type: 'integer or null', text: 'Kilometres around the coordinates the address is likely to be within. Only some records have it.' },
    ],
  },
  {
    line: 'connection',
    title: 'Connection',
    stops: ['connection.asn', 'connection.org', 'connection.network', 'registered_country'],
    fields: [
      { path: 'registered_country', type: 'string or null', text: 'Country where the address block is registered. It can differ from where the address is used.' },
      { path: 'registered_country_code', type: 'string or null', text: 'ISO 3166-1 alpha-2 code of that country.' },
      { path: 'connection.asn', type: 'integer or null', text: 'Autonomous system number (ASN) of the network.' },
      { path: 'connection.network', type: 'string or null', text: 'The block around the address that belongs to this ASN, such as 8.8.8.0/24.' },
      { path: 'connection.org', type: 'string or null', text: 'Organisation that owns the ASN. It may not be the internet provider a customer pays.' },
      { path: 'connection.isp', type: 'string or null', text: 'Name of the network’s operator, when available. A guide to the internet provider, not proof.' },
      { path: 'connection.domain', type: 'string or null', text: 'The network’s domain, when available.' },
    ],
  },
  {
    line: 'timezone',
    title: 'Timezone',
    stops: ['timezone.id', 'timezone.utc', 'timezone.is_dst', 'timezone.current_time'],
    fields: [
      { path: 'timezone.id', type: 'string or null', text: 'IANA name, such as Europe/London. Worked out from the coordinates when the provider gives none.' },
      { path: 'timezone.abbr', type: 'string or null', text: 'Abbreviation in effect now.' },
      { path: 'timezone.is_dst', type: 'boolean or null', text: 'Whether daylight saving time applies now.' },
      { path: 'timezone.offset', type: 'integer or null', text: 'Current offset from UTC in seconds.' },
      { path: 'timezone.utc', type: 'string or null', text: 'The same offset written as +01:00.' },
      { path: 'timezone.current_time', type: 'string or null', text: 'Local time there when you asked, such as 2026-07-01T14:30:00+01:00.' },
    ],
  },
  {
    line: 'country',
    title: 'Country facts',
    stops: ['capital', 'currency.code', 'calling_code', 'borders'],
    fields: [
      { path: 'is_eu', type: 'boolean or null', text: 'Whether the country is an EU member.' },
      { path: 'calling_code', type: 'string or null', text: 'International dialling code without the plus sign.' },
      { path: 'capital', type: 'string or null', text: 'Capital city. Several are separated by commas.' },
      { path: 'borders', type: 'string or null', text: 'Neighbouring country codes, separated by commas. Empty when a known country has no land borders.' },
      { path: 'currency.code', type: 'string or null', text: 'ISO 4217 code of the main currency.' },
      { path: 'currency.name', type: 'string or null', text: 'Currency name in English.' },
      { path: 'currency.symbol', type: 'string or null', text: 'Currency symbol. Several currencies share one, such as $.' },
      { path: 'flag.img', type: 'string or null', text: 'URL of an SVG flag on the same server.' },
      { path: 'flag.emoji', type: 'string or null', text: 'Flag emoji.' },
      { path: 'flag.emoji_unicode', type: 'string or null', text: 'Code points that make up the emoji.' },
    ],
  },
  {
    line: 'security',
    title: 'Security',
    stops: ['security.tor', 'security.relay', 'security.hosting'],
    fields: [
      { path: 'security.tor', type: 'boolean or null', text: 'Whether the Tor Project lists the address as an exit. Always null for IPv6, which its list does not cover.' },
      { path: 'security.relay', type: 'boolean or null', text: 'Whether Apple lists the address as an iCloud Private Relay exit.' },
      { path: 'security.hosting', type: 'boolean or null', text: 'Whether AWS, Azure, DigitalOcean, Google Cloud, Linode, Oracle Cloud or Vultr lists the address as its own.' },
    ],
  },
]

/** The group that a field, or an object holding fields, belongs to. */
export function lineOf(path: string): Line {
  const group = fieldGroups.find(({ fields }) => fields.some((field) => field.path === path || field.path.startsWith(`${path}.`)))
  return group?.line ?? 'request'
}
