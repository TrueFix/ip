import { Code } from '../components/Code'
import { Prose } from '../components/Text'
import type { Page } from './page'

export const examples: Page = {
  path: 'examples',
  label: 'Examples',
  title: 'Examples',
  description: 'Short programs for common jobs: a visitor’s place, local times, EU notices, sign-up checks and address lists.',
  lead: <p>Short programs for common jobs. Each one still works when a value is missing or a lookup fails.</p>,
  sections: [
    {
      id: 'visitor',
      title: 'Show where a visitor is',
      body: (
        <>
          <Prose>
            <p>
              The request comes from the visitor’s browser, so no address is needed. The line stays hidden when the country is
              unknown. The place is an estimate, so let people correct it if it matters.
            </p>
          </Prose>
          <Code title="Web page" language="html">{`<p id="place" hidden></p>
<script type="module">
  const response = await fetch('https://ip.example.com/')
  const visitor = await response.json()

  if (visitor.success && visitor.country) {
    const place = document.querySelector('#place')
    const flag = new Image(24, 18)
    flag.src = visitor.flag.img
    flag.alt = ''
    place.append(flag, ' ', [visitor.city, visitor.country].filter(Boolean).join(', '))
    place.hidden = false
  }
</script>`}</Code>
        </>
      ),
    },
    {
      id: 'local-time',
      title: 'Show a time where the address is',
      body: (
        <>
          <Prose>
            <p>
              Use <code>timezone.id</code> for any date other than now. <code>timezone.offset</code> is only right at the moment
              you ask, because daylight saving can change it.
            </p>
          </Prose>
          <Code title="JavaScript" language="js">{`const response = await fetch('https://ip.example.com/8.8.8.8')
const data = await response.json()

const opening = new Date('2027-07-15T16:00:00Z')
const text = opening.toLocaleString('en-GB', {
  dateStyle: 'full',
  timeStyle: 'short',
  timeZone: data.timezone?.id ?? 'UTC',
})

console.log(text)`}</Code>
        </>
      ),
    },
    {
      id: 'eu',
      title: 'Decide whether to show an EU notice',
      body: (
        <>
          <Prose>
            <p>
              <code>is_eu</code> has three values. Treat <code>null</code> like <code>true</code>, so that people whose country
              is unknown still see the notice.
            </p>
          </Prose>
          <Code title="JavaScript" language="js">{`async function needsNotice() {
  try {
    const response = await fetch('https://ip.example.com/')
    const visitor = await response.json()
    return visitor.is_eu !== false
  } catch {
    return true // No answer, so be careful.
  }
}

console.log(await needsNotice())`}</Code>
        </>
      ),
    },
    {
      id: 'sign-up',
      title: 'Ask for an extra check at sign-up',
      body: (
        <>
          <Prose>
            <p>
              Use the security flags to ask for one more step, such as confirming an email address. Do not block people with them:
              the flags miss most VPNs, and ordinary people use Tor and cloud addresses too.{' '}
              <a href="/docs/security">Security lists</a> explains what they cover.
            </p>
          </Prose>
          <Code title="Python" language="py">{`import requests


def needs_extra_check(address):
    try:
        answer = requests.get(f"https://ip.example.com/{address}", timeout=3).json()
    except requests.RequestException:
        return False  # A failed lookup should not stop anyone signing up.
    flags = answer.get("security", {})
    return flags.get("tor") is True or flags.get("hosting") is True


print(needs_extra_check("171.25.193.25"))`}</Code>
        </>
      ),
    },
    {
      id: 'list',
      title: 'Add countries to a list of addresses',
      body: (
        <>
          <Prose>
            <p>
              Put one address on each line of <code>addresses.txt</code>. The last column has the error code when an address could
              not be looked up. This needs{' '}
              <a href="https://jqlang.org/">
                <code>jq</code>
              </a>
              .
            </p>
          </Prose>
          <Code title="Shell">{`while read -r ip; do
  curl -s "https://ip.example.com/$ip" |
    jq -r --arg ip "$ip" '[$ip, .country_code, .city, .connection.org, .code] | @csv'
done < addresses.txt > places.csv`}</Code>
        </>
      ),
    },
  ],
}
