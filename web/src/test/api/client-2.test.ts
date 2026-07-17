import { describe, it, expect, vi, beforeEach } from 'vitest'

/* ------------------------------------------------------------------ *
 * Mock axios — the same shape used in client.test.ts. Only the resource
 * helpers (devices/vehicles/fleets/alerts/geofences/users/roles) are
 * exercised here. We keep the mock minimal but valid so client.ts loads
 * its interceptors without throwing.
 * ------------------------------------------------------------------ */
const mocks = vi.hoisted(() => {
  const apiInstance: any = vi.fn()
  apiInstance.get = vi.fn()
  apiInstance.post = vi.fn()
  apiInstance.put = vi.fn()
  apiInstance.delete = vi.fn()
  apiInstance.patch = vi.fn()
  apiInstance.interceptors = {
    request: { use: vi.fn() },
    response: { use: vi.fn() },
  }
  return { apiInstance }
})

vi.mock('axios', () => ({
  default: {
    create: vi.fn(() => mocks.apiInstance),
    post: vi.fn(),
  },
}))

// Import every helper AFTER the mock so they bind to the mocked instance.
import {
  getDevices, getDevice, createDevice, updateDevice, deleteDevice,
  getDeviceIdentities, createDeviceIdentity, getDeviceComponents, createDeviceComponent, createDeviceMediaChannel, bindDeviceAsset, unbindDeviceAsset,
  searchGlobal,
  getDevicesPage,
  getDeviceLocation, getDeviceTrack, getDeviceStats,
  getVehicles, getVehicle, createVehicle, updateVehicle, deleteVehicle,
  getAssetsPage, getOrganizationsPage, getOrganizationDetail, createOrganization, updateOrganization, archiveOrganization,
  getFleets, getFleet, createFleet, updateFleet, deleteFleet,
  getAlerts, getAlertsPage, getAlertDetail, getAlertEvents, getMedia, getMediaPreviewBlob, acknowledgeAlert, commentAlert, closeAlert,
  getAlertRules, getAlertRulesPage, createAlertRule, updateAlertRule,
  getGeofences, getGeofencesPage, getGeofence, createGeofence, updateGeofence, deleteGeofence,
  getUsers, createUser, deleteUser,
  getRoles, assignPermissions,
  getUnknownDevices,
  getUnknownDevicesPage,
} from '../../api/client'
import type {
  Device,
  OrganizationFleet,
  TelemetryObservation,
  VehicleAsset,
} from '../../types'

const api = mocks.apiInstance

// A canonical "envelope" the API returns: { data: { data: <payload> } }.
// The helpers all unwrap `res.data.data`, so we build a tiny factory.
function envelope<T>(payload: T) {
  return { data: { data: payload } }
}

beforeEach(() => {
  api.get.mockReset()
  api.post.mockReset()
  api.put.mockReset()
  api.delete.mockReset()
  api.patch.mockReset()
})

