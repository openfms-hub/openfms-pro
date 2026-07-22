import type { MapSettings } from '../types'

export type MapCoordSystem = 'wgs84' | 'gcj02' | 'bd09'

export type MapPoint = {
  lng: number
  lat: number
  coordSystem?: MapCoordSystem | string
}

export type MapViewport = {
  center: MapPoint
  zoom: number
}

export type MapMarkerInput = {
  id: string
  position: MapPoint
  element?: HTMLElement
  popupHtml?: string
  title?: string
}

export type MapPolylineInput = {
  id: string
  points: MapPoint[]
  color?: string
  width?: number
  opacity?: number
}

export type MapPolygonInput = {
  id: string
  points: MapPoint[]
  color?: string
  fillColor?: string
  opacity?: number
}

export type MapBoundsOptions = {
  padding?: number
  maxZoom?: number
  duration?: number
}

export type MapControlPosition = 'top-left' | 'top-right' | 'bottom-left' | 'bottom-right'

export type MapMarkerHandle = {
  remove(): void
  setPosition(point: MapPoint): void
  setPopupHtml(html: string): void
  togglePopup(): void
  getElement(): HTMLElement
}

export type MapAdapterOptions = {
  container: HTMLElement
  settings: MapSettings
  center: MapPoint
  zoom: number
}

export type MapAdapter = {
  getCapabilities(): MapAdapterCapabilities
  onLoad(callback: () => void): void
  addNavigationControl(position?: MapControlPosition): void
  fitBounds(points: MapPoint[], options?: MapBoundsOptions): void
  createMarker(input: MapMarkerInput): MapMarkerHandle
  setPolyline(input: MapPolylineInput): void
  removePolyline(id: string): void
  setPolygon(input: MapPolygonInput): void
  removePolygon(id: string): void
  resize(): void
  destroy(): void
}

export type MapAdapterCapabilities = {
  adapterKind: string
  renderMode: string
  supportsMarkers: boolean
  supportsPopups: boolean
  supportsPolylines: boolean
  supportsPolygons: boolean
  supportsFitBounds: boolean
  supportsNavigationControl: boolean
  coordinateCorrectionHint?: string
}
