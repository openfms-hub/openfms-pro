import { useEffect, useRef, useCallback, useState } from 'react'
import type { DevicePosition } from '../types'

interface WSMessage {
  type: 'location' | 'alert' | 'status'
  data: any
}

type WSCallback = (msg: WSMessage) => void

export function useWebSocket(onMessage?: WSCallback) {
  const wsRef = useRef<WebSocket | null>(null)
  const reconnectTimer = useRef<ReturnType<typeof setTimeout>>()
  const [connected, setConnected] = useState(false)

  const connect = useCallback(() => {
    const token = localStorage.getItem('access_token')
    if (!token) return
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    const host = window.location.host
    const url = `${protocol}//${host}/api/ws?token=${token}`

    const ws = new WebSocket(url)
    wsRef.current = ws

    ws.onopen = () => {
      setConnected(true)
      if (reconnectTimer.current) clearTimeout(reconnectTimer.current)
    }

    ws.onclose = () => {
      setConnected(false)
      reconnectTimer.current = setTimeout(connect, 3000)
    }

    ws.onmessage = (evt) => {
      try {
        const msg: WSMessage = JSON.parse(evt.data)
        onMessage?.(msg)
      } catch { /* ignore malformed */ }
    }
  }, [onMessage])

  useEffect(() => {
    connect()
    return () => {
      if (reconnectTimer.current) clearTimeout(reconnectTimer.current)
      wsRef.current?.close()
    }
  }, [connect])

  return { connected }
}

export function useRealtimePositions(onPositions?: (positions: DevicePosition[]) => void) {
  const positionsRef = useRef<Map<string, DevicePosition>>(new Map())

  const handler = useCallback((msg: WSMessage) => {
    if (msg.type === 'location') {
      const pos: DevicePosition = msg.data
      positionsRef.current.set(pos.device_id, pos)
      onPositions?.(Array.from(positionsRef.current.values()))
    }
  }, [onPositions])

  return handler
}