import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { act, renderHook } from '@testing-library/react'
import { useWebSocket, useRealtimePositions } from '../../hooks/useWebSocket'
import type { DevicePosition } from '../../types'

/* ------------------------------------------------------------------ *
 * Mock WebSocket
 *
 * The hook calls `new WebSocket(url)`. We stub the global WebSocket
 * constructor with a minimal class implementation that:
 *   - records the url it was constructed with
 *   - keeps a reference to every instance (and the most recent one) so
 *     tests can drive onopen / onclose / onmessage manually
 *   - tracks close() calls so cleanup assertions can verify the socket
 *     was torn down
 * ------------------------------------------------------------------ */

interface MockWSInstance extends WebSocket {
  url: string
  __closed: boolean
  __sent: string[]
}

class MockWebSocket {
  static instances: MockWSInstance[] = []
  static last: MockWSInstance | null = null

  static reset() {
    MockWebSocket.instances = []
    MockWebSocket.last = null
  }

  url: string
  onopen: ((ev: Event) => void) | null = null
  onclose: ((ev: CloseEvent) => void) | null = null
  onmessage: ((ev: MessageEvent) => void) | null = null
  __closed = false
  __sent: string[] = []

  constructor(url: string) {
    this.url = url
    const inst = this as unknown as MockWSInstance
    MockWebSocket.instances.push(inst)
    MockWebSocket.last = inst
  }

  close() {
    this.__closed = true
  }

  send(message: string) {
    this.__sent.push(message)
  }
}

const TOKEN = 'test-token-abc'

const originalLocation = window.location

function stubLocation(protocol: string, host: string) {
  Object.defineProperty(window, 'location', {
    configurable: true,
    value: {
      ...originalLocation,
      protocol,
      host,
    },
  })
}

function restoreLocation() {
  Object.defineProperty(window, 'location', {
    configurable: true,
    value: originalLocation,
  })
}

beforeEach(() => {
  vi.useFakeTimers()
  MockWebSocket.reset()
  vi.stubGlobal('WebSocket', MockWebSocket)
  localStorage.setItem('access_token', TOKEN)
  stubLocation('http:', 'localhost')
})

afterEach(() => {
  vi.unstubAllGlobals()
  restoreLocation()
  vi.useRealTimers()
})

describe('useWebSocket', () => {
  it('connects when a token is in localStorage', () => {
    renderHook(() => useWebSocket())

    expect(MockWebSocket.instances).toHaveLength(1)
    expect(MockWebSocket.last!.url).toBe(`ws://localhost/api/ws?token=${TOKEN}`)
  })

  it('uses wss protocol when the page is served over https', () => {
    stubLocation('https:', 'localhost')

    renderHook(() => useWebSocket())

    expect(MockWebSocket.last!.url).toBe(`wss://localhost/api/ws?token=${TOKEN}`)
  })

  it('does not connect when there is no token', () => {
    localStorage.removeItem('access_token')

    renderHook(() => useWebSocket())

    expect(MockWebSocket.instances).toHaveLength(0)
  })

  it('does not connect when disabled', () => {
    renderHook(() => useWebSocket(undefined, { enabled: false, subscribeAll: true }))

    expect(MockWebSocket.instances).toHaveLength(0)
  })

  it('calls onMessage with parsed JSON when a WS message arrives', () => {
    const onMessage = vi.fn()
    renderHook(() => useWebSocket(onMessage))

    const payload = { type: 'status', data: { ok: true } }
    act(() => {
      MockWebSocket.last!.onmessage!({ data: JSON.stringify(payload) } as MessageEvent)
    })

    expect(onMessage).toHaveBeenCalledTimes(1)
    expect(onMessage).toHaveBeenCalledWith(payload)
  })

  it('subscribes to configured devices on open', () => {
    renderHook(() => useWebSocket(undefined, { subscriptions: ['dev-1', 'dev-2'] }))

    act(() => {
      MockWebSocket.last!.onopen!(new Event('open'))
    })

    expect(MockWebSocket.last!.__sent).toEqual([
      JSON.stringify({ action: 'subscribe', device_id: 'dev-1' }),
      JSON.stringify({ action: 'subscribe', device_id: 'dev-2' }),
    ])
  })

  it('can subscribe to all devices on open', () => {
    renderHook(() => useWebSocket(undefined, { subscribeAll: true, subscriptions: ['dev-1'] }))

    act(() => {
      MockWebSocket.last!.onopen!(new Event('open'))
    })

    expect(MockWebSocket.last!.__sent).toEqual([
      JSON.stringify({ action: 'subscribe_all' }),
    ])
  })

  it('ignores malformed JSON messages without calling onMessage', () => {
    const onMessage = vi.fn()
    renderHook(() => useWebSocket(onMessage))

    act(() => {
      MockWebSocket.last!.onmessage!({ data: 'not-json{' } as MessageEvent)
    })

    expect(onMessage).not.toHaveBeenCalled()
  })

  it('sets connected=true on open and connected=false on close', () => {
    const { result } = renderHook(() => useWebSocket())

    expect(result.current.connected).toBe(false)

    act(() => {
      MockWebSocket.last!.onopen!(new Event('open'))
    })
    expect(result.current.connected).toBe(true)

    act(() => {
      MockWebSocket.last!.onclose!(new CloseEvent('close'))
    })
    expect(result.current.connected).toBe(false)
  })

  it('sets a reconnect timer on close', () => {
    renderHook(() => useWebSocket())

    expect(MockWebSocket.instances).toHaveLength(1)
    const firstWs = MockWebSocket.last!

    act(() => {
      firstWs.onclose!(new CloseEvent('close'))
    })

    // reconnect has not happened yet
    expect(MockWebSocket.instances).toHaveLength(1)

    // after the 3s reconnect delay a new socket is created
    act(() => {
      vi.advanceTimersByTime(3000)
    })

    expect(MockWebSocket.instances).toHaveLength(2)
  })

  it('clears the reconnect timer on open', () => {
    const { result } = renderHook(() => useWebSocket())

    act(() => {
      MockWebSocket.last!.onclose!(new CloseEvent('close'))
    })
    expect(result.current.connected).toBe(false)

    // reconnect scheduled -> simulate a successful open before the timer fires
    act(() => {
      MockWebSocket.last!.onopen!(new Event('open'))
    })
    expect(result.current.connected).toBe(true)

    // advancing past the reconnect delay must NOT create another socket
    const countAfterOpen = MockWebSocket.instances.length
    act(() => {
      vi.advanceTimersByTime(3000)
    })
    expect(MockWebSocket.instances.length).toBe(countAfterOpen)
  })

  it('closes the WebSocket and clears the reconnect timer on unmount', () => {
    const { unmount } = renderHook(() => useWebSocket())

    const ws = MockWebSocket.last!
    act(() => {
      ws.onclose!(new CloseEvent('close')) // schedules a reconnect
    })

    unmount()

    // no reconnect should fire after unmount: the timer was cleared
    const countAtUnmount = MockWebSocket.instances.length
    act(() => {
      vi.advanceTimersByTime(3000)
    })
    expect(MockWebSocket.instances.length).toBe(countAtUnmount)
  })

  it('closes an open WebSocket on unmount', () => {
    const { unmount } = renderHook(() => useWebSocket())

    const ws = MockWebSocket.last!
    act(() => {
      ws.onopen!(new Event('open'))
    })
    expect(ws.__closed).toBe(false)

    unmount()

    expect(ws.__closed).toBe(true)
  })
})

