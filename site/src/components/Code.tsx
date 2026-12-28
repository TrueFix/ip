import { useEffect, useId, useRef, useState, type KeyboardEvent, type ReactNode } from 'react'
import { EXAMPLE_ORIGIN, useOrigin } from '../lib/origin'

export type Language = 'sh' | 'js' | 'ts' | 'py' | 'php' | 'go' | 'html' | 'http'

const string = String.raw`"(?:[^"\\\n]|\\.)*"|'(?:[^'\\\n]|\\.)*'` + '|`[^`]*`'
const value = String.raw`\b(?:true|false|null|None|True|False|nil|\d+)\b`
const nothing = '(?!)'
const comments: Record<Language, string> = {
  sh: String.raw`(?<=^|\s)#[^\n]*`,
  py: String.raw`(?<=^|\s)#[^\n]*`,
  js: String.raw`(?<=^|\s)//[^\n]*`,
  ts: String.raw`(?<=^|\s)//[^\n]*`,
  php: String.raw`(?<=^|\s)//[^\n]*`,
  go: String.raw`(?<=^|\s)//[^\n]*`,
  html: '<!--[^]*?-->',
  http: nothing,
}
const words: Record<Language, string> = {
  sh: 'curl|jq|grep|while|read|do|done',
  py: 'import|from|def|return|if|not|raise|for|in|is|or|and|try|except|print',
  js: 'const|let|await|async|function|return|if|for|of|throw|new',
  ts: 'export|interface|type|string|number|boolean',
  php: 'echo|if|throw|new',
  go: 'package|import|func|if|return|defer|var|struct|string|bool|for|range',
  html: 'const|await|if|new',
  http: 'HTTP|GET',
}

const withOrigin = (text: string, origin: string) => text.replaceAll(EXAMPLE_ORIGIN, origin)

// Colours the source before the origin goes in, so that built pages and the
// browser agree on it for every origin.
function highlight(source: string, language: Language, origin: string): ReactNode[] {
  const values = language === 'sh' ? nothing : value
  const pattern = new RegExp(`(${comments[language]})|(${string})|(${values})|\\b(${words[language]})\\b`, 'gm')
  const output: ReactNode[] = []
  let position = 0
  for (const match of source.matchAll(pattern)) {
    const color = match[1] ? 'text-dim' : match[2] ? 'text-country' : match[3] ? 'text-timezone' : 'text-connection'
    output.push(withOrigin(source.slice(position, match.index), origin))
    output.push(
      <span key={match.index} className={color}>
        {withOrigin(match[0], origin)}
      </span>,
    )
    position = match.index + match[0].length
  }
  output.push(withOrigin(source.slice(position), origin))
  return output
}

function CopyButton({ source, target }: { source: string; target: () => HTMLElement | null }) {
  const [state, setState] = useState<'idle' | 'copied' | 'manual'>('idle')
  useEffect(() => {
    if (state === 'idle') return
    const timer = setTimeout(() => setState('idle'), 2500)
    return () => clearTimeout(timer)
  }, [state])

  const copy = async () => {
    try {
      await navigator.clipboard.writeText(source)
      setState('copied')
    } catch {
      const element = target()
      if (element) getSelection()?.selectAllChildren(element)
      setState('manual')
    }
  }
  return (
    <button
      type="button"
      onClick={copy}
      className="ml-auto shrink-0 px-5 py-3 text-[0.9375rem] font-semibold text-soft hover:text-ink"
    >
      <span aria-live="polite">{{ idle: 'Copy', copied: 'Copied', manual: 'Selected, press Ctrl+C' }[state]}</span>
    </button>
  )
}

const frame = 'panel min-w-0 overflow-hidden rounded-xl border border-transparent dark-edge'
const block = 'overflow-x-auto px-5 pb-5 text-[0.9375rem] leading-[1.65] [tab-size:4]'

export function Code({ children, language = 'sh', title }: { children: string; language?: Language; title: string }) {
  const origin = useOrigin()
  const body = useRef<HTMLElement>(null)
  const source = children.trim()
  return (
    <figure className={frame}>
      <figcaption className="flex items-center pl-5 text-[0.9375rem] text-dim">
        {title}
        <CopyButton source={withOrigin(source, origin)} target={() => body.current} />
      </figcaption>
      <pre tabIndex={0} aria-label={title} className={block}>
        <code ref={body} className="text-[length:inherit]">
          {highlight(source, language, origin)}
        </code>
      </pre>
    </figure>
  )
}

export interface Tab {
  name: string
  language: Language
  source: string
}

export function CodeTabs({ tabs, label }: { tabs: Tab[]; label: string }) {
  const origin = useOrigin()
  const [active, setActive] = useState(0)
  const body = useRef<HTMLElement>(null)
  const id = useId()
  const tab = tabs[active]
  const source = tab.source.trim()

  const move = (event: KeyboardEvent<HTMLDivElement>) => {
    const step = { ArrowRight: 1, ArrowLeft: -1 }[event.key]
    if (!step) return
    event.preventDefault()
    const next = (active + step + tabs.length) % tabs.length
    setActive(next)
    event.currentTarget.querySelectorAll<HTMLElement>('[role=tab]')[next].focus()
  }

  return (
    <div className={frame}>
      <div className="flex items-center">
        <div role="tablist" aria-label={label} onKeyDown={move} className="flex min-w-0 overflow-x-auto pl-2">
          {tabs.map(({ name }, index) => (
            <button
              key={name}
              type="button"
              role="tab"
              id={`${id}-tab-${index}`}
              aria-selected={index === active}
              aria-controls={`${id}-panel`}
              tabIndex={index === active ? 0 : -1}
              onClick={() => setActive(index)}
              className="relative px-3 py-3 text-[0.9375rem] text-dim hover:text-ink focus-visible:-outline-offset-4 aria-selected:font-semibold aria-selected:text-ink aria-selected:after:absolute aria-selected:after:inset-x-3 aria-selected:after:bottom-1.5 aria-selected:after:h-1 aria-selected:after:rounded-full aria-selected:after:bg-timezone"
            >
              {name}
            </button>
          ))}
        </div>
        <CopyButton source={withOrigin(source, origin)} target={() => body.current} />
      </div>
      <pre
        role="tabpanel"
        id={`${id}-panel`}
        aria-labelledby={`${id}-tab-${active}`}
        tabIndex={0}
        className={`${block} pt-2`}
      >
        <code ref={body} className="text-[length:inherit]">
          {highlight(source, tab.language, origin)}
        </code>
      </pre>
    </div>
  )
}
