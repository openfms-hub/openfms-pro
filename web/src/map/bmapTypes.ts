// BMapGL JS API v1.0 (WebGL) subset used by OpenFMS.
export interface BMapPoint { lng: number; lat: number }
export interface BMapMap {
  centerAndZoom(point: BMapPoint, zoom: number): void
  enableScrollWheelZoom(): void
  addEventListener(event: string, callback: () => void): void
  removeEventListener(event: string, callback: () => void): void
  addOverlay(overlay: unknown): void
  removeOverlay(overlay: unknown): void
  addControl(control: unknown): void
  setViewport(points: BMapPoint[], options?: { margins?: number[]; zoomFactor?: number; delay?: number }): void
  getZoom(): number
  getPanes(): { markerPane: HTMLElement }
  pointToOverlayPixel(point: BMapPoint): { x: number; y: number }
  setZoom(zoom: number): void
  checkResize(): void
  destroy(): void
  openInfoWindow(info: BMapInfoWindow, point: BMapPoint): void
  closeInfoWindow(): void
}
export interface BMapMarker {
  setPosition(point: BMapPoint): void
  addEventListener(event: string, callback: () => void): void
  removeEventListener(event: string, callback: () => void): void
}
export interface BMapInfoWindow {
  setContent(html: string): void
  // v1.0 官方参考列出 close/open/clickclose 等事件；本项目只使用 close。
  addEventListener(event: string, callback: () => void): void
  removeEventListener(event: string, callback: () => void): void
}
export interface BMapPathOverlay { setPath(points: BMapPoint[]): void }
export interface BMapNamespace {
  Map: new (container: HTMLElement) => BMapMap
  Point: new (lng: number, lat: number) => BMapPoint
  Marker: new (point: BMapPoint, options?: Record<string, unknown>) => BMapMarker
  InfoWindow: new (content: string, options?: Record<string, unknown>) => BMapInfoWindow
  Overlay: new () => object
  Polyline: new (points: BMapPoint[], options?: Record<string, unknown>) => BMapPathOverlay
  Polygon: new (points: BMapPoint[], options?: Record<string, unknown>) => BMapPathOverlay
  ZoomControl: new (options?: Record<string, unknown>) => unknown
  Size: new (width: number, height: number) => unknown
  BMAP_ANCHOR_TOP_LEFT: number
  BMAP_ANCHOR_TOP_RIGHT: number
  BMAP_ANCHOR_BOTTOM_LEFT: number
  BMAP_ANCHOR_BOTTOM_RIGHT: number
}
