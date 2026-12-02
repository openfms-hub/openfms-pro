// Google Maps JavaScript API subset used by OpenFMS. Only classes from the core "maps" library
// are used, so no importLibrary() call and no Map ID are needed.
//
// UNVERIFIED against the real SDK: no Google key was available when this was written. Class and
// method names come from the public Maps JavaScript API reference and are only exercised through
// SDK mocks in unit tests.

export interface GoogleLatLng { lat: number; lng: number }
export interface GoogleListener { remove(): void }
export interface GoogleMap {
  setCenter(center: GoogleLatLng): void
  setZoom(zoom: number): void
  getZoom(): number | undefined
  fitBounds(bounds: unknown, padding?: number): void
  setOptions(options: Record<string, unknown>): void
  addListener(event: string, callback: () => void): GoogleListener
}
export interface GoogleInfoWindow {
  setContent(content: string): void
  setPosition(position: GoogleLatLng): void
  // The real signature is open(map?, anchor?). It does not take an options object.
  open(map: GoogleMap, anchor?: unknown): void
  close(): void
  addListener(event: string, callback: () => void): GoogleListener
}
export interface GoogleOverlayView {
  setMap(map: GoogleMap | null): void
  getPanes(): { overlayMouseTarget: HTMLElement } | null
  getProjection(): { fromLatLngToDivPixel(position: GoogleLatLng): { x: number; y: number } | null } | null
}
export interface GooglePathOverlay {
  setPath(path: GoogleLatLng[]): void
  setMap(map: GoogleMap | null): void
}
export interface GoogleBounds { extend(point: GoogleLatLng): void }
export interface GoogleNamespace {
  Map: new (container: HTMLElement, options?: Record<string, unknown>) => GoogleMap
  InfoWindow: new (options?: Record<string, unknown>) => GoogleInfoWindow
  OverlayView: new () => GoogleOverlayView
  Polyline: new (options?: Record<string, unknown>) => GooglePathOverlay
  Polygon: new (options?: Record<string, unknown>) => GooglePathOverlay
  LatLngBounds: new () => GoogleBounds
  Size: new (width: number, height: number) => unknown
  ControlPosition: { TOP_LEFT: number; TOP_RIGHT: number; BOTTOM_LEFT: number; BOTTOM_RIGHT: number }
  event: { trigger(instance: unknown, event: string): void }
}
