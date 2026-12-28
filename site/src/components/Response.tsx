import { useEffect, useRef } from 'react'
import { lineOf, type Field, type Line } from '../content/fields'
import { useLookup } from '../lib/lookup'

export function FieldList({ fields, line }: { fields: Field[]; line: Line }) {
  const { field: active, setField } = useLookup()
  return (
    <dl className={`stops line-${line}`}>
      {fields.map(({ path, type, text }) => (
        <div
          key={path}
          id={path}
          onMouseEnter={() => setField(path)}
          onMouseLeave={() => setField(null)}
          className={`rounded-r-lg pr-3 target:bg-tint ${active === path ? 'bg-tint' : ''}`}
        >
          <dt className="flex flex-wrap items-baseline gap-x-3">
            <code className="font-semibold">{path}</code>
            <span className="text-[0.9375rem] text-dim">{type}</span>
          </dt>
          <dd className="max-w-[68ch] text-soft">{text}</dd>
        </div>
      ))}
    </dl>
  )
}

interface Row {
  path: string
  indent: number
  name?: string
  value: string
  tone: string
  comma: string
}

function toneOf(value: unknown): string {
  if (typeof value === 'string') return 'text-country'
  return value === null ? 'text-dim' : 'text-timezone'
}

function toRows(object: object, prefix = '', indent = 1): Row[] {
  const entries = Object.entries(object)
  return entries.flatMap(([name, value], index): Row[] => {
    const comma = index < entries.length - 1 ? ',' : ''
    const path = prefix + name
    if (value !== null && typeof value === 'object') {
      return [
        { path, indent, name, value: '{', tone: 'text-soft', comma: '' },
        ...toRows(value, `${path}.`, indent + 1),
        { path, indent, value: '}', tone: 'text-soft', comma },
      ]
    }
    return [{ path, indent, name, value: JSON.stringify(value), tone: toneOf(value), comma }]
  })
}

/** The latest answer, with the colour of its group beside each line. */
export function JsonPanel() {
  const { record, isSample, field, setField } = useLookup()
  const scroller = useRef<HTMLPreElement>(null)

  useEffect(() => {
    const box = scroller.current
    const row = field && box?.querySelector<HTMLElement>(`[data-path="${field}"]`)
    if (!box || !row) return
    const top = row.offsetTop - box.offsetTop
    if (top < box.scrollTop || top + row.offsetHeight > box.scrollTop + box.clientHeight) {
      box.scrollTop = top - box.clientHeight / 3
    }
  }, [field])

  return (
    <figure className="panel dark-edge overflow-hidden rounded-xl border border-transparent">
      <figcaption className="px-5 pt-3.5 pb-2 text-[0.9375rem] text-dim">
        {isSample ? 'Sample answer for 8.8.8.8' : `Answer for ${record.ip}`}
      </figcaption>
      <pre
        ref={scroller}
        tabIndex={0}
        aria-label="JSON answer"
        className="max-h-96 overflow-auto pb-4 text-[0.8125rem] leading-[1.6] xl:max-h-[calc(100dvh-11rem)]"
      >
        <code className="block w-max min-w-full text-[length:inherit]">
          <span className="block pl-5 text-soft">{'{'}</span>
          {toRows(record).map(({ path, indent, name, value, tone, comma }, index) => (
            <span
              key={index}
              data-path={path}
              onMouseEnter={() => setField(path)}
              onMouseLeave={() => setField(null)}
              className={`line-${lineOf(path)} block border-l-6 border-(--line) pr-5 pl-3.5 ${field === path ? 'bg-tint' : ''}`}
            >
              {'    '.repeat(indent)}
              {name && `"${name}": `}
              <span className={tone}>{value}</span>
              {comma}
            </span>
          ))}
          <span className="block pl-5 text-soft">{'}'}</span>
        </code>
      </pre>
    </figure>
  )
}
