import type { ReactNode } from 'react'
import { Code } from '../components/Code'
import { Prose } from '../components/Text'
import { useOrigin } from '../lib/origin'
import type { Page } from './page'

function Endpoint({ path, children }: { path: string; children: ReactNode }) {
  return (
    <>
      <p className="panel dark-edge inline-block rounded-lg border border-transparent px-4 py-2 font-mono font-semibold break-all">
        <span className="text-connection">GET</span> {path}
      </p>
      {children}
    </>
  )
}

const flags = [
  ['in', 'India'],
  ['us', 'United States'],
  ['br', 'Brazil'],
  ['jp', 'Japan'],
  ['za', 'South Africa'],
  ['de', 'Germany'],
]

function Flags() {
  const origin = useOrigin()
  return (
    <ul className="flex flex-wrap gap-5">
      {flags.map(([code, name]) => (
        <li key={code} className="text-[0.9375rem] text-dim">
          <img
            src={`${origin}/flags/${code}.svg`}
            alt={`Flag of ${name}`}
            loading="lazy"
            width="80"
            height="60"
            className="mb-1.5 h-15 w-20 rounded-sm border border-edge"
          />
          <code>{code}.svg</code>
        </li>
      ))}
    </ul>
  )
}

export const endpoints: Page = {
  path: 'endpoints',
  label: 'Endpoints',
  title: 'Endpoints',
  description: 'All six paths: lookups, flags, the country data, a health check and these docs.',
  lead: (
    <p>
      There are six paths. All of them are read-only, need no key and accept <code>GET</code>, <code>HEAD</code> and{' '}
      <code>OPTIONS</code>.
    </p>
  ),
  sections: [
    {
      id: 'lookup',
      title: 'Look up an address',
      body: (
        <Endpoint path="/<ip>">
          <Prose>
            <p>
              Answers with everything known about a public IPv4 or IPv6 address. <a href="/docs/response">Response fields</a>{' '}
              describes each value, and <a href="/docs/requests">Make a request</a> lists the forms an address can take.
            </p>
          </Prose>
          <Code title="Example">{`curl https://ip.example.com/8.8.8.8`}</Code>
        </Endpoint>
      ),
    },
    {
      id: 'own',
      title: 'Look up the caller',
      body: (
        <Endpoint path="/">
          <Prose>
            <p>The same answer for the address that the request came from.</p>
          </Prose>
          <Code title="Example">{`curl https://ip.example.com/`}</Code>
        </Endpoint>
      ),
    },
    {
      id: 'flags',
      title: 'Country flags',
      body: (
        <Endpoint path="/flags/<country>.svg">
          <Prose>
            <p>
              An SVG image, four wide by three high. Use the lowercase two-letter country code. Lookups already have the full URL
              in <code>flag.img</code>. Browsers may keep a flag for a day.
            </p>
          </Prose>
          <Flags />
          <Code title="Example" language="html">{`<img src="https://ip.example.com/flags/in.svg" alt="India" width="40" height="30">`}</Code>
        </Endpoint>
      ),
    },
    {
      id: 'country-data',
      title: 'Country data',
      body: (
        <Endpoint path="/country-data.json">
          <Prose>
            <p>
              The complete data set behind the capital, borders, currency and calling code, about 1.4 MB. It is an unmodified copy
              of <a href="https://github.com/mledoze/countries">mledoze/countries</a>, shared under the same licence, ODbL 1.0.
            </p>
          </Prose>
          <Code title="The capital of India">{`curl -s https://ip.example.com/country-data.json |
  jq -r '.[] | select(.cca2 == "IN") | .capital[0]'`}</Code>
        </Endpoint>
      ),
    },
    {
      id: 'health',
      title: 'Health check',
      body: (
        <Endpoint path="/healthz">
          <Prose>
            <p>
              Answers <code>200</code> when lookups work, and <code>503</code> with the code <code>unavailable</code> while the
              databases are loading. Use it for monitoring.
            </p>
          </Prose>
          <Code title="Example">{`curl -i https://ip.example.com/healthz`}</Code>
        </Endpoint>
      ),
    },
    {
      id: 'docs',
      title: 'These docs',
      body: (
        <Endpoint path="/docs">
          <Prose>
            <p>
              Browsers get this website. Other programs get JSON with the version, the data sources and the links of all{' '}
              <a href="/docs/security">security lists</a>.
            </p>
          </Prose>
          <Code title="Which version is running?">{`curl -s https://ip.example.com/docs | jq -r .build.version`}</Code>
        </Endpoint>
      ),
    },
  ],
}
