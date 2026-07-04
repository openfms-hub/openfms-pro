export interface Device {
  id: string
  name: string
  imei: string
  device_id: string
  phone: string
  protocol: string
  status: string
  vehicle_id: string | null
  tenant_id: string
  created_at: string
  updated_at: string
}

export interface Vehicle {
  id: string
  plate: string
  model: string
  brand: string
  color: string
  year: number
  device_id: string | null
  fleet_id: string | null
  tenant_id: string
  created_at: string
  updated_at: string
}

export interface Fleet {
  id: string
  name: string
  description: string
  tenant_id: string
  created_at: string
  updated_at: string
}

export interface Alert {
  id: string
  device_id: string
  type: string
  severity: string
  detail: string
  acknowledged: boolean
  tenant_id: string
  created_at: string
}

export interface Geofence {
  id: string
  name: string
  description: string
  geometry: any
  tenant_id: string
  created_at: string
  updated_at: string
}

export interface TelemetryRecord {
  device_id: string
  ts: string
  latitude: number
  longitude: number
  altitude: number
  speed: number
  heading: number
  ignition: boolean
  odometer: number
  fuel_level: number | null
  temperature: number | null
}

export interface TelemetryStats {
  device_id: string
  start_time: string
  end_time: string
  mileage: number
  online_seconds: number
  alert_count: number
}

export interface User {
  id: string
  username: string
  display_name: string
  email: string
  roles: string[]
  permissions: string[]
}

export interface LoginRequest {
  username: string
  password: string
}

export interface LoginResponse {
  access_token: string
  refresh_token: string
  expires_in: number
  user: User
}

export interface PaginatedResponse<T> {
  data: T[]
  total: number
  page: number
  page_size: number
}

export interface DevicePosition {
  device_id: string
  latitude: number
  longitude: number
  speed: number
  heading: number
  ts: string
  status: 'online' | 'offline' | 'alert'
}
