import maplibregl from 'maplibre-gl'
import type { MapSettings } from '../types'
import type {
  MapAdapter,
  MapAdapterOptions,
  MapBoundsOptions,
  MapControlPosition,
  MapMarkerHandle,
  MapMarkerInput,
  MapPoint,
  MapPolygonInput,
  MapPolylineInput,
} from './types'

export const FALLBACK_RASTER_MAP_SETTINGS: MapSettings = {
  provider: 'osm',
  tile_url_template: 'https://tile.openstreetmap.org/{z}/{x}/{y}.png',
  display_coord_system: 'wgs84',
  attribution: 'OpenStreetMap contributors',
  requires_coordinate_correction: false,
}

export function buildRasterStyle(settings: MapSettings): maplibregl.StyleSpecification {
  return {
    version: 8,
    name: settings.provider || 'OpenStreetMap',
    sources: {
      'base-tiles': {
        type: 'raster',
        tiles: [settings.tile_url_template || FALLBACK_RASTER_MAP_SETTINGS.tile_url_template],
        tileSize: 256,
        attribution: settings.attribution || FALLBACK_RASTER_MAP_SETTINGS.attribution,
      },
    },
    layers: [
      {
        id: 'base-tiles',
        type: 'raster',
        source: 'base-tiles',
        minzoom: 0,
        maxzoom: 19,
      },
    ],
  }
}

function toLngLat(point: MapPoint): [number, number] {
  return [point.lng, point.lat]
}

function routeSourceId(id: string) {
  return id
}

function routeLayerId(id: string) {
  return `${id}-line`
}

function polygonSourceId(id: string) {
  return `${id}-source`
}

function polygonFillLayerId(id: string) {
  return `${id}-fill`
}

function polygonOutlineLayerId(id: string) {
  return `${id}-outline`
}

export class MapLibreAdapter implements MapAdapter {
  private readonly map: maplibregl.Map
  private readonly settings: MapSettings

  constructor(options: MapAdapterOptions) {
    this.settings = options.settings
    this.map = new maplibregl.Map({
      container: options.container,
      style: buildRasterStyle(options.settings),
      center: toLngLat(options.center),
      zoom: options.zoom,
    })
  }

  getCapabilities() {
    return {
      adapterKind: this.settings.adapter_kind || 'maplibre_raster',
      renderMode: this.settings.render_mode || 'native',
      supportsMarkers: true,
      supportsPopups: true,
      supportsPolylines: true,
      supportsPolygons: true,
      supportsFitBounds: true,
      supportsNavigationControl: true,
      coordinateCorrectionHint: this.settings.requires_coordinate_correction ? this.settings.display_coord_system : undefined,
    }
  }

  onLoad(callback: () => void) {
    this.map.on('load', callback)
  }

  addNavigationControl(position: MapControlPosition = 'top-right') {
    this.map.addControl(new maplibregl.NavigationControl(), position)
  }

  fitBounds(points: MapPoint[], options: MapBoundsOptions = {}) {
    const bounds = new maplibregl.LngLatBounds()
    points.forEach(point => bounds.extend(toLngLat(point)))
    if (!bounds.isEmpty()) {
      this.map.fitBounds(bounds, options)
    }
  }

  createMarker(input: MapMarkerInput): MapMarkerHandle {
    const marker = new maplibregl.Marker({ element: input.element })
      .setLngLat(toLngLat(input.position))
      .addTo(this.map)
    if (input.popupHtml) {
      marker.setPopup(new maplibregl.Popup({ offset: 25 }).setHTML(input.popupHtml))
    }
    if (input.title) {
      marker.getElement().title = input.title
    }
    return {
      remove: () => marker.remove(),
      setPosition: point => marker.setLngLat(toLngLat(point)),
      setPopupHtml: html => marker.setPopup(new maplibregl.Popup({ offset: 25 }).setHTML(html)),
      togglePopup: () => marker.togglePopup(),
      getElement: () => marker.getElement(),
    }
  }

  setPolyline(input: MapPolylineInput) {
    const sourceId = routeSourceId(input.id)
    const layerId = routeLayerId(input.id)
    const routeData: GeoJSON.Feature<GeoJSON.LineString> = {
      type: 'Feature',
      properties: {},
      geometry: {
        type: 'LineString',
        coordinates: input.points.map(toLngLat),
      },
    }
    const source = this.map.getSource(sourceId) as maplibregl.GeoJSONSource | undefined
    if (source?.setData) {
      source.setData(routeData)
      return
    }
    this.map.addSource(sourceId, {
      type: 'geojson',
      data: routeData,
    })
    this.map.addLayer({
      id: layerId,
      type: 'line',
      source: sourceId,
      paint: {
        'line-color': input.color || '#2563eb',
        'line-width': input.width ?? 4,
        'line-opacity': input.opacity ?? 0.85,
      },
    })
  }

  removePolyline(id: string) {
    const sourceId = routeSourceId(id)
    const layerId = routeLayerId(id)
    if (this.map.getLayer(layerId)) this.map.removeLayer(layerId)
    if (this.map.getSource(sourceId)) this.map.removeSource(sourceId)
  }

  setPolygon(input: MapPolygonInput) {
    const sourceId = polygonSourceId(input.id)
    const fillLayerId = polygonFillLayerId(input.id)
    const outlineLayerId = polygonOutlineLayerId(input.id)
    const coordinates = input.points.map(toLngLat)
    const polygonData: GeoJSON.Feature<GeoJSON.Polygon> = {
      type: 'Feature',
      properties: {},
      geometry: {
        type: 'Polygon',
        coordinates: [coordinates],
      },
    }
    const source = this.map.getSource(sourceId) as maplibregl.GeoJSONSource | undefined
    if (source?.setData) {
      source.setData(polygonData)
      return
    }
    this.map.addSource(sourceId, {
      type: 'geojson',
      data: polygonData,
    })
    this.map.addLayer({
      id: fillLayerId,
      type: 'fill',
      source: sourceId,
      paint: {
        'fill-color': input.fillColor || input.color || '#2563eb',
        'fill-opacity': input.opacity ?? 0.18,
      },
    })
    this.map.addLayer({
      id: outlineLayerId,
      type: 'line',
      source: sourceId,
      paint: {
        'line-color': input.color || '#2563eb',
        'line-width': 2,
      },
    })
  }

  removePolygon(id: string) {
    const sourceId = polygonSourceId(id)
    const fillLayerId = polygonFillLayerId(id)
    const outlineLayerId = polygonOutlineLayerId(id)
    if (this.map.getLayer(fillLayerId)) this.map.removeLayer(fillLayerId)
    if (this.map.getLayer(outlineLayerId)) this.map.removeLayer(outlineLayerId)
    if (this.map.getSource(sourceId)) this.map.removeSource(sourceId)
  }

  resize() {
    this.map.resize()
  }

  destroy() {
    this.map.remove()
  }
}

export function createMapLibreAdapter(options: MapAdapterOptions): MapLibreAdapter {
  return new MapLibreAdapter(options)
}
