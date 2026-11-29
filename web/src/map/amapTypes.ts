import type { LngLat } from '../utils/coordTransform'

// The subset of the AMap JS API 2.0 the adapter uses, written from the public docs.
// UNVERIFIED against the real SDK: no key was available when this was written.

export interface AMapMapInstance {
  on(event: string, callback: () => void): void
  add(overlay: unknown): void
  remove(overlay: unknown): void
  addControl(control: unknown): void
  setBounds(bounds: unknown, immediately?: boolean, avoid?: number[]): void
  setZoomAndCenter(zoom: number, center: LngLat, immediately?: boolean): void
  getZoom(): number
  setZoom(zoom: number, immediately?: boolean): void
  resize(): void
  destroy(): void
}

export interface AMapMarkerInstance {
  setPosition(position: LngLat): void
  on(event: string, callback: () => void): void
}

export interface AMapInfoWindowInstance {
  open(map: AMapMapInstance, position?: LngLat): void
  close(): void
  setContent(html: string): void
  setPosition(position: LngLat): void
  on(event: string, callback: () => void): void
}

export interface AMapPathOverlayInstance {
  setPath(path: LngLat[]): void
  setOptions(options: Record<string, unknown>): void
}

export interface AMapNamespace {
  Map: new (container: HTMLElement, options: Record<string, unknown>) => AMapMapInstance
  Marker: new (options: Record<string, unknown>) => AMapMarkerInstance
  InfoWindow: new (options: Record<string, unknown>) => AMapInfoWindowInstance
  Polyline: new (options: Record<string, unknown>) => AMapPathOverlayInstance
  Polygon: new (options: Record<string, unknown>) => AMapPathOverlayInstance
  Bounds: new (southWest: LngLat, northEast: LngLat) => unknown
  Pixel: new (x: number, y: number) => unknown
  // Available once the AMap.ToolBar plugin has been loaded through plugin().
  ToolBar: new (options: Record<string, unknown>) => unknown
  plugin(names: string | string[], callback: () => void): void
}
