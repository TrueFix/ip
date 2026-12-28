import { StrictMode } from 'react'
import { createRoot, hydrateRoot } from 'react-dom/client'
import { App, pageAt } from './App'
import './styles.css'

const root = document.getElementById('root')!
const page = pageAt(location.pathname.slice(import.meta.env.BASE_URL.length))
const app = (
  <StrictMode>
    <App page={page} />
  </StrictMode>
)

// Built pages already contain their HTML; the dev server starts empty.
if (root.hasChildNodes()) hydrateRoot(root, app)
else createRoot(root).render(app)
