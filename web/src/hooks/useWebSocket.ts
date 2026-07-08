import { useEffect, useRef, useCallback, useState } from 'react'
import type { DevicePosition } from '../types'

interface WSMessage {
  type: 'location' | 'alert' | 'status'
  data: any
}

type WSCallback = (msg: WSMessage) => void

interface UseWebSocketOptions {
  subscriptions?: string[]
  subscribeAll?: boolean
  enabled?: boolean
}

export function useWebSocket(onMessage?: WSCallback, options: UseWebSocketOptions = {}) {
  const wsRef = useRef<WebSocket | null>(null)
  const reconnectTimer = useRef<ReturnType<typeof setTimeout>>()
  const [connected, setConnected] = useState(false)
  const enabled = options.enabled ?? true
  const subscriptionsKey = options.subscriptions?.join('|') ?? ''

  const connect = useCallback(() => {
    if (!enabled) return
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
      if (options.subscribeAll) {
        ws.send(JSON.stringify({ action: 'subscribe_all' }))
      } else {
        options.subscriptions?.forEach(deviceID => {
          ws.send(JSON.stringify({ action: 'subscribe', device_id: deviceID }))
        })
      }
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
  }, [enabled, onMessage, subscriptionsKey, options.subscribeAll])

  useEffect(() => {
    if (!enabled) {
      setConnected(false)
      return
    }
    connect()
    return () => {
      if (reconnectTimer.current) clearTimeout(reconnectTimer.current)
      wsRef.current?.close()
    }
  }, [connect, enabled])

  return { connected }
}

export function useRealtimePositions(onPositions?: (positions: DevicePosition[]) => void) {
  const positionsRef = useRef<Map<string, DevicePosition>>(new Map())

  const handler = useCallback((msg: WSMessage) => {
    if (msg.type === 'location') {
      const raw = msg.data
      const deviceID = raw.device_id ?? raw.DeviceID ?? msg.data?.deviceID
      const assetID = raw.asset_id ?? raw.AssetID ?? raw.assetID
      const latitude = raw.latitude ?? raw.Latitude ?? raw.lat ?? raw.Lat
      const longitude = raw.longitude ?? raw.Longitude ?? raw.lng ?? raw.Lng
      if (!deviceID || latitude == null || longitude == null) return
      const pos: DevicePosition = {
        device_id: deviceID,
        asset_id: assetID,
        latitude,
        longitude,
        speed: raw.speed ?? raw.Speed ?? 0,
        heading: raw.heading ?? raw.Heading ?? 0,
        ts: raw.ts ?? raw.Ts ?? raw.Timestamp ?? new Date().toISOString(),
        status: raw.status ?? 'online',
      }
      positionsRef.current.set(pos.asset_id ?? pos.device_id, pos)
      onPositions?.(Array.from(positionsRef.current.values()))
    }
  }, [onPositions])

  return handler
}
