import { useEffect, useMemo, useState } from 'react'
import { Link } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { getAssetMarkerRules, getDeviceModels, getDeviceVendors, getMapProviders, getMapSettings, replaceAssetMarkerRules } from '../api/client'
import { ResourceDrawer, ResourceEmptyState, ResourceErrorState, ResourceTable, type ResourceColumn } from '../components/resource'
import { useAuth } from '../hooks/useAuth'
import { useOrganizationScope } from '../hooks/useOrganizationScope'
import type { AssetMarkerRuleInput, DeviceModel, DeviceVendor, MapProvider, MapSettings as MapSettingsType } from '../types'
import { defaultMarkerRules, markerIconOptions, toMarkerRuleInputs } from '../utils/assetMarkerRules'
import { capabilitySummary, fallbackDeviceModels, modelLabel } from '../utils/deviceModels'

const dictionaryGroups = [
  { code: 'device.status', canonical: ['active', 'inactive', 'suspended', 'retired'], configurable: false },
  { code: 'device.lifecycle', canonical: ['inventory', 'installed', 'repair', 'lost', 'retired'], configurable: false },
  { code: 'asset.status', canonical: ['active', 'inactive', 'archived'], configurable: false },
  { code: 'asset.lifecycle', canonical: ['planned', 'operating', 'maintenance', 'retired'], configurable: true },
  { code: 'alert.severity', canonical: ['info', 'warning', 'critical'], configurable: false },
  { code: 'command.status', canonical: ['queued', 'dispatching', 'sent', 'succeeded', 'failed', 'timeout', 'cancelled'], configurable: false },
]

function credentialLabel(provider?: MapProvider | null) {
  if (!provider) return '-'
  if (!provider.credential_required) return 'not_required'
  return provider.credential_status || 'unknown'
}

function protocolsFromModels(models: DeviceModel[]) {
  return Array.from(new Set(models.flatMap(model => model.supported_protocols || []))).sort()
}

function typesFromModels(models: DeviceModel[]) {
  return Array.from(new Set(models.map(model => model.device_type).filter(Boolean))).sort()
}

