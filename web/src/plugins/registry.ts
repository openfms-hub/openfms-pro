import type { ReactNode } from 'react'

export interface RouteDef {
  path: string
  element: ReactNode
}

export interface MenuItemDef {
  label: string
  icon?: string
  path: string
  position?: number
}

export interface PermissionDef {
  name: string
  description: string
}

export interface PluginManifest {
  name: string
  version: string
  routes: RouteDef[]
  menuItems: MenuItemDef[]
  permissions: PermissionDef[]
}

const plugins: PluginManifest[] = []

export function registerPlugin(manifest: PluginManifest) {
  plugins.push(manifest)
}

export function getPlugins(): PluginManifest[] {
  return plugins
}
