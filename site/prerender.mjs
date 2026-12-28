// Writes each documentation page into its own HTML file after "vite build", so
// that pages open at once and can be read without JavaScript.
import { mkdir, readFile, writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { createServer } from 'vite'

const vite = await createServer({
  appType: 'custom',
  logLevel: 'error',
  optimizeDeps: { noDiscovery: true },
  server: { middlewareMode: true, watch: null, ws: false },
})
try {
  const { rendered } = await vite.ssrLoadModule('/src/prerender.tsx')
  const out = join(vite.config.root, vite.config.build.outDir)
  const template = await readFile(join(out, 'index.html'), 'utf8')
  const escape = (text) => text.replaceAll('&', '&amp;').replaceAll('"', '&quot;').replaceAll('<', '&lt;')
  const fill = (html, before, after) => {
    if (html.split(before).length !== 2) throw new Error(`index.html needs ${before} exactly once`)
    return html.replace(before, () => after)
  }

  const ids = new Map(rendered.map(({ path, html }) => [path, new Set([...html.matchAll(/ id="([^"]+)"/g)].map(([, id]) => id))]))
  for (const { path, html } of rendered) {
    for (const [, target, anchor] of html.matchAll(/ href="(?:\/docs\/?([^"#?]*))?(?:\?[^"#]*)?(?:#([^"]*))?"/g)) {
      const page = target ?? path
      if (!ids.has(page) || (anchor && !ids.get(page).has(anchor))) throw new Error(`/docs/${path} links to missing /docs/${page}#${anchor ?? ''}`)
    }
  }

  await mkdir(join(out, 'pages'), { recursive: true })
  for (const { path, title, description, html } of rendered) {
    let page = fill(template, '<div id="root"></div>', `<div id="root">${html}</div>`)
    page = fill(page, /<title>.*<\/title>/, `<title>${escape(title)}</title>`)
    page = fill(page, /<meta name="description" content="[^"]*" \/>/, `<meta name="description" content="${escape(description)}" />`)
    const file = { '': 'index.html', 404: '404.html' }[path] ?? `pages/${path}.html`
    await writeFile(join(out, file), page)
  }
  console.log(`${rendered.length} pages written`)
} finally {
  await vite.close()
}