describe('Devices API helpers', () => {
  it('getDevices() calls GET /devices and unwraps the array', async () => {
    const devices = [{
      id: 'd1',
      device_id: 'DEV1',
      name: 'Truck A',
      identities: [{ id: 'i1', protocol: 'jtt808', identity_type: 'terminal_id', raw_value: 'DEV1', normalized_value: 'DEV1', status: 'active' }],
      components: [{ id: 'c1', component_type: 'camera', channel_no: '1', name: 'Front', semantic_type: 'road', status: 'active' }],
      bound_asset: { id: 'a1', asset_type: 'vehicle', code: 'VH-001', name: 'Truck A' },
    }]
    api.get.mockResolvedValue(envelope(devices))

    const result: Device[] = await getDevices()

    expect(api.get).toHaveBeenCalledTimes(1)
    expect(api.get).toHaveBeenCalledWith('/devices', { params: undefined })
    expect(result).toEqual(devices)
  })

  it('getDevices(params) forwards query params', async () => {
    const devices = [{ id: 'd1' }]
    api.get.mockResolvedValue(envelope(devices))

    await getDevices({ status: 'online', page: 2 })

    expect(api.get).toHaveBeenCalledWith('/devices', {
      params: { status: 'online', page: 2 },
    })
  })

  it('getDevicesPage(params) returns paginated devices', async () => {
    const payload = {
      items: [{ id: 'd1', name: 'MDVR' }],
      pagination: { page: 1, page_size: 20, total: 1, total_pages: 1 },
    }
    api.get.mockResolvedValue(envelope(payload))

    const result = await getDevicesPage({ page: 1, page_size: 20, keyword: 'MDVR' })

    expect(api.get).toHaveBeenCalledWith('/devices', {
      params: { page: 1, page_size: 20, keyword: 'MDVR' },
    })
    expect(result.pagination.total).toBe(1)
  })

  it('getDevice(id) calls GET /devices/:id', async () => {
    const device = { id: 'd9', name: 'X' }
    api.get.mockResolvedValue(envelope(device))

    const result = await getDevice('d9')

    // single-arg call — axios receives only the URL
    expect(api.get).toHaveBeenCalledWith('/devices/d9')
    expect(result).toEqual(device)
  })

  it('createDevice(data) calls POST /devices', async () => {
    const created = { id: 'd1', name: 'New' }
    api.post.mockResolvedValue(envelope(created))

    const result = await createDevice({ name: 'New', device_id: 'DEV1' })

    expect(api.post).toHaveBeenCalledWith('/devices', { name: 'New', device_id: 'DEV1' })
    expect(result).toEqual(created)
  })

  it('updateDevice(id, data) calls PUT /devices/:id', async () => {
    const updated = { id: 'd1', name: 'Renamed' }
    api.put.mockResolvedValue(envelope(updated))

    const result = await updateDevice('d1', { name: 'Renamed' })

    expect(api.put).toHaveBeenCalledWith('/devices/d1', { name: 'Renamed' })
    expect(result).toEqual(updated)
  })

  it('deleteDevice(id) calls DELETE /devices/:id', async () => {
    api.delete.mockResolvedValue(envelope(null))

    await deleteDevice('d1')

    expect(api.delete).toHaveBeenCalledWith('/devices/d1')
  })

  it('getDeviceIdentities(id) calls GET /devices/:id/identities', async () => {
    const identities = [{ id: 'i1', protocol: 'jtt808', identity_type: 'terminal_id', raw_value: '013800001001', status: 'verified' }]
    api.get.mockResolvedValue(envelope(identities))

    const result = await getDeviceIdentities('d1')

    expect(api.get).toHaveBeenCalledWith('/devices/d1/identities')
    expect(result).toEqual(identities)
  })

  it('createDeviceIdentity(id, data) calls POST /devices/:id/identities', async () => {
    const identity = { id: 'i1', protocol: 'jtt808', identity_type: 'terminal_id', raw_value: '013800001001', status: 'verified' }
    api.post.mockResolvedValue(envelope(identity))

    const result = await createDeviceIdentity('d1', { identity_type: 'terminal_id', raw_value: '013800001001' })

    expect(api.post).toHaveBeenCalledWith('/devices/d1/identities', { identity_type: 'terminal_id', raw_value: '013800001001' })
    expect(result).toEqual(identity)
  })

  it('getDeviceComponents(id) calls GET /devices/:id/components', async () => {
    const components = [{ id: 'c1', component_type: 'camera', channel_no: 'CH1', status: 'active' }]
    api.get.mockResolvedValue(envelope(components))

    const result = await getDeviceComponents('d1')

    expect(api.get).toHaveBeenCalledWith('/devices/d1/components')
    expect(result).toEqual(components)
  })

  it('createDeviceComponent(id, data) calls POST /devices/:id/components', async () => {
    const component = { id: 'c9', component_type: 'sensor_channel', channel_no: 'IO1', semantic_type: 'door_sensor', status: 'active' }
    const input = { component_type: 'sensor_channel', channel_no: 'IO1', semantic_type: 'door_sensor', status: 'active' }
    api.post.mockResolvedValue(envelope(component))

    const result = await createDeviceComponent('d1', input)

    expect(api.post).toHaveBeenCalledWith('/devices/d1/components', input)
    expect(result).toEqual(component)
  })

  it('createDeviceMediaChannel(id, data) calls POST /devices/:id/media-channels', async () => {
    const channel = { id: 'mc9', channel_no: 'CH9', name: 'Rear Camera', channel_type: 'rear_camera', status: 'active' }
    const input = { channel_no: 'CH9', name: 'Rear Camera', channel_type: 'rear_camera', status: 'active' }
    api.post.mockResolvedValue(envelope(channel))

    const result = await createDeviceMediaChannel('d1', input)

    expect(api.post).toHaveBeenCalledWith('/devices/d1/media-channels', input)
    expect(result).toEqual(channel)
  })

  it('bindDeviceAsset(id, data) calls POST /devices/:id/asset-binding', async () => {
    const device = { id: 'd1', bound_asset: { id: 'a1', asset_type: 'vehicle', code: 'A1001', name: '沪A1001' } }
    api.post.mockResolvedValue(envelope(device))

    const result = await bindDeviceAsset('d1', { asset_id: 'a1', binding_role: 'video_source' })

    expect(api.post).toHaveBeenCalledWith('/devices/d1/asset-binding', { asset_id: 'a1', binding_role: 'video_source' })
    expect(result).toEqual(device)
  })

  it('unbindDeviceAsset(id) calls DELETE /devices/:id/asset-binding', async () => {
    const device = { id: 'd1', bound_asset: null }
    api.delete.mockResolvedValue(envelope(device))

    const result = await unbindDeviceAsset('d1')

    expect(api.delete).toHaveBeenCalledWith('/devices/d1/asset-binding')
    expect(result).toEqual(device)
  })

  it('getDeviceLocation(deviceId) calls GET /devices/:id/location', async () => {
    const loc = {
      device_id: 'd1',
      asset_id: 'a1',
      ts: 't',
      latitude: 1,
      longitude: 2,
      speed: 0,
      heading: 0,
      position: { latitude: 1, longitude: 2, coord_system: 'wgs84' },
      display_position: { latitude: 1.001, longitude: 2.001, coord_system: 'gcj02' },
    } satisfies TelemetryObservation
    api.get.mockResolvedValue(envelope(loc))

    const result: TelemetryObservation = await getDeviceLocation('d1')

    expect(api.get).toHaveBeenCalledWith('/devices/d1/location')
    expect(result).toEqual(loc)
  })

  it('getDeviceTrack(deviceId, params) calls GET /devices/:id/track with from/to', async () => {
    const track = [{ lat: 1, lng: 2 }]
    api.get.mockResolvedValue(envelope(track))

    const result = await getDeviceTrack('d1', { from: '2026-01-01', to: '2026-01-02' })

    expect(api.get).toHaveBeenCalledWith('/devices/d1/track', {
      params: { from: '2026-01-01', to: '2026-01-02' },
    })
    expect(result).toEqual(track)
  })

  it('getDeviceTrack(deviceId) works without params', async () => {
    api.get.mockResolvedValue(envelope([]))

    await getDeviceTrack('d1')

    expect(api.get).toHaveBeenCalledWith('/devices/d1/track', { params: undefined })
  })

  it('getDeviceStats(deviceId, params) calls GET /devices/:id/stats', async () => {
    const stats = { device_id: 'd1', mileage: 100, online_seconds: 7200, alert_count: 1 }
    api.get.mockResolvedValue(envelope(stats))

    const result = await getDeviceStats('d1', { from: 's', to: 'e' })

    expect(api.get).toHaveBeenCalledWith('/devices/d1/stats', {
      params: { from: 's', to: 'e' },
    })
    expect(result).toEqual(stats)
  })
})

