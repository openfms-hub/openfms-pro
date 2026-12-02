export const DEFAULT_SDK_TIMEOUT_MS = 10_000

export type SdkLoadFailure = 'timeout' | 'load'

export class SdkLoadError extends Error {
  readonly reason: SdkLoadFailure

  constructor(reason: SdkLoadFailure) {
    // The URL is deliberately left out: it carries the browser key.
    super(`map sdk ${reason}`)
    this.name = 'SdkLoadError'
    this.reason = reason
  }
}

const scripts = new Map<string, Promise<void>>()

// Injects a <script> once per page for a given URL. A failed or timed-out load is
// forgotten so a later call can retry; a successful load stays cached.
export function loadScriptOnce(url: string, timeoutMs: number = DEFAULT_SDK_TIMEOUT_MS): Promise<void> {
  const existing = scripts.get(url)
  if (existing) return existing

  const promise = new Promise<void>((resolve, reject) => {
    const script = document.createElement('script')
    script.async = true
    script.src = url

    const settle = () => {
      window.clearTimeout(timer)
      script.onload = null
      script.onerror = null
    }
    const fail = (reason: SdkLoadFailure) => {
      settle()
      script.remove()
      scripts.delete(url)
      reject(new SdkLoadError(reason))
    }

    const timer = window.setTimeout(() => fail('timeout'), timeoutMs)
    script.onload = () => {
      settle()
      resolve()
    }
    script.onerror = () => fail('load')
    document.head.appendChild(script)
  })
  scripts.set(url, promise)
  return promise
}

// Discard a loader whose bootstrap script finished but whose vendor readiness callback
// never fired. Removing it lets a later attempt use a fresh callback and script.
export function forgetSdkScript(url: string) {
  scripts.delete(url)
  document.querySelectorAll('script[src]').forEach(script => {
    if ((script as HTMLScriptElement).src === url) script.remove()
  })
}

export function resetSdkLoaderForTests() {
  scripts.clear()
}
