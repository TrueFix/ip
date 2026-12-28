export interface List {
  operator: string
  covers: string
  addresses: string
  url: string
}

/** Every list behind the security flags. A test compares the URLs with the ones the updater downloads. */
export const securityLists: { flag: string; meaning: string; lists: List[] }[] = [
  {
    flag: 'security.tor',
    meaning: 'True when the address is an exit of the Tor network.',
    lists: [
      {
        operator: 'Tor Project',
        covers: 'Addresses that traffic leaves the Tor network from.',
        addresses: 'IPv4 only',
        url: 'https://check.torproject.org/torbulkexitlist',
      },
    ],
  },
  {
    flag: 'security.relay',
    meaning: 'True when the address is an exit of Apple’s iCloud Private Relay.',
    lists: [
      {
        operator: 'Apple',
        covers: 'Addresses that websites see when someone browses with Private Relay turned on. Many people share each one.',
        addresses: 'IPv4 and IPv6',
        url: 'https://mask-api.icloud.com/egress-ip-ranges.csv',
      },
    ],
  },
  {
    flag: 'security.hosting',
    meaning: 'True when the address is on any of these seven cloud company lists.',
    lists: [
      {
        operator: 'Amazon Web Services',
        covers: 'Address ranges of AWS. Blocks that customers bring to AWS are not on the list.',
        addresses: 'IPv4 and IPv6',
        url: 'https://ip-ranges.amazonaws.com/ip-ranges.json',
      },
      {
        operator: 'Microsoft Azure',
        covers: 'Address ranges of the public Azure cloud. The download on this page is replaced every week.',
        addresses: 'IPv4 and IPv6',
        url: 'https://www.microsoft.com/en-us/download/details.aspx?id=56519',
      },
      {
        operator: 'DigitalOcean',
        covers: 'Address ranges of DigitalOcean and where each one is used.',
        addresses: 'IPv4 and IPv6',
        url: 'https://www.digitalocean.com/geo/google.csv',
      },
      {
        operator: 'Google Cloud',
        covers: 'Address ranges that Google Cloud customers can use. Google’s own services, such as 8.8.8.8, are not on the list.',
        addresses: 'IPv4 and IPv6',
        url: 'https://www.gstatic.com/ipranges/cloud.json',
      },
      {
        operator: 'Linode',
        covers: 'Address ranges of Linode, now part of Akamai, and where each one is used.',
        addresses: 'IPv4 and IPv6',
        url: 'https://geoip.linode.com/',
      },
      {
        operator: 'Oracle Cloud',
        covers: 'Public address ranges of Oracle Cloud, for customers and for Oracle’s own services in it.',
        addresses: 'IPv4 and IPv6',
        url: 'https://docs.oracle.com/en-us/iaas/tools/public_ip_ranges.json',
      },
      {
        operator: 'Vultr',
        covers: 'Address ranges of Vultr and where each one is used. Published by its parent company, Constant.',
        addresses: 'IPv4 and IPv6',
        url: 'https://geofeed.constant.com/',
      },
    ],
  },
]
