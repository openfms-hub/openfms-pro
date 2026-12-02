import type { Device } from '../types'

// Gateway publishes raw NormalizedTelemetry on Redis, keyed by the protocol-side device id
// (phone / IMEI, possibly zero-padded such as 013800001002). It carries no asset_id, so the
// map resolves the bound asset from the devices it already loaded.

function stripLeadingZeros(value?: string | null): string {
  return (value ?? '').trim().replace(/^0+/, '')
}

export function deviceProtocolIds(device: Device): string[] {
  const values = [
    device.imei,
    device.device_id,
    device.phone,
    ...(device.identities ?? []).flatMap(identity => [identity.raw_value, identity.normalized_value]),
  ]
  return values.map(stripLeadingZeros).filter(Boolean)
}

export function findDeviceByProtocolId(devices: Device[], protocolId?: string | null): Device | undefined {
  const key = stripLeadingZeros(protocolId)
  if (!key) return undefined
  return devices.find(device => device.id === protocolId || deviceProtocolIds(device).includes(key))
}

/**
 * Returns the telemetry payload with asset_id / asset_name / device_name filled in from the
 * device's bound asset. The payload is returned unchanged when it already has an asset_id or
 * no loaded device with a bound asset matches its device id.
 */
export function withBoundAsset<T extends Record<string, any>>(raw: T, devices: Device[]): T {
  if (raw.asset_id ?? raw.AssetID ?? raw.assetID) return raw
  const device = findDeviceByProtocolId(devices, raw.device_id ?? raw.DeviceID ?? raw.deviceID)
  const asset = device?.bound_asset
  if (!device || !asset?.id) return raw
  return {
    ...raw,
    asset_id: asset.id,
    asset_name: asset.name || asset.code,
    device_name: device.name || device.device_id,
  }
}
