import { Prose } from '../components/Text'
import { fieldGroups, type Line } from '../content/fields'
import type { Page } from './page'

const lines = fieldGroups.filter(({ line }) => line !== 'request')

const sources: { name: string; url: string; gives: string; feeds: Line[] }[] = [
  {
    name: 'DB-IP Lite',
    url: 'https://db-ip.com/db/lite.php',
    gives: 'Places and networks. Used alone, or to fill gaps when the operator has added MaxMind.',
    feeds: ['location', 'connection'],
  },
  {
    name: 'MaxMind GeoLite2',
    url: 'https://dev.maxmind.com/geoip/geolite2-free-geolocation-data/',
    gives: 'Places, networks and timezones, when the operator has added it.',
    feeds: ['location', 'connection', 'timezone'],
  },
  {
    name: 'IPinfo Lite',
    url: 'https://ipinfo.io/lite',
    gives: 'Network operator and domain, when the operator has added it.',
    feeds: ['connection'],
  },
  {
    name: 'ISO 3166-2 codes',
    url: 'https://github.com/wooorm/iso-3166',
    gives: 'Region codes that a provider leaves out.',
    feeds: ['location'],
  },
  {
    name: 'OpenStreetMap',
    url: 'https://github.com/evansiroky/timezone-boundary-builder',
    gives: 'Timezone borders, to find a missing timezone from the coordinates.',
    feeds: ['timezone'],
  },
  {
    name: 'IANA timezone database',
    url: 'https://www.iana.org/time-zones',
    gives: 'Offsets, abbreviations and daylight saving.',
    feeds: ['timezone'],
  },
  {
    name: 'mledoze/countries',
    url: 'https://github.com/mledoze/countries',
    gives: 'Capitals, borders, currencies and calling codes.',
    feeds: ['country'],
  },
  {
    name: 'flag-icons',
    url: 'https://github.com/lipis/flag-icons',
    gives: 'Flag images.',
    feeds: ['country'],
  },
  {
    name: 'Nine security lists',
    url: '/docs/security',
    gives: 'Tor exits, Private Relay exits and cloud addresses.',
    feeds: ['security'],
  },
]

/** Sources down the side, field groups as lines, and a ring where one feeds the other. */
function SourceMap() {
  return (
    <table className="network w-full border-separate border-spacing-0 text-left">
      <thead>
        <tr>
          <th scope="col">
            <span className="sr-only">Source</span>
          </th>
          {lines.map(({ line, title }) => (
            <th key={line} scope="col" className={`line-${line}`}>
              <span className="pill">{title}</span>
            </th>
          ))}
        </tr>
      </thead>
      <tbody>
        {sources.map(({ name, url, gives, feeds }, row) => (
          <tr key={name}>
            <th scope="row">
              <a className="link font-semibold" href={url}>
                {name}
              </a>
              <p className="mt-0.5 max-w-[44ch] font-normal text-soft">{gives}</p>
            </th>
            {lines.map(({ line, title }) => {
              const last = sources.findLastIndex((source) => source.feeds.includes(line))
              const reach = row < last ? 'passes' : row === last ? 'ends' : ''
              return (
                <td key={line} className={`line-${line} ${reach}`}>
                  {feeds.includes(line) && (
                    <span className="station">
                      <span className="sr-only">{title}</span>
                    </span>
                  )}
                </td>
              )
            })}
          </tr>
        ))}
      </tbody>
    </table>
  )
}

export const data: Page = {
  path: 'data',
  label: 'Sources and accuracy',
  title: 'Sources and accuracy',
  description: 'Where each part of an answer comes from, how far to trust it and how often it changes.',
  lead: <p>Answers come from data stored on this server. A lookup never contacts another company.</p>,
  sections: [
    {
      id: 'sources',
      title: 'What comes from where',
      body: (
        <div className="@container">
          <SourceMap />
        </div>
      ),
    },
    {
      id: 'accuracy',
      title: 'How accurate it is',
      body: (
        <Prose>
          <ul>
            <li>
              <strong>Places are estimates.</strong> A VPN, a mobile network or an address used in many places at once can point
              to a data centre instead of the person.
            </li>
            <li>
              <strong>Coordinates mark an area.</strong> They are often the middle of a city or region. When{' '}
              <code>accuracy_radius</code> has a value, the address is likely to be within that many kilometres.
            </li>
            <li>
              <strong>Never use a place to find a person or a home.</strong> The data is not precise enough, and MaxMind’s terms
              forbid it.
            </li>
            <li>
              <strong>The organisation may not be the internet provider.</strong> It is whoever owns the network’s number (ASN).
            </li>
            <li>
              <strong>The registered country can differ.</strong> <code>registered_country</code> is where the address block is
              registered, not where it is used.
            </li>
          </ul>
        </Prose>
      ),
    },
    {
      id: 'updates',
      title: 'How often it changes',
      body: (
        <Prose>
          <p>
            This service normally checks for new data once a day. The providers decide when there is any: DB-IP publishes its free
            data once a month, and MaxMind, IPinfo and the security lists change more often.
          </p>
          <p>
            Offsets, daylight saving and local times do not wait for an update. They are worked out when you ask.
          </p>
        </Prose>
      ),
    },
    {
      id: 'left-out',
      title: 'What is left out',
      body: (
        <Prose>
          <ul>
            <li>
              <strong>Postal codes</strong>, on purpose. They suggest more precision than the data has.
            </li>
            <li>
              <strong>VPN and proxy detection.</strong> The security flags only repeat what operators publish themselves.
            </li>
            <li>
              <strong>Names, street addresses and phone numbers.</strong> An IP address does not reveal them.
            </li>
          </ul>
        </Prose>
      ),
    },
  ],
}
