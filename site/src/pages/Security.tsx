import { Code } from '../components/Code'
import { Prose, Table, WebAddress } from '../components/Text'
import { securityLists } from '../content/lists'
import type { Page } from './page'

function Lists() {
  return (
    <div className="line-security space-y-10">
      {securityLists.map(({ flag, meaning, lists }) => (
        <div key={flag}>
          <h3 className="pill font-mono">{flag}</h3>
          <div className="stops">
            <p className="beside text-soft">{meaning}</p>
            {lists.map(({ operator, covers, addresses, url }) => (
              <div key={url} className="gap-x-8 md:grid md:grid-cols-[13rem_minmax(0,1fr)]">
                <div>
                  <h4 className="font-semibold">{operator}</h4>
                  <p className="text-[0.9375rem] text-dim">{addresses}</p>
                </div>
                <div>
                  <p className="max-w-[60ch] text-soft">{covers}</p>
                  <WebAddress url={url} />
                </div>
              </div>
            ))}
          </div>
        </div>
      ))}
    </div>
  )
}

export const security: Page = {
  path: 'security',
  label: 'Security lists',
  title: 'Security lists',
  description: 'All nine public lists behind security.tor, security.relay and security.hosting, with links.',
  lead: (
    <p>
      The three security flags say whether an address is on a list that its operator publishes. There are nine lists, and these
      are all of them.
    </p>
  ),
  sections: [
    { id: 'sources', title: 'Where each flag comes from', body: <Lists /> },
    {
      id: 'values',
      title: 'What the values mean',
      body: (
        <Table
          head={['Value', 'Meaning']}
          rows={[
            [<code>true</code>, 'The address was on the list at the last update.'],
            [
              <code>false</code>,
              'The address was on none of the lists for that flag. This is not an all-clear, because the lists are not complete.',
            ],
            [
              <code>null</code>,
              <>
                No list covers the address. <code>security.tor</code> is always null for IPv6, because the Tor Project only lists
                IPv4 addresses. All three are null when the operator has turned the lists off.
              </>,
            ],
          ]}
        />
      ),
    },
    {
      id: 'limits',
      title: 'What the lists miss',
      body: (
        <Prose>
          <ul>
            <li>
              <strong>Most VPNs and proxies.</strong> They publish no list, so there is no flag for them.
            </li>
            <li>
              <strong>Every other hosting company.</strong> A server at a company that is not named above is <code>false</code>.
            </li>
            <li>
              <strong>Addresses that customers bring along.</strong> A company can use its own addresses in a cloud, and the cloud
              may not list them.
            </li>
            <li>
              <strong>The person behind the address.</strong> One Private Relay address serves many people, and a company’s web
              traffic can leave through a cloud. Use the flags as a hint, never as the only reason to block someone.
            </li>
          </ul>
        </Prose>
      ),
    },
    {
      id: 'updates',
      title: 'When the lists change',
      body: (
        <Prose>
          <p>
            This service downloads the lists again each time it updates its databases, normally once a day. Until then it keeps
            using the copy it has, so a new Tor exit can be missing for a while. When a list cannot be downloaded, the last good
            copy stays in use.
          </p>
          <p>
            Lookups only read these copies. The operators never learn which addresses you look up.
          </p>
        </Prose>
      ),
    },
    {
      id: 'check',
      title: 'Check an address yourself',
      body: (
        <>
          <Prose>
            <p>All nine lists are public, so you can compare any answer with its source.</p>
          </Prose>
          <Code title="Is this a Tor exit?">{`# Prints the address if the Tor Project lists it
curl -s https://check.torproject.org/torbulkexitlist | grep -Fx 171.25.193.25`}</Code>
          <Code title="Which AWS block is this in?" language="py">{`import ipaddress
import requests

address = ipaddress.ip_address("3.5.140.1")
ranges = requests.get("https://ip-ranges.amazonaws.com/ip-ranges.json", timeout=10).json()

for block in ranges["prefixes"]:
    if address in ipaddress.ip_network(block["ip_prefix"]):
        print(block["ip_prefix"], block["service"], block["region"])`}</Code>
          <Prose>
            <p>Programs can read the same nine links from this service:</p>
          </Prose>
          <Code title="The links as JSON">{`curl -s https://ip.example.com/docs | jq .security_lists`}</Code>
        </>
      ),
    },
  ],
}