export default function SystemSettings() {
  const { t } = useTranslation()
  const { user } = useAuth()
  const { hasTenantScope, loading: scopeLoading } = useOrganizationScope()
  const [vendors, setVendors] = useState<DeviceVendor[]>([])
  const [models, setModels] = useState<DeviceModel[]>([])
  const [mapSettings, setMapSettings] = useState<MapSettingsType | null>(null)
  const [mapProviders, setMapProviders] = useState<MapProvider[]>([])
  const [loading, setLoading] = useState(true)
  const [failed, setFailed] = useState(false)
  const [selectedModel, setSelectedModel] = useState<DeviceModel | null>(null)
  const [vendorFilter, setVendorFilter] = useState('')
  const [protocolFilter, setProtocolFilter] = useState('')
  const [typeFilter, setTypeFilter] = useState('')
  const [markerRules, setMarkerRules] = useState<AssetMarkerRuleInput[]>([])
  const [markerSaveError, setMarkerSaveError] = useState('')
  const [markerSaved, setMarkerSaved] = useState(false)
  const [markerSaving, setMarkerSaving] = useState(false)

  const canRead = Boolean(user?.permissions.includes('dictionary:read'))
  const canWrite = Boolean(user?.permissions.includes('dictionary:write') && hasTenantScope)
  const defaultProvider = useMemo(() => mapProviders.find(provider => provider.is_default || provider.code === mapSettings?.provider), [mapProviders, mapSettings])
  const protocolOptions = useMemo(() => protocolsFromModels(models), [models])
  const typeOptions = useMemo(() => typesFromModels(models), [models])
  const filteredModels = useMemo(() => models.filter(model => {
    if (vendorFilter && model.vendor?.code !== vendorFilter && model.vendor?.id !== vendorFilter) return false
    if (protocolFilter && !model.supported_protocols?.includes(protocolFilter)) return false
    if (typeFilter && model.device_type !== typeFilter) return false
    return true
  }), [models, vendorFilter, protocolFilter, typeFilter])

  useEffect(() => {
    if (!canRead) {
      setLoading(false)
      return
    }
    setLoading(true)
    setFailed(false)
    Promise.all([
      getDeviceVendors({ status: 'active' }),
      getDeviceModels({ status: 'active' }),
      getMapSettings(),
      getMapProviders(),
      getAssetMarkerRules(),
    ]).then(([vendorRows, modelRows, settings, providers, ruleRows]) => {
      setVendors(vendorRows)
      setModels(modelRows.length ? modelRows : fallbackDeviceModels)
      setMapSettings(settings)
      setMapProviders(providers)
      setMarkerRules(toMarkerRuleInputs(ruleRows))
    }).catch(() => {
      setVendors([])
      setModels(fallbackDeviceModels)
      setMapSettings(null)
      setMapProviders([])
      setMarkerRules(defaultMarkerRules)
      setFailed(true)
    }).finally(() => setLoading(false))
  }, [canRead])

  const updateMarkerRule = (index: number, patch: Partial<AssetMarkerRuleInput>) => {
    setMarkerSaved(false)
    setMarkerSaveError('')
    setMarkerRules(rules => rules.map((rule, currentIndex) => currentIndex === index ? { ...rule, ...patch } : rule))
  }

  const saveMarkerRules = async () => {
    if (!canWrite) return
    setMarkerSaving(true)
    setMarkerSaved(false)
    setMarkerSaveError('')
    try {
      const saved = await replaceAssetMarkerRules(markerRules)
      setMarkerRules(toMarkerRuleInputs(saved))
      setMarkerSaved(true)
    } catch {
      setMarkerSaveError(t('system_settings.marker_rules_save_failed'))
    } finally {
      setMarkerSaving(false)
    }
  }

  const resetMarkerRules = () => {
    setMarkerRules(defaultMarkerRules)
    setMarkerSaved(false)
    setMarkerSaveError('')
  }

  const modelColumns = useMemo<ResourceColumn<DeviceModel>[]>(() => [
    { key: 'model', header: t('system_settings.model'), render: model => <strong>{model.name || model.model_code}</strong> },
    { key: 'vendor', header: t('system_settings.vendor'), render: model => model.vendor?.name || model.vendor?.code || '-' },
    { key: 'type', header: t('device.type'), render: model => model.device_type || '-' },
    { key: 'protocols', header: t('system_settings.protocols'), render: model => model.supported_protocols?.join(', ') || '-' },
    { key: 'capabilities', header: t('system_settings.capabilities'), render: model => <div className="tag-row">{capabilitySummary(model).map(item => <span className="badge badge-active" key={item}>{t(`device.capabilities.${item}`)}</span>)}</div> },
    { key: 'actions', header: t('common.action'), render: model => <button className="btn-secondary" type="button" onClick={() => setSelectedModel(model)}>{t('common.view')}</button> },
  ], [t])

  if (scopeLoading || loading) return <div className="page"><p>{t('common.loading')}</p></div>
  if (!canRead) return <div className="page"><ResourceErrorState label={t('scope.permission_denied')} /></div>

  return (
    <div className="page">
      <div className="page-header">
        <div>
          <h2>{t('system_settings.title')}</h2>
          <p className="section-helper">{t('system_settings.subtitle')}</p>
        </div>
      </div>

      {failed ? <ResourceErrorState label={t('system_settings.load_failed')} /> : null}
      {!canWrite ? <p className="warning-banner">{hasTenantScope ? t('system_settings.readonly_permission') : t('system_settings.tenant_scope_required')}</p> : null}

      <section className="settings-summary">
        <h3>{t('system_settings.overview')}</h3>
        <div className="summary-grid">
          <div><span>{t('system_settings.device_vendors')}</span><strong>{vendors.length}</strong></div>
          <div><span>{t('system_settings.device_models')}</span><strong>{models.length}</strong></div>
          <div><span>{t('system_settings.default_map')}</span><strong>{defaultProvider?.name || mapSettings?.provider || '-'}</strong></div>
          <div><span>{t('system_settings.config_mode')}</span><strong>{canWrite ? t('system_settings.writable') : t('system_settings.readonly')}</strong></div>
        </div>
      </section>

      <div className={`system-settings-catalog-layout ${selectedModel ? 'has-drawer' : ''}`}>
        <section className="settings-section">
          <div className="section-header-inline">
            <div>
              <h3>{t('system_settings.device_catalog')}</h3>
              <p className="section-helper">{t('system_settings.device_catalog_hint')}</p>
            </div>
            <Link className="text-link" to="/devices">{t('system_settings.used_by_devices')}</Link>
          </div>
          <div className="system-settings-filter-bar">
            <form className="resource-filter-form" onSubmit={event => event.preventDefault()}>
              <label className="field-inline"><span>{t('system_settings.vendor')}</span><select aria-label={t('system_settings.vendor')} value={vendorFilter} onChange={event => setVendorFilter(event.target.value)}><option value="">{t('common.all')}</option>{vendors.map(vendor => <option key={vendor.id} value={vendor.code || vendor.id}>{vendor.name || vendor.code}</option>)}</select></label>
              <label className="field-inline"><span>{t('system_settings.protocol')}</span><select aria-label={t('system_settings.protocol')} value={protocolFilter} onChange={event => setProtocolFilter(event.target.value)}><option value="">{t('common.all')}</option>{protocolOptions.map(protocol => <option key={protocol} value={protocol}>{protocol}</option>)}</select></label>
              <label className="field-inline"><span>{t('device.type')}</span><select aria-label={t('device.type')} value={typeFilter} onChange={event => setTypeFilter(event.target.value)}><option value="">{t('common.all')}</option>{typeOptions.map(type => <option key={type} value={type}>{type}</option>)}</select></label>
              <button className="btn-secondary" type="button" onClick={() => { setVendorFilter(''); setProtocolFilter(''); setTypeFilter('') }}>{t('resource.reset_filters')}</button>
            </form>
          </div>
          <ResourceTable rows={filteredModels} rowKey={model => model.id} columns={modelColumns} empty={<ResourceEmptyState label={t('system_settings.no_device_models')} />} />
        </section>

        {selectedModel ? <ResourceDrawer title={modelLabel(selectedModel)} onClose={() => setSelectedModel(null)}>
          <div className="detail-grid">
            <div><span>{t('system_settings.vendor')}</span><strong>{selectedModel.vendor?.name || selectedModel.vendor?.code || '-'}</strong></div>
            <div><span>{t('system_settings.model_code')}</span><strong>{selectedModel.model_code}</strong></div>
            <div><span>{t('device.type')}</span><strong>{selectedModel.device_type || '-'}</strong></div>
            <div><span>{t('system_settings.protocols')}</span><strong>{selectedModel.supported_protocols?.join(', ') || '-'}</strong></div>
            <div><span>{t('device.status')}</span><strong>{selectedModel.status}</strong></div>
          </div>
          <section className="audit-json-section"><h4>{t('system_settings.capabilities')}</h4><pre>{JSON.stringify(selectedModel.capabilities || {}, null, 2)}</pre></section>
          <p className="section-helper">{t('system_settings.device_catalog_impact')}</p>
        </ResourceDrawer> : null}
      </div>

      <section className="settings-section">
        <div className="section-header-inline">
          <h3>{t('system_settings.map_providers')}</h3>
          <Link className="btn-secondary" to="/map-settings">{t('system_settings.open_map_settings')}</Link>
        </div>
        <div className="summary-grid">
          <div><span>{t('map_settings.current_provider')}</span><strong>{defaultProvider?.name || '-'}</strong></div>
          <div><span>{t('map_settings.coord_system')}</span><strong>{mapSettings?.display_coord_system || '-'}</strong></div>
          <div><span>{t('map_settings.credential_status')}</span><strong>{t(`map_settings.credential_${credentialLabel(defaultProvider)}`, { defaultValue: credentialLabel(defaultProvider) })}</strong></div>
          <div><span>{t('map_settings.render_mode')}</span><strong>{defaultProvider?.render_mode || mapSettings?.render_mode || '-'}</strong></div>
        </div>
        <div className="provider-grid">
          {mapProviders.map(provider => <article className="provider-card" key={provider.id}>
            <div className="provider-card-header">
              <div><h4>{provider.name}</h4><span>{provider.code} · {provider.provider_type}</span></div>
              <span className={`provider-status ${provider.is_default ? 'active' : provider.enabled ? 'enabled' : 'disabled'}`}>{provider.is_default ? t('map_settings.default') : provider.enabled ? t('map_settings.enabled') : t('map_settings.disabled')}</span>
            </div>
            <dl className="provider-meta">
              <div><dt>{t('map_settings.credential_status')}</dt><dd>{credentialLabel(provider)}</dd></div>
              <div><dt>{t('map_settings.coord_system')}</dt><dd>{provider.display_coord_system}</dd></div>
              <div><dt>{t('map_settings.renderable')}</dt><dd>{provider.renderable ? 'true' : 'false'}</dd></div>
            </dl>
          </article>)}
        </div>
      </section>

      <section className="settings-section">
        <div className="section-header-inline">
          <div>
            <h3>{t('system_settings.marker_rules')}</h3>
            <p className="section-helper">{t('system_settings.marker_rules_help')}</p>
          </div>
          <div className="toolbar-actions">
            <button className="btn-secondary" type="button" onClick={resetMarkerRules} disabled={!canWrite || markerSaving}>{t('system_settings.restore_marker_defaults')}</button>
            <button className="btn-primary" type="button" onClick={saveMarkerRules} disabled={!canWrite || markerSaving}>{markerSaving ? t('common.loading') : t('common.save')}</button>
          </div>
        </div>
        {markerSaveError ? <p className="error-banner">{markerSaveError}</p> : null}
        {markerSaved ? <p className="success-banner">{t('system_settings.marker_rules_saved')}</p> : null}
        <table className="data-table compact-table marker-rules-table">
          <thead>
            <tr>
              <th>{t('system_settings.marker_state')}</th>
              <th>{t('system_settings.marker_icon')}</th>
              <th>{t('system_settings.marker_color')}</th>
              <th>{t('system_settings.marker_priority')}</th>
              <th>{t('system_settings.marker_label')}</th>
              <th>{t('system_settings.marker_enabled')}</th>
            </tr>
          </thead>
          <tbody>
            {markerRules.map((rule, index) => (
              <tr key={`${rule.asset_type}-${rule.state_key}`}>
                <td><strong>{t(`system_settings.marker_states.${rule.state_key}`)}</strong><span className="muted-count">{rule.asset_type}</span></td>
                <td><select value={rule.icon_key} disabled={!canWrite} onChange={event => updateMarkerRule(index, { icon_key: event.target.value })}>{markerIconOptions.map(icon => <option value={icon} key={icon}>{icon}</option>)}</select></td>
                <td><label className="marker-color-input"><span style={{ backgroundColor: rule.color }} /><input value={rule.color} disabled={!canWrite} onChange={event => updateMarkerRule(index, { color: event.target.value })} /></label></td>
                <td><input type="number" min={1} value={rule.priority} disabled={!canWrite} onChange={event => updateMarkerRule(index, { priority: Number(event.target.value) })} /></td>
                <td><input value={rule.label} disabled={!canWrite} onChange={event => updateMarkerRule(index, { label: event.target.value })} /></td>
                <td><input type="checkbox" checked={rule.enabled} disabled={!canWrite} onChange={event => updateMarkerRule(index, { enabled: event.target.checked })} /></td>
              </tr>
            ))}
          </tbody>
        </table>
      </section>

      <section className="settings-section">
        <h3>{t('system_settings.dictionary_overview')}</h3>
        <p className="section-helper">{t('system_settings.dictionary_overview_help')}</p>
        <table className="data-table compact-table">
          <thead><tr><th>{t('system_settings.dictionary_code')}</th><th>{t('system_settings.canonical_values')}</th><th>{t('system_settings.tenant_override')}</th></tr></thead>
          <tbody>
            {dictionaryGroups.map(group => <tr key={group.code}><td><strong>{group.code}</strong></td><td>{group.canonical.join(', ')}</td><td>{group.configurable ? t('common.yes') : t('common.no')}</td></tr>)}
          </tbody>
        </table>
      </section>
    </div>
  )
}