describe('Vehicles API helpers', () => {
  it('getVehicles() calls GET /vehicles', async () => {
    const vehicles = [{
      id: 'v1',
      code: 'VH-001',
      name: '沪A12345',
      plate_no: '沪A12345',
      fleet_id: 'f1',
    }] satisfies VehicleAsset[]
    api.get.mockResolvedValue(envelope(vehicles))

    const result: VehicleAsset[] = await getVehicles()

    expect(api.get).toHaveBeenCalledWith('/vehicles', { params: undefined })
    expect(result).toEqual(vehicles)
  })

  it('getVehicles(params) forwards params', async () => {
    api.get.mockResolvedValue(envelope([]))

    await getVehicles({ fleet_id: 'f1' })

    expect(api.get).toHaveBeenCalledWith('/vehicles', { params: { fleet_id: 'f1' } })
  })

  it('getVehicle(id) calls GET /vehicles/:id', async () => {
    const vehicle = { id: 'v9', code: 'VH-009', name: 'ZZZ', plate_no: 'ZZZ' } satisfies VehicleAsset
    api.get.mockResolvedValue(envelope(vehicle))

    const result: VehicleAsset = await getVehicle('v9')

    expect(api.get).toHaveBeenCalledWith('/vehicles/v9')
    expect(result).toEqual(vehicle)
  })

  it('createVehicle(data) calls POST /vehicles', async () => {
    const created = { id: 'v1', plate: 'NEW' }
    api.post.mockResolvedValue(envelope(created))

    const result = await createVehicle({ plate: 'NEW' })

    expect(api.post).toHaveBeenCalledWith('/vehicles', { plate: 'NEW' })
    expect(result).toEqual(created)
  })

  it('updateVehicle(id, data) calls PUT /vehicles/:id', async () => {
    const updated = { id: 'v1', plate: 'UPD' }
    api.put.mockResolvedValue(envelope(updated))

    const result = await updateVehicle('v1', { plate: 'UPD' })

    expect(api.put).toHaveBeenCalledWith('/vehicles/v1', { plate: 'UPD' })
    expect(result).toEqual(updated)
  })

  it('deleteVehicle(id) calls DELETE /vehicles/:id', async () => {
    api.delete.mockResolvedValue(envelope(null))

    await deleteVehicle('v1')

    expect(api.delete).toHaveBeenCalledWith('/vehicles/v1')
  })
})

