import { credit } from './Credit'
import { data } from './Data'
import { endpoints } from './Endpoints'
import { errors } from './Errors'
import { examples } from './Examples'
import { overview } from './Overview'
import type { Page } from './page'
import { requests } from './Requests'
import { response } from './Response'
import { security } from './Security'

export const groups: { title: string; pages: Page[] }[] = [
  { title: 'Start', pages: [overview, requests, examples] },
  { title: 'Reference', pages: [response, security, errors, endpoints] },
  { title: 'Data', pages: [data, credit] },
]

export const pages = groups.flatMap((group) => group.pages)
