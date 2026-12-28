import { Code } from '../components/Code'
import { LookupBar, LookupProblem, LookupStatus } from '../components/LookupBar'
import { FieldList, JsonPanel } from '../components/Response'
import { Prose } from '../components/Text'
import { fieldGroups, type Line } from '../content/fields'
import types from '../content/types.ts?raw'
import type { Page } from './page'

const ids: Record<Line, string> = {
  request: 'request',
  location: 'location',
  connection: 'connection',
  timezone: 'timezone',
  country: 'country-facts',
  security: 'security',
}

export const response: Page = {
  path: 'response',
  label: 'Response fields',
  title: 'Response fields',
  description: 'What each field means, its type and when it is null, beside a live answer.',
  lead: (
    <p>
      Every answer has the same fields in the same order. A value that is not known is <code>null</code>, never a guess.{' '}
      <span className="hidden xl:inline">Point at a field to find it in the JSON.</span>
    </p>
  ),
  opening: (
    <div className="@container mt-8 mb-10">
      <LookupBar />
      <div aria-live="polite" className="mt-3 text-[0.9375rem] text-dim">
        <LookupStatus />
        <LookupProblem />
      </div>
    </div>
  ),
  aside: <JsonPanel />,
  sections: [
    ...fieldGroups.map(({ line, title, fields }) => ({
      id: ids[line],
      title,
      line,
      body: (
        <>
          <FieldList fields={fields} line={line} />
          {line === 'security' && (
            <p className="prose mt-5">
              <a href="/docs/security">Security lists</a> names every list behind these three flags.
            </p>
          )}
        </>
      ),
    })),
    {
      id: 'missing',
      title: 'Missing values',
      body: (
        <Prose>
          <ul>
            <li>
              <strong>
                <code>null</code>
              </strong>{' '}
              means that the value is not known. Any field marked “or null” can have it.
            </li>
            <li>
              <strong>
                <code>""</code>
              </strong>{' '}
              only appears in <code>borders</code>, for a country without land borders.
            </li>
            <li>
              <strong>
                <code>"success": true</code>
              </strong>{' '}
              means that there is a record for the address. It does not mean that every field has a value.
            </li>
            <li>
              <strong>New fields can appear</strong> in a later version, so ignore names you do not know.
            </li>
          </ul>
        </Prose>
      ),
    },
    {
      id: 'types',
      title: 'Types for TypeScript',
      body: (
        <>
          <Prose>
            <p>
              After you check <code>answer.success</code>, TypeScript knows whether you have a lookup or an error.
            </p>
          </Prose>
          <Code title="types.ts" language="ts">
            {types}
          </Code>
        </>
      ),
    },
  ],
}