describe('Assets API helpers', () => {
  it('getAssetsPage(params) calls GET /assets and returns paginated items', async () => {
    const payload = {
      items: [{ id: 'asset-1', name: '沪A1002' }],
      pagination: { page: 2, page_size: 20, total: 21, total_pages: 2 },
    }
    api.get.mockResolvedValue(envelope(payload))

    const result = await getAssetsPage({ page: 2, page_size: 20, keyword: '沪A' })

    expect(api.get).toHaveBeenCalledWith('/assets', {
      params: { page: 2, page_size: 20, keyword: '沪A' },
    })
    expect(result.items).toHaveLength(1)
    expect(result.pagination.total).toBe(21)
  })
})

describe('Global search API helpers', () => {
  it('searchGlobal(params) calls GET /search and unwraps results', async () => {
    const payload = {
      query: '沪A1002',
      items: [
        {
          type: 'asset' as const,
          id: 'asset-1',
          title: '沪A1002',
          subtitle: 'VH-SH-A1002 · 上海城市配送车队',
          status: 'online',
          matched_field: 'plate_no',
          href: '/assets/asset-1',
        },
      ],
    }
    api.get.mockResolvedValue(envelope(payload))

    const result = await searchGlobal({ q: '沪A1002', limit: 8, types: ['asset', 'device'] })

    expect(api.get).toHaveBeenCalledWith('/search', {
      params: { q: '沪A1002', limit: 8, types: 'asset,device' },
    })
    expect(result).toEqual(payload)
  })
})

