import { Code } from '../components/Code'
import { Prose, Status, Table } from '../components/Text'
import type { Page } from './page'

export const requests: Page = {
  path: 'requests',
  label: 'Make a request',
  title: 'Make a request',
  description: 'Which addresses you can send, how to look up your own, and what comes back with the answer.',
  lead: <p>Send one address per request, in the path. There are no parameters and no API key.</p>,
  sections: [
    {
      id: 'addresses',
      title: 'Addresses you can send',
      body: (
        <Table
          head={['You send', 'Result', 'What happens']}
          rows={[
            [<code>8.8.8.8</code>, <Status code={200} />, 'IPv4 is looked up as it is.'],
            [
              <code>2001:4860:4860::8888</code>,
              <Status code={200} />,
              'IPv6 can be short or written out in full. The answer always has the short form.',
            ],
            [
              <code>::ffff:8.8.8.8</code>,
              <Status code={200} />,
              <>
                IPv4 written as IPv6 is looked up as <code>8.8.8.8</code>.
              </>,
            ],
            [
              <code>192.168.1.1</code>,
              <Status code={400} />,
              <>
                <code>reserved_ip</code>. Private, local and reserved addresses are not on the public internet, so they have no
                location.
              </>,
            ],
            [
              <code>example.com</code>,
              <Status code={400} />,
              <>
                <code>invalid_ip</code>. Names are not looked up. Find the address of the name yourself and send that.
              </>,
            ],
            [
              <code>[2001:4860:4860::8888]</code>,
              <Status code={400} />,
              <>
                <code>invalid_ip</code>. Leave out the brackets that URLs put around IPv6.
              </>,
            ],
            [
              <code>08.8.8.8</code>,
              <Status code={400} />,
              <>
                <code>invalid_ip</code>. Leading zeros are refused, because some systems read them as a different number.
              </>,
            ],
            [
              <code>8.8.8.0/24</code>,
              <Status code={404} />,
              <>
                <code>not_found</code>. Send a single address. A whole block cannot be looked up at once.
              </>,
            ],
          ]}
        />
      ),
    },
    {
      id: 'own-address',
      title: 'Your own address',
      body: (
        <>
          <Prose>
            <p>Leave the address out to look up whoever is asking.</p>
          </Prose>
          <Code title="Look up the caller">{`curl https://ip.example.com/

# With both IPv4 and IPv6, choose which address to use
curl -4 https://ip.example.com/
curl -6 https://ip.example.com/`}</Code>
          <Prose>
            <ul>
              <li>
                <strong>On a server, this is the server’s address.</strong> To look up a visitor, send the visitor’s address
                instead.
              </li>
              <li>
                <strong>On your own network, this can fail.</strong> The service then sees a private address and answers{' '}
                <code>reserved_ip</code>.
              </li>
              <li>
                <strong>
                  <code>-6</code> needs IPv6 on both sides.
                </strong>{' '}
                It fails when your connection or this service has none.
              </li>
            </ul>
          </Prose>
        </>
      ),
    },
    {
      id: 'browser',
      title: 'From a web page',
      body: (
        <>
          <Prose>
            <p>
              JavaScript on any website can call every endpoint, unless the operator has restricted it. A request without an
              address comes from the visitor’s browser, so the answer describes the visitor.
            </p>
          </Prose>
          <Code title="In the browser" language="js">{`const response = await fetch('https://ip.example.com/')
const visitor = await response.json()

if (visitor.success) {
  console.log(visitor.country_code)
}`}</Code>
        </>
      ),
    },
    {
      id: 'headers',
      title: 'Response headers',
      body: (
        <Table
          head={['Header', 'What it tells you']}
          rows={[
            [
              <code>Link</code>,
              <>
                The data providers to credit for this answer. See <a href="/docs/credit">Credit and licences</a>.
              </>,
            ],
            [
              <code>Server-Timing</code>,
              'How long the lookup took on the server, in milliseconds: in total and for each data source.',
            ],
            [
              <code>Cache-Control</code>,
              <>
                <code>no-store</code>, so browsers and proxies do not keep lookups. Your own program can keep them, apart from the
                timezone fields other than <code>timezone.id</code>, which are worked out for each request.
              </>,
            ],
            [
              <code>Content-Type</code>,
              <>
                <code>application/json; charset=utf-8</code> for answers and for errors.
              </>,
            ],
          ]}
        />
      ),
    },
  ],
}
