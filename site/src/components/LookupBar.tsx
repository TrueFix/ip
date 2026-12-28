import { useEffect, useId, useRef, useState, type FormEvent } from 'react'
import { useLookup } from '../lib/lookup'
import { useOrigin } from '../lib/origin'

const examples = ['8.8.8.8', '1.1.1.1', '2001:4860:4860::8888']

/** The address field. On the front page the lines start at its lower edge. */
export function LookupBar() {
  const origin = useOrigin()
  const { lookup } = useLookup()
  const [address, setAddress] = useState('8.8.8.8')
  const input = useRef<HTMLInputElement>(null)
  const focusedBefore = useRef(false)
  const inputId = useId()

  // A link such as /docs/response?ip=1.1.1.1 opens with that answer.
  useEffect(() => {
    const linked = new URLSearchParams(location.search).get('ip')
    if (linked === null) return
    setAddress(linked)
    void lookup(linked)
  }, [lookup])

  const submit = (event: FormEvent) => {
    event.preventDefault()
    input.current?.select()
    void lookup(address)
  }
  const pick = (example: string) => {
    setAddress(example)
    void lookup(example)
  }

  return (
    <form onSubmit={submit}>
      <div className="flex flex-wrap items-baseline justify-between gap-x-6 gap-y-1">
        <label htmlFor={inputId} className="font-semibold">
          IP address
        </label>
        <p className="flex flex-wrap items-baseline gap-x-4 text-[0.9375rem] text-dim">
          Try
          {examples.map((example) => (
            <button key={example} type="button" className="link py-1 font-mono text-sm" onClick={() => pick(example)}>
              {example}
            </button>
          ))}
          <button type="button" className="link py-1" onClick={() => pick('')}>
            your own
          </button>
        </p>
      </div>
      <noscript>
        <p className="text-soft">Lookups on this page need JavaScript. The examples do not.</p>
      </noscript>
      <div className="relative z-10 mt-2 flex items-center rounded-full border-4 border-ink bg-ground has-[input:focus-visible]:outline-3 has-[input:focus-visible]:outline-offset-3 has-[input:focus-visible]:outline-connection">
        <span className="hidden shrink-0 pl-6 font-mono text-dim @xl:block">GET {origin}/</span>
        <input
          ref={input}
          id={inputId}
          value={address}
          onChange={(event) => setAddress(event.target.value)}
          onPointerDown={(event) => {
            focusedBefore.current = document.activeElement === event.currentTarget
          }}
          onClick={({ currentTarget: field }) => {
            // The first click selects the address, so that typing replaces it.
            if (!focusedBefore.current && field.selectionStart === field.selectionEnd) field.select()
          }}
          placeholder="your own address"
          autoCapitalize="none"
          autoComplete="off"
          autoCorrect="off"
          enterKeyHint="search"
          spellCheck={false}
          className="h-13 min-w-0 flex-1 bg-transparent px-5 font-mono text-lg outline-none placeholder:text-dim @xl:pl-0"
        />
        <button type="submit" className="m-1 h-11 shrink-0 rounded-full bg-ink px-6 font-semibold text-ground">
          Look up
        </button>
      </div>
    </form>
  )
}

const advice: Record<string, string> = {
  invalid_ip: 'Send one IPv4 or IPv6 address, without a name, port or block size.',
  reserved_ip: 'Private and local addresses have no location. Your own address is private when you open these docs on the machine or network that runs the service.',
  not_found: 'Send one address, without a block size such as /24.',
  ip_not_found: 'There is no record for this address. Try another one.',
  unavailable: 'The service is still starting. Try again in a few minutes.',
}

/** Says what happened to the last lookup. */
export function LookupStatus() {
  const { status } = useLookup()
  switch (status.kind) {
    case 'sample':
      return 'This is a sample. Nothing has been sent yet.'
    case 'loading':
      return 'Looking it up…'
    case 'ok':
      return `Answered in ${Math.max(1, Math.round(status.roundTrip))} ms${
        status.lookup === null ? '' : `, of which ${Math.max(1, Math.round(status.lookup * 1000))} µs in the databases`
      }.`
    default:
      return null
  }
}

export function LookupProblem() {
  const { status } = useLookup()
  if (status.kind !== 'rejected' && status.kind !== 'unreachable') return null
  return (
    <div className="rounded-xl border-4 border-location bg-ground px-5 py-4">
      {status.kind === 'rejected' ? (
        <>
          <p className="font-bold">{status.message}</p>
          <p className="mt-1 text-soft">{advice[status.code] ?? 'Try again in a moment.'}</p>
          <p className="mt-2 font-mono text-sm text-dim">
            {status.status} {status.code}
          </p>
        </>
      ) : (
        <>
          <p className="font-bold">No answer</p>
          <p className="mt-1 text-soft">Check your connection and try again.</p>
        </>
      )}
    </div>
  )
}
