import { CodeTabs } from '../components/Code'
import { LineMap } from '../components/LineMap'
import { PageList } from '../components/Shell'
import { Prose } from '../components/Text'
import type { Page } from './page'

export const overview: Page = {
  path: '',
  label: 'Overview',
  title: 'Look up any public IP address',
  description: 'Try a lookup and make your first request.',
  lead: (
    <p>
      Send an address and get its location, network, timezone, country facts and security flags back as JSON. No sign-up
      and no API key.
    </p>
  ),
  opening: <LineMap />,
  sections: [
    {
      id: 'first-request',
      title: 'Make your first request',
      body: (
        <>
          <Prose>
            <p>
              Put a public IPv4 or IPv6 address after the slash, or leave it out to look up your own. Check{' '}
              <code>success</code> first, then allow for <code>null</code>: a value that is not known is never guessed.
            </p>
          </Prose>
          <CodeTabs
            label="Example language"
            tabs={[
              {
                name: 'curl',
                language: 'sh',
                source: `# One address
curl https://ip.example.com/8.8.8.8

# IPv6 works the same way
curl https://ip.example.com/2001:4860:4860::8888

# Your own address
curl https://ip.example.com/`,
              },
              {
                name: 'JavaScript',
                language: 'js',
                source: `const response = await fetch('https://ip.example.com/8.8.8.8')
const data = await response.json()

if (!data.success) {
  throw new Error(\`\${data.code}: \${data.message}\`)
}

console.log(data.city ?? 'Unknown city', data.connection.org)`,
              },
              {
                name: 'Python',
                language: 'py',
                source: `import requests

response = requests.get("https://ip.example.com/8.8.8.8", timeout=5)
data = response.json()

if not data["success"]:
    raise RuntimeError(f"{data['code']}: {data['message']}")

print(data["city"] or "Unknown city", data["connection"]["org"])`,
              },
              {
                name: 'PHP',
                language: 'php',
                source: `<?php
// ignore_errors keeps the JSON of failed lookups readable.
$options = ['http' => ['timeout' => 5, 'ignore_errors' => true]];
$json = file_get_contents('https://ip.example.com/8.8.8.8', false, stream_context_create($options));
$data = $json ? json_decode($json, true) : null;

if (empty($data['success'])) {
    throw new RuntimeException($data['message'] ?? 'No answer');
}

echo $data['city'] ?? 'Unknown city', ' ', $data['connection']['org'], PHP_EOL;`,
              },
              {
                name: 'Go',
                language: 'go',
                source: `package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

func main() {
	resp, err := http.Get("https://ip.example.com/8.8.8.8")
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()

	var data struct {
		Success bool    \`json:"success"\`
		Code    string  \`json:"code"\`
		City    *string \`json:"city"\` // nil when unknown
	}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		log.Fatal(err)
	}
	if !data.Success {
		log.Fatal(data.Code)
	}
	if data.City != nil {
		fmt.Println(*data.City)
	}
}`,
              },
            ]}
          />
        </>
      ),
    },
    { id: 'pages', title: 'All pages', body: <PageList /> },
  ],
}
