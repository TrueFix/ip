export type Answer = Lookup | LookupError

export interface Lookup {
  ip: string
  success: true
  type: 'IPv4' | 'IPv6'
  continent: string | null
  continent_code: string | null
  country: string | null
  country_code: string | null
  region: string | null
  region_code: string | null
  city: string | null
  latitude: number | null
  longitude: number | null
  accuracy_radius: number | null
  is_eu: boolean | null
  calling_code: string | null
  capital: string | null
  borders: string | null
  currency: {
    code: string | null
    name: string | null
    symbol: string | null
  }
  flag: {
    img: string | null
    emoji: string | null
    emoji_unicode: string | null
  }
  registered_country: string | null
  registered_country_code: string | null
  connection: {
    asn: number | null
    network: string | null
    org: string | null
    isp: string | null
    domain: string | null
  }
  timezone: {
    id: string | null
    abbr: string | null
    is_dst: boolean | null
    offset: number | null
    utc: string | null
    current_time: string | null
  }
  security: {
    tor: boolean | null
    relay: boolean | null
    hosting: boolean | null
  }
  readme: string | null
}

export interface LookupError {
  success: false
  code: string
  message: string
}
