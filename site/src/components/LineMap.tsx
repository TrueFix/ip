import { fieldGroups } from '../content/fields'
import { useLookup, valueAt } from '../lib/lookup'
import { LookupBar, LookupProblem, LookupStatus } from './LookupBar'
import { breakable } from './Text'

const lines = fieldGroups.filter(({ stops }) => stops.length > 0)

/** A working lookup whose answer leaves the address as five lines. */
export function LineMap() {
  const { record, isSample, status } = useLookup()
  const failed = status.kind === 'rejected' || status.kind === 'unreachable'

  return (
    <div className="@container mt-10">
      <LookupBar />
      <div aria-live="polite" className={failed ? 'mt-5' : ''}>
        <LookupProblem />
      </div>
      {!failed && (
        <div
          key={record.ip}
          aria-busy={status.kind === 'loading'}
          className={`map -mt-1 transition-opacity ${status.kind === 'loading' ? 'opacity-40' : ''}`}
        >
          <p className="flex flex-wrap items-baseline gap-x-4 pt-5 pb-4 pl-(--bundle) text-[0.9375rem] text-dim">
            <span aria-live="polite">
              <LookupStatus />
            </span>
            <a className="link" href={isSample ? '/docs/response' : `/docs/response?ip=${encodeURIComponent(record.ip)}`}>
              See the full response
            </a>
          </p>
          {lines.map(({ line, title, stops }) => (
            <section key={line} className={`line-${line}`}>
              <span aria-hidden="true" className={`track ${stops.length < 4 ? 'short' : ''}`} />
              <h2 className="pill">{title}</h2>
              <dl className="stops">
                {stops.map((path) => {
                  const value = valueAt(record, path)
                  return (
                    <div key={path} className="flex min-w-0 flex-col-reverse items-start justify-end">
                      <dt className="max-w-full">
                        <a
                          className="font-mono text-[0.8125rem] text-dim [overflow-wrap:anywhere] hover:text-ink hover:underline"
                          href={`/docs/response#${path}`}
                        >
                          {breakable(path, /(?<=\.)|(?=_)/)}
                        </a>
                      </dt>
                      <dd className={`leading-snug [overflow-wrap:anywhere] ${value === null ? 'text-dim' : 'font-semibold'}`}>
                        {path === 'country' && record.flag.img && (
                          <img src={record.flag.img} alt="" loading="lazy" width="24" height="18" className="mr-2 inline-block h-4 w-auto align-[-0.1em]" />
                        )}
                        {value === '' ? '""' : breakable(String(value), /(?<=\/|,|\dT)/)}
                      </dd>
                    </div>
                  )
                })}
              </dl>
            </section>
          ))}
        </div>
      )}
    </div>
  )
}
