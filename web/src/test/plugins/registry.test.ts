import { describe, it, expect, beforeEach } from 'vitest'
import { registerPlugin, getPlugins, type PluginManifest } from '../../plugins/registry'

describe('Plugin Registry', () => {
  beforeEach(() => {
    const plugins = getPlugins()
    plugins.length = 0
  })

  it('starts with empty plugin list', () => {
    expect(getPlugins()).toHaveLength(0)
  })

  it('registers a plugin', () => {
    const manifest: PluginManifest = {
      name: 'test-plugin',
      version: '1.0.0',
      routes: [{ path: '/test', element: null as any }],
      menuItems: [{ label: 'Test', path: '/test' }],
      permissions: [{ name: 'test:read', description: 'Read test' }],
    }
    registerPlugin(manifest)

    const plugins = getPlugins()
    expect(plugins).toHaveLength(1)
    expect(plugins[0].name).toBe('test-plugin')
    expect(plugins[0].version).toBe('1.0.0')
  })

  it('registers multiple plugins', () => {
    registerPlugin({ name: 'plugin-a', version: '1.0.0', routes: [], menuItems: [], permissions: [] })
    registerPlugin({ name: 'plugin-b', version: '2.0.0', routes: [], menuItems: [], permissions: [] })

    expect(getPlugins()).toHaveLength(2)
  })

  it('preserves plugin route definitions', () => {
    const manifest: PluginManifest = {
      name: 'route-plugin',
      version: '1.0.0',
      routes: [
        { path: '/dashboard', element: null as any },
        { path: '/settings', element: null as any },
      ],
      menuItems: [],
      permissions: [],
    }
    registerPlugin(manifest)
    const [plugin] = getPlugins()
    expect(plugin.routes).toHaveLength(2)
    expect(plugin.routes[0].path).toBe('/dashboard')
  })

  it('preserves plugin menu items with optional fields', () => {
    registerPlugin({
      name: 'menu-plugin',
      version: '1.0.0',
      routes: [],
      menuItems: [
        { label: 'Home', icon: 'home', path: '/home', position: 1 },
        { label: 'Settings', path: '/settings' },
      ],
      permissions: [],
    })
    const [plugin] = getPlugins()
    expect(plugin.menuItems).toHaveLength(2)
    expect(plugin.menuItems[0].icon).toBe('home')
    expect(plugin.menuItems[0].position).toBe(1)
    expect(plugin.menuItems[1].icon).toBeUndefined()
  })

  it('preserves permission definitions', () => {
    registerPlugin({
      name: 'perm-plugin',
      version: '1.0.0',
      routes: [],
      menuItems: [],
      permissions: [
        { name: 'perm:read', description: 'Read permission' },
        { name: 'perm:write', description: 'Write permission' },
      ],
    })
    const [plugin] = getPlugins()
    expect(plugin.permissions).toHaveLength(2)
    expect(plugin.permissions[1].name).toBe('perm:write')
  })
})
