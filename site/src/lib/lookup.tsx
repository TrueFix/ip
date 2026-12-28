import { createContext, useCallback, useContext, useMemo, useRef, useState, type ReactNode } from 'react'
import type { Answer, Lookup } from '../content/types'
import { apiOrigin, useOrigin } from './origin'

// The documented example, shown until a server answers.
const sampleFrom = (origin: string): Lookup => ({
  ip: '8.8.8.8',
  success: true,
  type: 'IPv4',
  continent: 'North America',
  continent_code: 'NA',
  country: 'United States',
  country_code: 'US',
  region: 'California',
  region_code: 'CA',
  city: 'Mountain View',
  latitude: 37.422,
  longitude: -122.085,
  accuracy_radius: null,
  is_eu: false,
  calling_code: '1',
  capital: 'Washington D.C.',
  borders: 'CA,MX',
  currency: { code: 'USD', name: 'United States dollar', symbol: '$' },
  flag: { img: `${origin}/flags/us.svg`, emoji: '🇺🇸', emoji_unicode: 'U+1F1FA U+1F1F8' },
  registered_country: 'United States',
  registered_country_code: 'US',
  connection: { asn: 15169, network: '8.8.8.0/24', org: 'Google LLC', isp: null, domain: null },
  timezone: {
    id: 'America/Los_Angeles',
    abbr: 'PDT',
    is_dst: true,
    offset: -25200,
    utc: '-07:00',
    current_time: '2026-07-01T06:30:00-07:00',
  },
  security: { tor: false, relay: false, hosting: false },
  readme: `${origin}/docs`,
})

export type LookupStatus =
  | { kind: 'sample' | 'loading' | 'unreachable' }
  | { kind: 'ok'; roundTrip: number; lookup: number | null }
  | { kind: 'rejected'; status: number; code: string; message: string }

interface LookupState {
  record: Lookup
  isSample: boolean
  status: LookupStatus
  lookup: (address: string) => Promise<void>
  /** The field pointed at on the response page. */
  field: string | null
  setField: (path: string | null) => void
}

const Context = createContext<LookupState | null>(null)

function lookupTime(header: string | null): number | null {
  const match = header?.match(/(?:^|,)\s*lookup;dur=([\d.]+)/)
  return match ? Number(match[1]) : null
}

export function LookupProvider({ children }: { children: ReactNode }) {
  const origin = useOrigin()
  const [answer, setAnswer] = useState<Lookup | null>(null)
  const [status, setStatus] = useState<LookupStatus>({ kind: 'sample' })
  const [field, setField] = useState<string | null>(null)
  const pending = useRef<AbortController | null>(null)

  const lookup = useCallback(async (address: string) => {
    pending.current?.abort()
    const controller = new AbortController()
    pending.current = controller
    const timeout = setTimeout(() => controller.abort(), 8000)
    setStatus({ kind: 'loading' })
    const started = performance.now()
    try {
      const path = encodeURIComponent(address.trim()).replaceAll('%3A', ':')
      const response = await fetch(`${apiOrigin()}/${path}`, { signal: controller.signal })
      const body: Answer = await response.json()
      if (pending.current !== controller) return
      if (body.success) {
        setAnswer(body)
        setStatus({
          kind: 'ok',
          roundTrip: performance.now() - started,
          lookup: lookupTime(response.headers.get('Server-Timing')),
        })
      } else {
        setStatus({ kind: 'rejected', status: response.status, code: body.code, message: body.message })
      }
    } catch {
      if (pending.current === controller) setStatus({ kind: 'unreachable' })
    } finally {
      clearTimeout(timeout)
    }
  }, [])

  const value = useMemo(
    () => ({ record: answer ?? sampleFrom(origin), isSample: !answer, status, lookup, field, setField }),
    [answer, origin, status, lookup, field],
  )
  return <Context value={value}>{children}</Context>
}

export function useLookup(): LookupState {
  const value = useContext(Context)
  if (!value) throw new Error('useLookup needs LookupProvider')
  return value
}

export function valueAt(record: Lookup, path: string): string | number | boolean | null {
  const value = path.split('.').reduce<unknown>((at, name) => (at as Record<string, unknown>)[name], record)
  return value as string | number | boolean | null
}
