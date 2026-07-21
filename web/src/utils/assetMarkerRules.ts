import type { AssetMarkerRule, AssetMarkerRuleInput, AssetMarkerStateKey, BoundAsset, DevicePosition, VehicleAsset } from '../types'

export const markerIconOptions = ['vehicle', 'truck', 'bus', 'van', 'ship', 'person', 'pet', 'drone', 'default_asset']

export const defaultMarkerRules: AssetMarkerRuleInput[] = [
  { asset_type: 'vehicle', state_key: 'alert_active', icon_key: 'vehicle', color: '#dc2626', priority: 10, label: 'Active alert', description: 'Asset has open alerts', enabled: true },
  { asset_type: 'vehicle', state_key: 'stale', icon_key: 'vehicle', color: '#f59e0b', priority: 20, label: 'Data stale', description: 'Asset telemetry is stale', enabled: true },
  { asset_type: 'vehicle', state_key: 'offline', icon_key: 'vehicle', color: '#64748b', priority: 30, label: 'Offline', description: 'Asset is offline', enabled: true },
  { asset_type: 'vehicle', state_key: 'online_moving', icon_key: 'vehicle', color: '#16a34a', priority: 40, label: 'Moving', description: 'Asset is online and moving', enabled: true },
  { asset_type: 'vehicle', state_key: 'online_stopped', icon_key: 'vehicle', color: '#2563eb', priority: 50, label: 'Stopped', description: 'Asset is online but stopped', enabled: true },
  { asset_type: 'vehicle', state_key: 'unknown', icon_key: 'vehicle', color: '#475569', priority: 60, label: 'Unknown', description: 'Asset state is unknown', enabled: true },
]

export function toMarkerRuleInputs(rules: AssetMarkerRule[]): AssetMarkerRuleInput[] {
  const rows = rules.length ? rules : defaultMarkerRules
  return rows.map(rule => ({
    id: rule.id,
    asset_type: rule.asset_type,
    state_key: rule.state_key,
    icon_key: rule.icon_key,
    color: rule.color,
    priority: rule.priority,
    label: rule.label,
    description: rule.description,
    enabled: rule.enabled,
  })).sort((a, b) => a.priority - b.priority)
}

export function assetTypeCode(asset?: VehicleAsset | BoundAsset) {
  return ((asset as VehicleAsset | undefined)?.asset_type || (asset as BoundAsset | undefined)?.asset_type || 'vehicle').toLowerCase()
}

export function assetHasOpenAlert(asset?: VehicleAsset | BoundAsset) {
  return Boolean((asset as VehicleAsset | undefined)?.open_alert_count && (asset as VehicleAsset).open_alert_count! > 0)
}

export function resolveAssetMarkerState(asset?: VehicleAsset | BoundAsset, position?: DevicePosition | null): AssetMarkerStateKey {
  if (assetHasOpenAlert(asset)) return 'alert_active'
  const lastSeen = position?.ts || (asset as VehicleAsset | undefined)?.last_telemetry_at
  if (lastSeen && Date.now() - new Date(lastSeen).getTime() > 15 * 60 * 1000) return 'stale'
  const onlineStatus = (asset as VehicleAsset | undefined)?.online_status || position?.status
  if (onlineStatus === 'offline') return 'offline'
  if (onlineStatus === 'online') {
    const motion = (asset as VehicleAsset | undefined)?.motion_status
    if (motion === 'moving' || (position?.speed ?? 0) > 1) return 'online_moving'
    return 'online_stopped'
  }
  return 'unknown'
}

export function findAssetMarkerRule(rules: AssetMarkerRuleInput[], assetType: string, stateKey: AssetMarkerStateKey) {
  const enabledRules = (rules.length ? rules : defaultMarkerRules).filter(rule => rule.enabled)
  return enabledRules.find(rule => rule.asset_type === assetType && rule.state_key === stateKey)
    || enabledRules.find(rule => rule.asset_type === 'vehicle' && rule.state_key === stateKey)
    || enabledRules.find(rule => rule.state_key === 'unknown')
    || defaultMarkerRules.find(rule => rule.state_key === stateKey)
    || defaultMarkerRules[defaultMarkerRules.length - 1]
}

export function markerLabel(iconKey: string, assetType: string) {
  const labels: Record<string, string> = {
    vehicle: 'V',
    truck: 'T',
    bus: 'B',
    van: 'V',
    ship: 'S',
    drone: 'D',
    person: 'P',
    pet: 'P',
    default_asset: 'A',
  }
  return labels[iconKey] || assetType.slice(0, 1).toUpperCase() || 'A'
}
