import { Code } from '../components/Code'
import { Prose, Status, Table } from '../components/Text'
import type { Page } from './page'

const codes: [code: string, status: number, meaning: string][] = [
  ['invalid_ip', 400, 'That is not an IPv4 or IPv6 address. Send one address without a name, port or brackets.'],
  ['reserved_ip', 400, 'The address is private, local or reserved, so it has no location.'],
  ['invalid_client_ip', 400, 'The proxy in front of the service sent a client address it cannot read. Tell the operator.'],
  ['invalid_origin', 400, 'The service does not answer to the hostname you used. Check the URL.'],
  ['ip_not_found', 404, 'There is no record for this address.'],
  ['not_found', 404, 'The path or flag does not exist. An address with a block size, such as /24, also ends up here.'],
  ['method_not_allowed', 405, 'Use GET, HEAD or OPTIONS.'],
  ['internal_error', 500, 'The lookup failed unexpectedly. Try once more.'],
  ['unavailable', 503, 'The service is still loading its databases. Try again in a few minutes.'],
]

export const errors: Page = {
  path: 'errors',
  label: 'Errors',
  title: 'Errors',
  description: 'Every error code, what causes it and whether to try again.',
  lead: (
    <p>
      Errors are JSON too. <code>success</code> is false, and <code>code</code> says what went wrong.
    </p>
  ),
  sections: [
    {
      id: 'shape',
      title: 'What an error looks like',
      body: (
        <>
          <Prose>
            <p>
              Use <code>code</code> in your program, because it stays the same. The <code>message</code> is for people, and its
              wording can change.
            </p>
          </Prose>
          <Code title="Asking for a private address" language="http">{`HTTP/1.1 400 Bad Request
Content-Type: application/json; charset=utf-8

{
    "success": false,
    "code": "reserved_ip",
    "message": "Reserved or non-public IP address"
}`}</Code>
        </>
      ),
    },
    {
      id: 'codes',
      title: 'All codes',
      body: (
        <Table
          head={['Code', 'Status', 'What to do']}
          rows={codes.map(([code, status, meaning]) => [<code>{code}</code>, <Status code={status} />, meaning])}
        />
      ),
    },
    {
      id: 'handling',
      title: 'Handle errors in a program',
      body: (
        <>
          <Prose>
            <p>
              Only <code>500</code> and <code>503</code> are worth another try. The others give the same answer until you change
              the request.
            </p>
          </Prose>
          <Code title="JavaScript" language="js">{`async function lookUp(address, attempts = 3) {
  const response = await fetch(\`https://ip.example.com/\${address}\`)
  const answer = await response.json()
  if (answer.success) return answer

  if (response.status >= 500 && attempts > 1) {
    await new Promise((resolve) => setTimeout(resolve, 2000))
    return lookUp(address, attempts - 1)
  }
  if (answer.code === 'ip_not_found') return null
  throw new Error(answer.code)
}

console.log(await lookUp('8.8.8.8'))`}</Code>
        </>
      ),
    },
  ],
}
