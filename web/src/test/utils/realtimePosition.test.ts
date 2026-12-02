import { describe, expect, it } from 'vitest'
import { findDeviceByProtocolId, withBoundAsset } from '../../utils/realtimePosition'
import type { Device } from '../../types'

const asset = { id: 'asset-1', asset_type: 'vehicle', code: '沪A1002', name: '沪A1002' }

function makeDevice(over: Partial<Device> = {}): Device {
  return {
    id: 'device-uuid-1',
    name: 'Terminal-1002',
    device_id: '13800001002',
    status: 'online',
    bound_asset: asset,
    ...over,
  }
}

describe('findDeviceByProtocolId', () => {
  it('matches device_id, imei and phone ignoring leading zeros', () => {
    const device = makeDevice({ device_id: 'dev-x', imei: '860000000002', phone: '13800001002' })
    expect(findDeviceByProtocolId([device], '013800001002')).toBe(device)
    expect(findDeviceByProtocolId([device], '860000000002')).toBe(device)
  })

  it('matches identities raw and normalized values', () => {
    const device = makeDevice({
      device_id: 'dev-x',
      identities: [{ id: 'i1', protocol: 'jtt808', identity_type: 'terminal_id', raw_value: '013800001002', normalized_value: '13800001002', status: 'active' }],
    })
    expect(findDeviceByProtocolId([device], '13800001002')).toBe(device)
  })

  it('returns undefined for empty or unknown ids', () => {
    const device = makeDevice()
    expect(findDeviceByProtocolId([device], '')).toBeUndefined()
    expect(findDeviceByProtocolId([device], '000')).toBeUndefined()
    expect(findDeviceByProtocolId([device], '99999')).toBeUndefined()
  })
})

describe('withBoundAsset', () => {
  const raw: Record<string, any> = { DeviceID: '013800001002', Latitude: 31.2, Longitude: 121.4, Speed: 10, Heading: 90 }

  it('adds asset_id from the bound asset of the matching device', () => {
    const result = withBoundAsset(raw, [makeDevice()])
    expect(result.asset_id).toBe('asset-1')
    expect(result.asset_name).toBe('沪A1002')
    expect(result.device_name).toBe('Terminal-1002')
    expect(result.DeviceID).toBe('013800001002')
  })

  it('keeps an existing asset_id untouched', () => {
    const withAsset = { ...raw, asset_id: 'asset-9' }
    expect(withBoundAsset(withAsset, [makeDevice()])).toBe(withAsset)
  })

  it('returns the payload unchanged when no device matches or the device has no bound asset', () => {
    expect(withBoundAsset(raw, [])).toBe(raw)
    expect(withBoundAsset(raw, [makeDevice({ bound_asset: null })])).toBe(raw)
  })
})
