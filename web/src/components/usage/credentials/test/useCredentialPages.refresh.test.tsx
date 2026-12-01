// @vitest-environment happy-dom
import { act, useEffect } from 'react'
import { createRoot } from 'react-dom/client'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { useCredentialPages, CREDENTIAL_PAGES_REFRESH_INTERVAL_MS } from '../useCredentialPages'

globalThis.IS_REACT_ACT_ENVIRONMENT = true
afterEach(() => { vi.restoreAllMocks(); vi.useRealTimers(); window.localStorage.clear() })

describe('credential refresh ownership', () => {
  it.each([1, 2])('does not interrupt an awaited refresh for auth type %i', async (authType) => {
    vi.useFakeTimers()
    window.localStorage.clear()
    let latest: ReturnType<typeof useCredentialPages> | undefined
    function Harness() {
      const state = useCredentialPages({ enabledAuthFiles: authType === 1, enabledAiProviders: authType === 2 })
      useEffect(() => { latest = state }, [state])
      return null
    }
    const response = () => Response.json({ identities: [], total_count: 0, total_pages: 0, type_counts: [] })
    let finish: (value: Response) => void = () => {}
    let awaitedSignal: AbortSignal | undefined
    let calls = 0
    const fetchMock = vi.spyOn(globalThis, 'fetch').mockImplementation(async (_url, options) => {
      calls += 1
      if (calls === 2) {
        awaitedSignal = options?.signal ?? undefined
        return new Promise<Response>(resolve => { finish = resolve })
      }
      return response()
    })
    const host = document.createElement('div')
    document.body.appendChild(host)
    const root = createRoot(host)
    try {
      await act(async () => root.render(<Harness />))
      let pending: Promise<void> | undefined
      await act(async () => { pending = latest!.refresh() })
      await act(async () => vi.advanceTimersByTimeAsync(CREDENTIAL_PAGES_REFRESH_INTERVAL_MS))
      const interrupted = awaitedSignal?.aborted
      const requestCount = fetchMock.mock.calls.length
      await act(async () => { finish(response()); await pending })
      expect(interrupted).toBe(false)
      expect(requestCount).toBe(2)
      await act(async () => vi.advanceTimersByTimeAsync(CREDENTIAL_PAGES_REFRESH_INTERVAL_MS))
      expect(fetchMock).toHaveBeenCalledTimes(3)
    } finally {
      await act(async () => root.unmount())
      host.remove()
    }
  })
})