describe('Organizations and fleets API helpers', () => {
  it('getOrganizationsPage(params) calls GET /organizations', async () => {
    const payload = {
      items: [{ id: 'f1', code: 'FLT-1', name: 'Fleet One', path: '/fleet-one', type: 'fleet' as const }],
      pagination: { page: 1, page_size: 10, total: 1, total_pages: 1 },
    }
    api.get.mockResolvedValue(envelope(payload))

    const result = await getOrganizationsPage({ type: 'fleet', page_size: 10 })

    expect(api.get).toHaveBeenCalledWith('/organizations', { params: { type: 'fleet', page_size: 10 } })
    expect(result).toEqual(payload)
  })

  it('getOrganizationDetail(id) calls GET /organizations/:id', async () => {
    const detail = { id: 'org-1', name: 'Operations', direct_child_count: 1 }
    api.get.mockResolvedValue(envelope(detail))

    expect(await getOrganizationDetail('org-1')).toEqual(detail)
    expect(api.get).toHaveBeenCalledWith('/organizations/org-1')
  })

  it('createOrganization(data) calls POST /organizations', async () => {
    const input = { parent_id: 'root', name: 'Operations', code: 'OPS', type: 'department' as const }
    api.post.mockResolvedValue(envelope({ id: 'org-1', ...input }))

    await createOrganization(input)

    expect(api.post).toHaveBeenCalledWith('/organizations', input)
  })

  it('updateOrganization(id, data) calls PUT /organizations/:id', async () => {
    const input = { name: 'Operations Center', type: 'department' as const, status: 'active' as const }
    api.put.mockResolvedValue(envelope({ id: 'org-1', ...input }))

    await updateOrganization('org-1', input)

    expect(api.put).toHaveBeenCalledWith('/organizations/org-1', input)
  })

  it('archiveOrganization(id) calls DELETE /organizations/:id', async () => {
    api.delete.mockResolvedValue({ status: 204 })

    await archiveOrganization('org-1')

    expect(api.delete).toHaveBeenCalledWith('/organizations/org-1')
  })

  it('getFleets() calls GET /fleets', async () => {
    const fleets = [{ id: 'f1', code: 'east', name: 'Fleet One', path: 'east', type: 'fleet' }] satisfies OrganizationFleet[]
    api.get.mockResolvedValue(envelope(fleets))

    const result: OrganizationFleet[] = await getFleets()

    expect(api.get).toHaveBeenCalledWith('/fleets')
    expect(result).toEqual(fleets)
  })

  it('getFleet(id) calls GET /fleets/:id', async () => {
    const fleet = { id: 'f9', code: 'solo', name: 'Solo', path: 'solo', type: 'fleet' } satisfies OrganizationFleet
    api.get.mockResolvedValue(envelope(fleet))

    const result: OrganizationFleet = await getFleet('f9')

    expect(api.get).toHaveBeenCalledWith('/fleets/f9')
    expect(result).toEqual(fleet)
  })

  it('createFleet(data) calls POST /fleets', async () => {
    const created = { id: 'f1', name: 'New Fleet' }
    api.post.mockResolvedValue(envelope(created))

    const result = await createFleet({ name: 'New Fleet' })

    expect(api.post).toHaveBeenCalledWith('/fleets', { name: 'New Fleet' })
    expect(result).toEqual(created)
  })

  it('updateFleet(id, data) calls PUT /fleets/:id', async () => {
    const updated = { id: 'f1', name: 'Renamed' }
    api.put.mockResolvedValue(envelope(updated))

    const result = await updateFleet('f1', { name: 'Renamed' })

    expect(api.put).toHaveBeenCalledWith('/fleets/f1', { name: 'Renamed' })
    expect(result).toEqual(updated)
  })

  it('deleteFleet(id) calls DELETE /fleets/:id', async () => {
    api.delete.mockResolvedValue(envelope(null))

    await deleteFleet('f1')

    expect(api.delete).toHaveBeenCalledWith('/fleets/f1')
  })
})

