import type { DeviceModel } from '../types'

export const fallbackDeviceModels: DeviceModel[] = [
  {
    id: 'fallback-demo-jtt808-tracker',
    vendor: { id: 'fallback-openfms-demo', code: 'demo', name: 'OpenFMS Demo', status: 'active' },
    model_code: 'demo-jtt808-tracker',
    name: 'Demo JT/T 808 GPS Tracker',
    device_type: 'gps_tracker',
    supported_protocols: ['jtt808'],
    capabilities: { positioning: ['gps', 'beidou'], commands: ['position_query'] },
    status: 'active',
  },
  {
    id: 'fallback-demo-mdvr',
    vendor: { id: 'fallback-openfms-demo', code: 'demo', name: 'OpenFMS Demo', status: 'active' },
    model_code: 'demo-mdvr',
    name: 'Demo MDVR',
    device_type: 'mdvr',
    supported_protocols: ['jtt808', 'jtt1078'],
    capabilities: { positioning: ['gps', 'beidou'], media: { video: true, channels: 4, audio: true }, sensors: ['fuel', 'door'], algorithms: ['adas', 'dms'], commands: ['position_query', 'start_video_stream', 'stop_video_stream'] },
    status: 'active',
  },
  {
    id: 'fallback-demo-teltonika-fmb',
    vendor: { id: 'fallback-teltonika', code: 'teltonika', name: 'Teltonika', status: 'active' },
    model_code: 'demo-teltonika-fmb',
    name: 'Demo Teltonika FMB Tracker',
    device_type: 'gps_tracker',
    supported_protocols: ['teltonika_fmb'],
    capabilities: { positioning: ['gps'], commands: ['position_query'] },
    status: 'active',
  },
]

export function modelLabel(model: DeviceModel) {
  return `${model.vendor?.name || model.vendor?.code || '-'} / ${model.name || model.model_code}`
}

export function defaultProtocolForModel(model?: DeviceModel | null, fallback = 'jtt808') {
  return model?.supported_protocols?.[0] || fallback
}

export function defaultIdentityTypeForProtocol(protocol?: string | null) {
  switch (protocol) {
    case 'teltonika_fmb':
    case 'teltonika':
      return 'imei'
    case 'jtt808':
    case 'jtt1078':
      return 'terminal_id'
    default:
      return 'vendor_device_id'
  }
}

export function findModelByCode(models: DeviceModel[], modelCode?: string | null) {
  return models.find(model => model.model_code === modelCode)
}

export function capabilitySummary(model?: DeviceModel | null) {
  if (!model?.capabilities) return []
  const caps = model.capabilities
  const commands = Array.isArray(caps.commands) ? caps.commands : []
  const media = typeof caps.media === 'object' && caps.media !== null ? caps.media as Record<string, any> : {}
  const items: string[] = []

  if (Array.isArray(caps.positioning) || caps.position === true || commands.includes('position_query')) {
    items.push('position')
  }
  if (media.video === true || caps.video_live === true || commands.includes('start_video_stream')) {
    items.push('video_live')
  }
  if (media.channels || caps.media_channels === true) {
    items.push('media_channels')
  }
  if (commands.length || caps.remote_command === true) {
    items.push('remote_command')
  }
  if (Array.isArray(caps.sensors) || caps.io === true) {
    items.push('sensor_io')
  }
  return Array.from(new Set(items))
}