describe('useRealtimePositions', () => {
  function makePosition(over: Partial<DevicePosition> = {}): DevicePosition {
    return {
      device_id: 'dev-1',
      latitude: 12.34,
      longitude: 56.78,
      speed: 0,
      heading: 90,
      ts: '2026-01-01T00:00:00Z',
      status: 'online',
      ...over,
    }
  }

  it('returns a handler that processes location messages', () => {
    const onPositions = vi.fn()
    const { result } = renderHook(() => useRealtimePositions(onPositions))
    const handler = result.current

    const pos = makePosition()
    handler({ type: 'location', data: pos })

    expect(onPositions).toHaveBeenCalledTimes(1)
    expect(onPositions).toHaveBeenCalledWith([pos])
  })

  it('accumulates positions keyed by device_id', () => {
    const onPositions = vi.fn()
    const { result } = renderHook(() => useRealtimePositions(onPositions))
    const handler = result.current

    const pos1 = makePosition({ device_id: 'dev-1', latitude: 1 })
    handler({ type: 'location', data: pos1 })
    const pos2 = makePosition({ device_id: 'dev-2', latitude: 2 })
    handler({ type: 'location', data: pos2 })

    expect(onPositions).toHaveBeenCalledTimes(2)
    // second call carries both accumulated devices
    expect(onPositions).toHaveBeenLastCalledWith([pos1, pos2])
  })

  it('updates an existing device instead of duplicating', () => {
    const onPositions = vi.fn()
    const { result } = renderHook(() => useRealtimePositions(onPositions))
    const handler = result.current

    handler({ type: 'location', data: makePosition({ device_id: 'dev-1', speed: 5 }) })
    handler({ type: 'location', data: makePosition({ device_id: 'dev-1', speed: 99 }) })

    expect(onPositions).toHaveBeenCalledTimes(2)
    const lastArg = onPositions.mock.calls[1][0] as DevicePosition[]
    expect(lastArg).toHaveLength(1)
    expect(lastArg[0].device_id).toBe('dev-1')
    expect(lastArg[0].speed).toBe(99)
  })

  it('ignores non-location messages', () => {
    const onPositions = vi.fn()
    const { result } = renderHook(() => useRealtimePositions(onPositions))
    const handler = result.current

    handler({ type: 'alert', data: { something: true } })
    handler({ type: 'status', data: { ok: true } })

    expect(onPositions).not.toHaveBeenCalled()
  })

  it('does not call onPositions when no callback is provided', () => {
    const { result } = renderHook(() => useRealtimePositions())
    const handler = result.current

    expect(() => {
      handler({ type: 'location', data: makePosition() })
    }).not.toThrow()
  })

  it('integrates with useWebSocket to deliver location messages', () => {
    const onPositions = vi.fn()
    const realtime = renderHook(() => useRealtimePositions(onPositions))
    const onMessage = realtime.result.current
    renderHook(() => useWebSocket(onMessage))

    const pos = makePosition()
    act(() => {
      MockWebSocket.last!.onmessage!({
        data: JSON.stringify({ type: 'location', data: pos }),
      } as MessageEvent)
    })

    expect(onPositions).toHaveBeenCalledTimes(1)
    expect(onPositions).toHaveBeenCalledWith([pos])
  })
})
