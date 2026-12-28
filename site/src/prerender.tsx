import { StrictMode } from 'react'
import { renderToString } from 'react-dom/server'
import { App, notFound } from './App'
import { pages } from './pages'

export const rendered = [...pages, notFound].map((page) => ({
  path: page.path,
  title: page.path ? `${page.title} | myip docs` : 'myip docs: IP lookup API',
  description: page.path ? page.description : 'myip is an API that returns the location, network and timezone of any public IP address.',
  html: renderToString(
    <StrictMode>
      <App page={page} />
    </StrictMode>,
  ),
}))