describe('Alerts API helpers', () => {
  it('getAlertsPage() calls GET /alerts with resource params', async () => {
    const page = { items: [], pagination: { page: 1, page_size: 20, total: 0, total_pages: 0 } }
    api.get.mockResolvedValue(envelope(page))

    const result = await getAlertsPage({ page: 2, page_size: 10, status: 'active' })

    expect(api.get).toHaveBeenCalledWith('/alerts', { params: { page: 2, page_size: 10, status: 'active' } })
    expect(result).toEqual(page)
  })

  it('getAlerts() calls GET /alerts', async () => {
    const alerts = [{ id: 'a1', type: 'speed', severity: 'high' }]
    api.get.mockResolvedValue(envelope(alerts))

    const result = await getAlerts()

    expect(api.get).toHaveBeenCalledWith('/alerts', { params: undefined })
    expect(result).toEqual(alerts)
  })

  it('getAlerts(params) forwards params', async () => {
    api.get.mockResolvedValue(envelope([]))

    await getAlerts({ acknowledged: false })

    expect(api.get).toHaveBeenCalledWith('/alerts', { params: { acknowledged: false } })
  })

  it('getAlertDetail(id) calls GET /alerts/:id', async () => {
    const detail = { alert: { id: 'a1' } }
    api.get.mockResolvedValue(envelope(detail))

    const result = await getAlertDetail('a1')

    expect(api.get).toHaveBeenCalledWith('/alerts/a1')
    expect(result).toEqual(detail)
  })

  it('getAlertEvents(id) calls GET /alerts/:id/events', async () => {
    const events = [{ id: 'e1', alert_id: 'a1', event_type: 'triggered' }]
    api.get.mockResolvedValue(envelope(events))

    const result = await getAlertEvents('a1')

    expect(api.get).toHaveBeenCalledWith('/alerts/a1/events')
    expect(result).toEqual(events)
  })

  it('getMedia(id) calls GET /media/:id', async () => {
    const media = { id: 'm1', media_type: 'clip', preview: { status: 'available', kind: 'image' }, metadata: {} }
    api.get.mockResolvedValue(envelope(media))

    const result = await getMedia('m1')

    expect(result).toEqual(media)
    expect(api.get).toHaveBeenCalledWith('/media/m1')
  })

  it('getMediaPreviewBlob(id) requests an authenticated blob response', async () => {
    const blob = new Blob(['jpeg'], { type: 'image/jpeg' })
    api.get.mockResolvedValue({ data: blob })

    const result = await getMediaPreviewBlob('m1')

    expect(result).toBe(blob)
    expect(api.get).toHaveBeenCalledWith('/media/m1/preview', { responseType: 'blob' })
  })

  it('acknowledgeAlert(id) calls PATCH /alerts/:id/acknowledge', async () => {
    const acked = { alert: { id: 'a1', acknowledged: true } }
    api.patch.mockResolvedValue(envelope(acked))

    const result = await acknowledgeAlert('a1', { comment: 'checked' })

    expect(api.patch).toHaveBeenCalledTimes(1)
    expect(api.patch).toHaveBeenCalledWith('/alerts/a1/acknowledge', { comment: 'checked' })
    expect(result).toEqual(acked)
  })

  it('commentAlert(id, input) calls POST /alerts/:id/comments', async () => {
    const event = { id: 'event-1' }
    api.post.mockResolvedValue(envelope(event))

    const result = await commentAlert('a1', { comment: 'checked' })

    expect(api.post).toHaveBeenCalledWith('/alerts/a1/comments', { comment: 'checked' })
    expect(result).toEqual(event)
  })

  it('closeAlert(id, input) calls PATCH /alerts/:id/close', async () => {
    const closed = { alert: { id: 'a1', status: 'closed' } }
    api.patch.mockResolvedValue(envelope(closed))

    const result = await closeAlert('a1', { comment: 'handled' })

    expect(api.patch).toHaveBeenCalledWith('/alerts/a1/close', { comment: 'handled' })
    expect(result).toEqual(closed)
  })
})

