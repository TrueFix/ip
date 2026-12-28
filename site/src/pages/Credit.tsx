import { Code } from '../components/Code'
import { Prose, Table } from '../components/Text'
import type { Page } from './page'

export const credit: Page = {
  path: 'credit',
  label: 'Credit and licences',
  title: 'Credit and licences',
  description: 'What to show on your own site when you use the answers, and the licence of each source.',
  lead: <p>If you show answers to other people, credit the data providers and follow their terms.</p>,
  sections: [
    {
      id: 'notice',
      title: 'A notice to copy',
      body: (
        <>
          <Prose>
            <p>
              Put this on the pages that show results. It uses the wording that each provider asks for. Remove the ones that this
              service does not use.
            </p>
          </Prose>
          <Code title="Credit line" language="html">{`<p>
  <a href="https://db-ip.com/">IP Geolocation by DB-IP</a>.
  This product includes GeoLite Data created by MaxMind, available from
  <a href="https://www.maxmind.com/">https://www.maxmind.com</a>.
  IP address data powered by <a href="https://ipinfo.io/">IPinfo</a>.
</p>`}</Code>
        </>
      ),
    },
    {
      id: 'providers',
      title: 'Which providers to credit',
      body: (
        <>
          <Prose>
            <p>
              Each successful lookup names them in its <code>Link</code> header, so you can check what this service uses.
            </p>
          </Prose>
          <Code title="Show the header">{`curl -sI https://ip.example.com/8.8.8.8 | grep -i '^link:'`}</Code>
        </>
      ),
    },
    {
      id: 'licences',
      title: 'Licences',
      body: (
        <Table
          head={['Source', 'Licence and what it asks for']}
          rows={[
            [
              'DB-IP Lite',
              <>
                <a href="https://creativecommons.org/licenses/by/4.0/">CC BY 4.0</a>. Pages that show results must link to{' '}
                <a href="https://db-ip.com/">db-ip.com</a>.
              </>,
            ],
            [
              'MaxMind GeoLite2',
              <>
                <a href="https://www.maxmind.com/en/geolite2/eula">GeoLite licence agreement</a>. Credit MaxMind, and do not use the
                data to find a person, a household or a street address.
              </>,
            ],
            [
              'IPinfo Lite',
              <>
                <a href="https://creativecommons.org/licenses/by-sa/4.0/">CC BY-SA 4.0</a>. Link to{' '}
                <a href="https://ipinfo.io/">ipinfo.io</a>, and share adapted data under the same licence.
              </>,
            ],
            [
              'Country data',
              <>
                <a href="https://github.com/mledoze/countries">mledoze/countries</a>,{' '}
                <a href="https://opendatacommons.org/licenses/odbl/1-0/">ODbL 1.0</a>. The unmodified copy is at{' '}
                <a href="/country-data.json">/country-data.json</a>.
              </>,
            ],
            [
              'Timezone borders',
              <>
                <a href="https://www.openstreetmap.org/copyright">OpenStreetMap contributors</a>, ODbL 1.0.
              </>,
            ],
            [
              'Security lists',
              <>
                Published by <a href="/docs/security">nine operators</a> about their own networks. None of them states a separate
                licence for its list, so their own terms apply.
              </>,
            ],
            [
              'Flags',
              <>
                <a href="https://github.com/lipis/flag-icons">flag-icons</a>, MIT.
              </>,
            ],
            [
              'Region codes',
              <>
                <a href="https://github.com/wooorm/iso-3166">wooorm/iso-3166</a>, MIT.
              </>,
            ],
          ]}
        />
      ),
    },
  ],
}
