import type { ReactNode } from 'react'
import type { Line } from '../content/fields'

export interface PageSection {
  id: string
  title: string
  body: ReactNode
  /** Draws the title as the start of this group's line. */
  line?: Line
}

export interface Page {
  /** The part of the URL after /docs/. Empty for the front page. */
  path: string
  label: string
  title: string
  description: string
  lead: ReactNode
  /** Shown between the introduction and the sections. */
  opening?: ReactNode
  /** Stays in view beside the sections on wide screens. */
  aside?: ReactNode
  sections: PageSection[]
}

export const hrefOf = (path: string) => (path ? `/docs/${path}` : '/docs')