describe('Alert Rules API helpers', () => {
  it('getAlertRules() calls GET /alert-rules', async () => {
    const rules = [{ id: 'r1', name: 'Overspeed', enabled: true }]
    api.get.mockResolvedValue(envelope(rules))

    const result = await getAlertRules()

    expect(api.get).toHaveBeenCalledWith('/alert-rules')
    expect(result).toEqual(rules)
  })

  it('getAlertRulesPage(params) returns paginated alert rules', async () => {
    const payload = {
      items: [{ id: 'r1', name: 'Overspeed', enabled: true }],
      pagination: { page: 1, page_size: 20, total: 1, total_pages: 1 },
    }
    api.get.mockResolvedValue(envelope(payload))

    const result = await getAlertRulesPage({ page: 1, page_size: 20, type: 'overspeed' })

    expect(api.get).toHaveBeenCalledWith('/alert-rules', {
      params: { page: 1, page_size: 20, type: 'overspeed' },
    })
    expect(result.items).toHaveLength(1)
  })

  it('createAlertRule(data) calls POST /alert-rules', async () => {
    const created = { id: 'r2', name: 'Door Open', enabled: false }
    const input = { name: 'Door Open', type: 'door_open', severity: 'warning', condition: { door_open: true } }
    api.post.mockResolvedValue(envelope(created))

    const result = await createAlertRule(input)

    expect(api.post).toHaveBeenCalledWith('/alert-rules', input)
    expect(result).toEqual(created)
  })

  it('updateAlertRule(id, data) calls PUT /alert-rules/:id', async () => {
    const updated = { id: 'r1', name: 'Overspeed Updated', enabled: true }
    const input = { name: 'Overspeed Updated', type: 'overspeed', severity: 'critical', enabled: true, condition: { speed_kph_gt: 100 } }
    api.put.mockResolvedValue(envelope(updated))

    const result = await updateAlertRule('r1', input)

    expect(api.put).toHaveBeenCalledWith('/alert-rules/r1', input)
    expect(result).toEqual(updated)
  })
})

describe('Geofences API helpers', () => {
  it('getGeofences() calls GET /geofences', async () => {
    const geofences = [{ id: 'g1', name: 'Zone 1' }]
    api.get.mockResolvedValue(envelope(geofences))

    const result = await getGeofences()

    expect(api.get).toHaveBeenCalledWith('/geofences')
    expect(result).toEqual(geofences)
  })

  it('getGeofencesPage(params) returns paginated geofences', async () => {
    const payload = {
      items: [{ id: 'g1', name: 'Zone 1' }],
      pagination: { page: 1, page_size: 20, total: 1, total_pages: 1 },
    }
    api.get.mockResolvedValue(envelope(payload))

    const result = await getGeofencesPage({ page: 1, page_size: 20, status: 'active' })

    expect(api.get).toHaveBeenCalledWith('/geofences', {
      params: { page: 1, page_size: 20, status: 'active' },
    })
    expect(result.pagination.total).toBe(1)
  })

  it('getGeofence(id) calls GET /geofences/:id', async () => {
    const geofence = { id: 'g9', name: 'Zone' }
    api.get.mockResolvedValue(envelope(geofence))

    const result = await getGeofence('g9')

    expect(api.get).toHaveBeenCalledWith('/geofences/g9')
    expect(result).toEqual(geofence)
  })

  it('createGeofence(data) calls POST /geofences', async () => {
    const created = { id: 'g1', name: 'New Zone' }
    api.post.mockResolvedValue(envelope(created))

    const result = await createGeofence({ name: 'New Zone', geometry: {} })

    expect(api.post).toHaveBeenCalledWith('/geofences', { name: 'New Zone', geometry: {} })
    expect(result).toEqual(created)
  })

  it('updateGeofence(id, data) calls PUT /geofences/:id', async () => {
    const updated = { id: 'g1', name: 'Renamed' }
    api.put.mockResolvedValue(envelope(updated))

    const result = await updateGeofence('g1', { name: 'Renamed' })

    expect(api.put).toHaveBeenCalledWith('/geofences/g1', { name: 'Renamed' })
    expect(result).toEqual(updated)
  })

  it('deleteGeofence(id) calls DELETE /geofences/:id', async () => {
    api.delete.mockResolvedValue(envelope(null))

    await deleteGeofence('g1')

    expect(api.delete).toHaveBeenCalledWith('/geofences/g1')
  })
})

