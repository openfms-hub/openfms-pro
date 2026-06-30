import { describe, it, expect, vi, beforeEach } from 'vitest'
import axios from 'axios'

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
  getDeviceLocation, getDeviceTrack, getDeviceStats,
  getVehicles, getVehicle, createVehicle, updateVehicle, deleteVehicle,
  getFleets, getFleet, createFleet, updateFleet, deleteFleet,
  getAlerts, acknowledgeAlert,
  getGeofences, getGeofence, createGeofence, updateGeofence, deleteGeofence,
  getUsers, createUser, deleteUser,
  getRoles, assignPermissions,
} from '../../api/client'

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
    const devices = [{ id: 'd1', device_id: 'DEV1', name: 'Truck A' }]
    api.get.mockResolvedValue(envelope(devices))

    const result = await getDevices()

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

  it('getDeviceLocation(deviceId) calls GET /devices/:id/location', async () => {
    const loc = { device_id: 'd1', latitude: 1, longitude: 2, speed: 0, heading: 0, ts: 't', status: 'online' }
    api.get.mockResolvedValue(envelope(loc))

    const result = await getDeviceLocation('d1')

    expect(api.get).toHaveBeenCalledWith('/devices/d1/location')
    expect(result).toEqual(loc)
  })

  it('getDeviceTrack(deviceId, params) calls GET /devices/:id/track with start/end', async () => {
    const track = [{ lat: 1, lng: 2 }]
    api.get.mockResolvedValue(envelope(track))

    const result = await getDeviceTrack('d1', { start: '2026-01-01', end: '2026-01-02' })

    expect(api.get).toHaveBeenCalledWith('/devices/d1/track', {
      params: { start: '2026-01-01', end: '2026-01-02' },
    })
    expect(result).toEqual(track)
  })

  it('getDeviceTrack(deviceId) works without params', async () => {
    api.get.mockResolvedValue(envelope([]))

    await getDeviceTrack('d1')

    expect(api.get).toHaveBeenCalledWith('/devices/d1/track', { params: undefined })
  })

  it('getDeviceStats(deviceId, params) calls GET /devices/:id/stats', async () => {
    const stats = { avg_speed: 30, max_speed: 90, total_distance: 100, moving_hours: 2, data_points: 50 }
    api.get.mockResolvedValue(envelope(stats))

    const result = await getDeviceStats('d1', { start: 's', end: 'e' })

    expect(api.get).toHaveBeenCalledWith('/devices/d1/stats', {
      params: { start: 's', end: 'e' },
    })
    expect(result).toEqual(stats)
  })
})

describe('Vehicles API helpers', () => {
  it('getVehicles() calls GET /vehicles', async () => {
    const vehicles = [{ id: 'v1', plate: 'ABC123' }]
    api.get.mockResolvedValue(envelope(vehicles))

    const result = await getVehicles()

    expect(api.get).toHaveBeenCalledWith('/vehicles', { params: undefined })
    expect(result).toEqual(vehicles)
  })

  it('getVehicles(params) forwards params', async () => {
    api.get.mockResolvedValue(envelope([]))

    await getVehicles({ fleet_id: 'f1' })

    expect(api.get).toHaveBeenCalledWith('/vehicles', { params: { fleet_id: 'f1' } })
  })

  it('getVehicle(id) calls GET /vehicles/:id', async () => {
    const vehicle = { id: 'v9', plate: 'ZZZ' }
    api.get.mockResolvedValue(envelope(vehicle))

    const result = await getVehicle('v9')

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

describe('Fleets API helpers', () => {
  it('getFleets() calls GET /fleets', async () => {
    const fleets = [{ id: 'f1', name: 'Fleet One' }]
    api.get.mockResolvedValue(envelope(fleets))

    const result = await getFleets()

    expect(api.get).toHaveBeenCalledWith('/fleets')
    expect(result).toEqual(fleets)
  })

  it('getFleet(id) calls GET /fleets/:id', async () => {
    const fleet = { id: 'f9', name: 'Solo' }
    api.get.mockResolvedValue(envelope(fleet))

    const result = await getFleet('f9')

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

  it('acknowledgeAlert(id) calls PATCH /alerts/:id/ack', async () => {
    const acked = { id: 'a1', acknowledged: true }
    api.patch.mockResolvedValue(envelope(acked))

    const result = await acknowledgeAlert('a1')

    // PATCH, not POST — a common regression target.
    expect(api.patch).toHaveBeenCalledTimes(1)
    expect(api.patch).toHaveBeenCalledWith('/alerts/a1/ack', undefined, undefined)
    expect(result).toEqual(acked)
  })
})

describe('Geofences API helpers', () => {
  it('getGeofences() calls GET /geofences', async () => {
    const geofences = [{ id: 'g1', name: 'Zone 1' }]
    api.get.mockResolvedValue(envelope(geofences))

    const result = await getGeofences()

    expect(api.get).toHaveBeenCalledWith('/geofences', undefined)
    expect(result).toEqual(geofences)
  })

  it('getGeofence(id) calls GET /geofences/:id', async () => {
    const geofence = { id: 'g9', name: 'Zone' }
    api.get.mockResolvedValue(envelope(geofence))

    const result = await getGeofence('g9')

    expect(api.get).toHaveBeenCalledWith('/geofences/g9', undefined)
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

    expect(api.delete).toHaveBeenCalledWith('/geofences/g1', undefined)
  })
})

describe('Users API helpers', () => {
  it('getUsers() calls GET /users', async () => {
    const users = [{ id: 'u1', username: 'admin' }]
    api.get.mockResolvedValue(envelope(users))

    const result = await getUsers()

    expect(api.get).toHaveBeenCalledWith('/users', undefined)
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

    expect(api.delete).toHaveBeenCalledWith('/users/u1', undefined)
  })
})

describe('Roles API helpers', () => {
  it('getRoles() calls GET /roles', async () => {
    const roles = [{ id: 'r1', name: 'admin' }]
    api.get.mockResolvedValue(envelope(roles))

    const result = await getRoles()

    expect(api.get).toHaveBeenCalledWith('/roles', undefined)
    expect(result).toEqual(roles)
  })

  it('assignPermissions(roleId, data) calls PUT /roles/:id/permissions', async () => {
    const updated = { id: 'r1', permissions: ['devices:read'] }
    api.put.mockResolvedValue(envelope(updated))

    const result = await assignPermissions('r1', { permissions: ['devices:read'] })

    expect(api.put).toHaveBeenCalledWith('/roles/r1/permissions', {
      permissions: ['devices:read'],
    })
    expect(result).toEqual(updated)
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

describe('axios.create configuration sanity (co-located)', () => {
  it('configured the instance once with the expected baseURL', () => {
    expect(axios.create).toHaveBeenCalledWith({
      baseURL: '/api',
      headers: { 'Content-Type': 'application/json' },
    })
  })
})
