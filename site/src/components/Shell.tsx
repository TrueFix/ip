import { useEffect, useState } from 'react'
import { groups, pages } from '../pages'
import { hrefOf, type Page } from '../pages/page'

const REPOSITORY = 'https://github.com/TrueFix/ip'

function useCurrentSection(ids: string[]): string | undefined {
  const [current, setCurrent] = useState<string>()
  const key = ids.join(' ')
  useEffect(() => {
    let frame = 0
    const update = () => {
      frame = 0
      const line = innerHeight * 0.3
      const passed = key.split(' ').filter((id) => (document.getElementById(id)?.getBoundingClientRect().top ?? Infinity) <= line)
      const atEnd = scrollY > 0 && innerHeight + scrollY >= document.documentElement.scrollHeight - 2
      setCurrent(atEnd ? key.split(' ').at(-1) : passed.at(-1))
    }
    const schedule = () => {
      frame ||= requestAnimationFrame(update)
    }
    update()
    addEventListener('scroll', schedule, { passive: true })
    addEventListener('resize', schedule)
    return () => {
      cancelAnimationFrame(frame)
      removeEventListener('scroll', schedule)
      removeEventListener('resize', schedule)
    }
  }, [key])
  return current
}

export function Route({ page }: { page: Page }) {
  const section = useCurrentSection(page.sections.map(({ id }) => id))
  return (
    <ul className="route">
      {groups.flatMap((group) => [
        <li key={group.title} className="title pt-5 pb-1 text-[0.9375rem] text-dim first:pt-0">
          {group.title}
        </li>,
        ...group.pages.flatMap(({ path, label, sections }) => {
          const here = path === page.path
          return [
            <li key={path}>
              {here && <span aria-hidden="true" className="station here" />}
              <a
                href={hrefOf(path)}
                aria-current={here ? 'page' : undefined}
                className={`block py-1 hover:underline ${here ? 'font-bold' : 'text-soft hover:text-ink'}`}
              >
                {label}
              </a>
            </li>,
            here && (
              <li key="sections" className="title pb-2">
                <ul>
                  {sections.map(({ id, title }) => (
                    <li key={id} className="pl-0! before:hidden after:hidden">
                      <a
                        href={`#${id}`}
                        aria-current={id === section ? 'location' : undefined}
                        onClick={(event) => event.currentTarget.closest<HTMLElement>('[popover]')?.hidePopover()}
                        className="block py-1 text-[0.9375rem] leading-snug text-dim hover:text-ink aria-[current]:font-semibold aria-[current]:text-ink"
                      >
                        {title}
                      </a>
                    </li>
                  ))}
                </ul>
              </li>
            ),
          ]
        }),
      ])}
    </ul>
  )
}

function ThemeButton() {
  const toggle = () => {
    const root = document.documentElement
    const system = matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
    const next = (root.dataset.theme ?? system) === 'dark' ? 'light' : 'dark'
    if (next === system) delete root.dataset.theme
    else root.dataset.theme = next
    try {
      if (next === system) localStorage.removeItem('theme')
      else localStorage.setItem('theme', next)
    } catch {
      // The choice then lasts until the next page.
    }
  }
  return (
    <button type="button" onClick={toggle} className="flex h-11 items-center gap-2 px-2 text-soft hover:text-ink">
      <svg aria-hidden="true" viewBox="0 0 20 20" className="size-5 fill-none stroke-current stroke-2">
        <circle cx="10" cy="10" r="8" />
        <path d="M10 2a8 8 0 0 1 0 16z" className="fill-current stroke-none" />
      </svg>
      <span className="sr-only sm:not-sr-only">Light or dark</span>
    </button>
  )
}

export function Header({ page }: { page: Page }) {
  return (
    <header className="panel sticky top-0 z-30">
      <div className="mx-auto flex h-16 max-w-[94rem] items-center px-5 sm:px-8">
        <a href="/docs" className="mr-auto text-[1.625rem] font-extrabold tracking-[-0.03em]">
          <span aria-hidden="true">
            my<span className="wordmark-i">ı</span>p<span className="ml-2 font-normal text-dim">docs</span>
          </span>
          <span className="sr-only">myip docs, front page</span>
        </a>
        <ThemeButton />
        <a href={REPOSITORY} className="flex h-11 items-center px-2 text-soft hover:text-ink max-[22rem]:hidden sm:ml-3">
          GitHub
        </a>
        <button
          type="button"
          popoverTarget="menu"
          className="ml-2 h-11 rounded-full bg-ink px-5 font-semibold text-panel lg:hidden"
        >
          Menu
        </button>
      </div>
      <nav
        id="menu"
        popover="auto"
        aria-label="Pages"
        className="scheme inset-x-0 top-16 bottom-auto max-h-[calc(100dvh-4rem)] w-full overflow-y-auto bg-ground px-5 py-7 text-ink shadow-2xl sm:px-8 lg:hidden"
      >
        <Route page={page} />
      </nav>
    </header>
  )
}

/** Every page except this one, with what it covers. */
export function PageList({ except = '' }: { except?: string }) {
  return (
    <ul className="stops from-start line-request">
      {pages
        .filter(({ path }) => path !== except)
        .map(({ path, label, description }) => (
          <li key={path} className="gap-x-8 md:grid md:grid-cols-[13rem_minmax(0,1fr)]">
            <a href={hrefOf(path)} className="link font-semibold">
              {label}
            </a>
            <p className="max-w-[60ch] text-soft">{description}</p>
          </li>
        ))}
    </ul>
  )
}

export function NextPage({ page }: { page: Page }) {
  return (
    <nav aria-label="Next page" className="mt-20">
      <a href={hrefOf(page.path)} className="group inline-flex items-center text-xl font-bold">
        <span aria-hidden="true" className="h-1.5 w-10 bg-ink transition-[width] group-hover:w-16" />
        <span aria-hidden="true" className="station mr-4 -ml-px size-7" />
        <span>
          <span className="font-normal text-dim">Next: </span>
          {page.label}
        </span>
      </a>
    </nav>
  )
}

export function Footer() {
  return (
    <footer className="mt-8 bg-tint">
      <div className="mx-auto flex max-w-[94rem] flex-wrap justify-between gap-x-12 gap-y-4 px-5 py-10 text-[0.9375rem] text-soft sm:px-8">
        <p>
          Lookup data comes from{' '}
          <a className="link" href="https://db-ip.com/">
            DB-IP
          </a>
          ,{' '}
          <a className="link" href="https://www.maxmind.com/">
            MaxMind
          </a>{' '}
          and{' '}
          <a className="link" href="https://ipinfo.io/">
            IPinfo
          </a>
          .
        </p>
        <p className="flex flex-wrap gap-x-8 gap-y-2">
          <a className="link" href="/docs/credit">
            Credit and licences
          </a>
          <a className="link" href={REPOSITORY}>
            Source code
          </a>
          <a className="link" href={`${REPOSITORY}/blob/main/SECURITY.md`}>
            Report a security issue
          </a>
        </p>
      </div>
    </footer>
  )
}