describe('Users API helpers', () => {
  it('getUsers() calls GET /users', async () => {
    const users = [{ id: 'u1', username: 'admin' }]
    api.get.mockResolvedValue(envelope(users))

    const result = await getUsers()

    expect(api.get).toHaveBeenCalledWith('/users')
    expect(result).toEqual(users)
  })

  it('createUser(data) calls POST /users', async () => {
    const created = { id: 'u1', username: 'newuser' }
    api.post.mockResolvedValue(envelope(created))

    const result = await createUser({ username: 'newuser', password: 'secret' })

    expect(api.post).toHaveBeenCalledWith('/users', { username: 'newuser', password: 'secret' })
    expect(result).toEqual(created)
  })

  it('deleteUser(id) calls DELETE /users/:id', async () => {
    api.delete.mockResolvedValue(envelope(null))

    await deleteUser('u1')

    expect(api.delete).toHaveBeenCalledWith('/users/u1')
  })
})

describe('Roles API helpers', () => {
  it('getRoles() calls GET /roles', async () => {
    const roles = [{ id: 'r1', name: 'admin' }]
    api.get.mockResolvedValue(envelope(roles))

    const result = await getRoles()

    expect(api.get).toHaveBeenCalledWith('/roles')
    expect(result).toEqual(roles)
  })

  it('assignPermissions(roleId, data) calls POST /roles/:id/permissions', async () => {
    const updated = { id: 'r1', permissions: ['devices:read'] }
    api.post.mockResolvedValue(envelope(updated))

    const result = await assignPermissions('r1', { permissions: ['devices:read'] })

    expect(api.post).toHaveBeenCalledWith('/roles/r1/permissions', {
      permissions: ['devices:read'],
    })
    expect(result).toEqual(updated)
  })
})

describe('Unknown Devices API helpers', () => {
  it('getUnknownDevicesPage(params) returns paginated unknown devices', async () => {
    const payload = {
      items: [{ id: 'u1', protocol: 'jtt808', status: 'new' }],
      pagination: { page: 1, page_size: 20, total: 1, total_pages: 1 },
    }
    api.get.mockResolvedValue(envelope(payload))

    const result = await getUnknownDevicesPage({ page: 1, page_size: 20, status: 'new' })

    expect(api.get).toHaveBeenCalledWith('/unknown-devices', {
      params: { page: 1, page_size: 20, status: 'new' },
    })
    expect(result.items).toHaveLength(1)
  })

  it('getUnknownDevices(params) keeps array adapter compatibility', async () => {
    const payload = {
      items: [{ id: 'u1', protocol: 'jtt808', status: 'new' }],
      pagination: { page: 1, page_size: 20, total: 1, total_pages: 1 },
    }
    api.get.mockResolvedValue(envelope(payload))

    const result = await getUnknownDevices({ status: 'new' })

    expect(result).toEqual(payload.items)
  })
})

describe('error propagation across helpers', () => {
  // One representative per HTTP verb to confirm extractData/then chains
  // surface rejections instead of swallowing them.
  it('GET helpers reject on failure', async () => {
    api.get.mockRejectedValue(new Error('not found'))
    await expect(getDevice('x')).rejects.toThrow('not found')
  })

  it('POST helpers reject on failure', async () => {
    api.post.mockRejectedValue(new Error('conflict'))
    await expect(createVehicle({})).rejects.toThrow('conflict')
  })

  it('PUT helpers reject on failure', async () => {
    api.put.mockRejectedValue(new Error('forbidden'))
    await expect(updateFleet('x', {})).rejects.toThrow('forbidden')
  })

  it('DELETE helpers reject on failure', async () => {
    api.delete.mockRejectedValue(new Error('gone'))
    await expect(deleteGeofence('x')).rejects.toThrow('gone')
  })

  it('PATCH helpers reject on failure', async () => {
    api.patch.mockRejectedValue(new Error('bad ack'))
    await expect(acknowledgeAlert('x')).rejects.toThrow('bad ack')
  })
})
