import type { ReactNode } from 'react'
import type { PageSection } from '../pages/page'

export function Prose({ children }: { children: ReactNode }) {
  return <div className="prose min-w-0">{children}</div>
}

export function Section({ id, title, body, line }: PageSection) {
  return (
    <section id={id} aria-labelledby={`${id}-title`} className="mt-16 first:mt-0">
      <h2
        id={`${id}-title`}
        className={line ? `line-${line}` : 'text-[1.75rem] leading-tight font-bold tracking-[-0.015em]'}
      >
        {line ? <span className="pill h-10 px-5 text-xl">{title}</span> : title}
      </h2>
      <div className={line ? '' : 'mt-4 space-y-6'}>{body}</div>
    </section>
  )
}

/** An HTTP status: an answer, a request to change, or one to repeat later. */
export function Status({ code }: { code: number }) {
  const line = code < 400 ? 'country' : code < 500 ? 'location' : 'timezone'
  return <span className={`pill line-${line} h-7 px-2.5 font-mono text-[0.9375rem]`}>{code}</span>
}

/** Text without spaces, which may break wherever the pattern matches. */
export function breakable(text: string, at: RegExp): ReactNode[] {
  return text.split(at).flatMap((part, index) => (index ? [<wbr key={index} />, part] : [part]))
}

/** A web address without its scheme. */
export function WebAddress({ url }: { url: string }) {
  return (
    <a className="link font-mono text-sm [overflow-wrap:anywhere]" href={url}>
      {breakable(url.replace('https://', ''), /(?<=\/)(?=.)/)}
    </a>
  )
}

/**
 * Two or three columns. The first one names the row. Rows stack on phones,
 * where some browsers only keep the table for screen readers if it has roles.
 */
export function Table({ head, rows }: { head: string[]; rows: ReactNode[][] }) {
  return (
    <table role="table" className="timetable">
      <colgroup>
        <col className="w-[17rem]" />
        {head.length > 2 && <col className="w-[7rem]" />}
        <col />
      </colgroup>
      <thead role="rowgroup" className="max-md:sr-only">
        <tr role="row">
          {head.map((title) => (
            <th key={title} role="columnheader" scope="col">
              {title}
            </th>
          ))}
        </tr>
      </thead>
      <tbody role="rowgroup">
        {rows.map((cells, row) => (
          <tr key={row} role="row">
            {cells.map((cell, column) =>
              column === 0 ? (
                <th key={column} role="rowheader" scope="row">
                  {cell}
                </th>
              ) : (
                <td key={column} role="cell" className="prose text-soft">
                  {cell}
                </td>
              ),
            )}
          </tr>
        ))}
      </tbody>
    </table>
  )
}
