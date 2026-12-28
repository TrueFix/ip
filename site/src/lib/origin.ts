import { useSyncExternalStore } from 'react'

/** Stands for this server in the built pages. The API replaces it with its own address. */
export const EXAMPLE_ORIGIN = 'https://ip.example.com'

const served =
  typeof document === 'undefined' ? EXAMPLE_ORIGIN : (document.documentElement.dataset.origin ?? EXAMPLE_ORIGIN)

// The API serves the built pages itself; the dev server does not.
export const apiOrigin = () => (import.meta.env.DEV ? 'http://127.0.0.1:8080' : location.origin)

const unchanging = () => () => {}

export function useOrigin(): string {
  return useSyncExternalStore(unchanging, apiOrigin, () => served)
}
