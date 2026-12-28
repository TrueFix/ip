import { Footer, Header, NextPage, PageList, Route } from './components/Shell'
import { Section } from './components/Text'
import { LookupProvider } from './lib/lookup'
import { pages } from './pages'
import type { Page } from './pages/page'

export const notFound: Page = {
  path: '404',
  label: 'Page not found',
  title: 'Page not found',
  description: 'There is no page at this address.',
  lead: <p>There is no page at this address. These pages exist:</p>,
  opening: (
    <div className="mt-8">
      <PageList except="404" />
    </div>
  ),
  sections: [],
}

export const pageAt = (path: string) => pages.find((page) => page.path === path) ?? notFound

export function App({ page }: { page: Page }) {
  const next = page === notFound ? undefined : pages[pages.indexOf(page) + 1]
  const sections = page.sections.map((section) => <Section key={section.id} {...section} />)
  return (
    <LookupProvider>
      <a
        href="#content"
        className="fixed top-3 left-3 z-40 -translate-y-24 rounded-full bg-timezone px-5 py-2 font-semibold text-[#17181a] focus:translate-y-0"
      >
        Skip to the content
      </a>
      <Header page={page} />
      <div className="mx-auto max-w-[94rem] lg:grid lg:grid-cols-[17.5rem_minmax(0,1fr)]">
        <nav
          aria-label="Pages"
          className="sticky top-16 hidden max-h-[calc(100dvh-4rem)] self-start overflow-y-auto py-12 pr-4 pl-8 lg:block"
        >
          <Route page={page} />
        </nav>
        <main id="content" className="min-w-0 px-5 pt-10 pb-20 sm:px-8 lg:pt-14 lg:pl-10">
          <h1 className="text-[clamp(2.375rem,5vw,3.75rem)] leading-[1.02] font-extrabold tracking-[-0.03em]">{page.title}</h1>
          <div className="mt-5 max-w-[60ch] text-xl leading-normal text-soft">{page.lead}</div>
          {page.opening}
          {page.aside ? (
            <div className="gap-x-12 xl:grid xl:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]">
              <div className="mb-10 self-start xl:sticky xl:top-24 xl:order-last">{page.aside}</div>
              <div className="min-w-0">{sections}</div>
            </div>
          ) : (
            <div className="mt-12 max-w-[62rem]">{sections}</div>
          )}
          {next && <NextPage page={next} />}
        </main>
      </div>
      <Footer />
    </LookupProvider>
  )
}
