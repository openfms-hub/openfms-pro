import { useEffect, useMemo, useState } from 'react'
import axios from 'axios'
import { useTranslation } from 'react-i18next'
import { getMapProviders, getMapSettings, setDefaultMapProvider, updateMapProviderConfig } from '../api/client'
import type { MapProvider, MapProviderConfigInput, MapSettings as MapSettingsType } from '../types'
import { canSelectMapProvider, getCoordinateWarning } from '../utils/mapProviders'

const SECRET_FIELDS: Record<string, string[]> = {
  amap: ['api_key', 'security_js_code'],
  baidu: ['ak'],
  google: ['api_key'],
  mapbox: ['access_token'],
}

export default function MapSettings() {
  const { t } = useTranslation()
  const [settings, setSettings] = useState<MapSettingsType | null>(null)
  const [providers, setProviders] = useState<MapProvider[]>([])
  const [loading, setLoading] = useState(true)
  const [savingProviderID, setSavingProviderID] = useState('')
  const [configProvider, setConfigProvider] = useState<MapProvider | null>(null)
  const [error, setError] = useState('')
  const [providersForbidden, setProvidersForbidden] = useState(false)

  const currentProvider = useMemo(
    () => providers.find(provider => provider.is_default || provider.code === settings?.provider),
    [providers, settings?.provider],
  )

  const load = () => {
    setLoading(true)
    setError('')
    setProvidersForbidden(false)
    // Settings and providers load independently: a 403 on the provider list (no dictionary:read)
    // must not discard the current settings or turn the whole page into a generic error.
    Promise.allSettled([getMapSettings(), getMapProviders()])
      .then(([settingsResult, providersResult]) => {
        setSettings(settingsResult.status === 'fulfilled' ? settingsResult.value : null)
        let failed = settingsResult.status === 'rejected'
        if (providersResult.status === 'fulfilled') {
          setProviders(Array.isArray(providersResult.value) ? providersResult.value : [])
        } else {
          setProviders([])
          if (axios.isAxiosError(providersResult.reason) && providersResult.reason.response?.status === 403) {
            setProvidersForbidden(true)
          } else {
            failed = true
          }
        }
        if (failed) setError(t('common.error'))
      })
      .finally(() => setLoading(false))
  }

  useEffect(() => {
    load()
  }, [])

  const handleSetDefault = async (provider: MapProvider) => {
    if (!canSelectMapProvider(provider) || provider.is_default) return
    setSavingProviderID(provider.id)
    setError('')
    try {
      const nextSettings = await setDefaultMapProvider(provider.id)
      setSettings(nextSettings)
      const nextProviders = await getMapProviders()
      setProviders(Array.isArray(nextProviders) ? nextProviders : [])
    } catch (error) {
      const code = axios.isAxiosError(error) ? error.response?.data?.error?.code : undefined
      const messageKey: Record<string, string> = {
        'map_provider.credential_required': 'set_default_credential_required',
        'map_provider.default_layer_missing': 'set_default_layer_missing',
        'map_provider.disabled': 'set_default_disabled',
        'map_provider.not_renderable': 'set_default_not_renderable',
        'common.not_found': 'set_default_provider_not_found',
      }
      setError(t(`map_settings.${messageKey[typeof code === 'string' ? code : ''] || 'set_default_failed'}`))
    } finally {
      setSavingProviderID('')
    }
  }

  const handleSaveConfig = async (input: MapProviderConfigInput) => {
    if (!configProvider) return
    setSavingProviderID(configProvider.id)
    setError('')
    try {
      const updatedProvider = await updateMapProviderConfig(configProvider.id, input)
      setProviders(current => current.map(provider => provider.id === updatedProvider.id ? updatedProvider : provider))
      setConfigProvider(null)
    } catch {
      setError(t('map_settings.config_failed'))
    } finally {
      setSavingProviderID('')
    }
  }

  return (
    <div className="page">
      <div className="page-header">
        <h2>{t('map_settings.title')}</h2>
      </div>

      {loading && <div className="empty-state">{t('common.loading')}</div>}
      {error && <div className="error-text">{error}</div>}

      {!loading && (
        <>
          <section className="settings-summary">
            <h3>{t('map_settings.current_provider')}</h3>
            <div className="summary-grid">
              <div>
                <span>{t('map_settings.provider')}</span>
                <strong>{currentProvider?.name || settings?.provider || '-'}</strong>
              </div>
              <div>
                <span>{t('map_settings.coord_system')}</span>
                <strong>{settings?.display_coord_system || '-'}</strong>
              </div>
              <div>
                <span>{t('map_settings.tile_status')}</span>
                <strong>{settings?.tile_url_template || settings?.style_url ? t('map_settings.renderable') : t('map_settings.unrenderable')}</strong>
              </div>
              <div>
                <span>{t('map_settings.attribution')}</span>
                <strong>{settings?.attribution || '-'}</strong>
              </div>
            </div>
          </section>

          <section className="settings-section">
            <h3>{t('map_settings.providers')}</h3>
            {providersForbidden && <div className="empty-state">{t('map_settings.providers_forbidden')}</div>}
            <div className="provider-grid">
              {providers.map(provider => {
                const selectable = canSelectMapProvider(provider)
                const warning = getCoordinateWarning(provider)
                return (
                  <article className="provider-card" key={provider.id}>
                    <div className="provider-card-header">
                      <div>
                        <h4>{provider.name}</h4>
                        <span>{provider.code} · {provider.provider_type}</span>
                      </div>
                      <span className={`provider-status ${provider.is_default ? 'active' : provider.enabled ? 'enabled' : 'disabled'}`}>
                        {provider.is_default ? t('map_settings.default') : provider.enabled ? t('map_settings.enabled') : t('map_settings.disabled')}
                      </span>
                    </div>

                    <dl className="provider-meta">
                      <div>
                        <dt>{t('map_settings.coord_system')}</dt>
                        <dd>{provider.display_coord_system}</dd>
                      </div>
                      <div>
                        <dt>{t('map_settings.tile_status')}</dt>
                        <dd>{provider.renderable ? t('map_settings.renderable') : t('map_settings.unrenderable')}</dd>
                      </div>
                      <div>
                        <dt>{t('map_settings.credential_status')}</dt>
                        <dd>{credentialStatusLabel(provider, t)}</dd>
                      </div>
                      <div>
                        <dt>{t('map_settings.render_mode')}</dt>
                        <dd>{renderModeLabel(provider.render_mode, t)}</dd>
                      </div>
                      <div>
                        <dt>{t('map_settings.readiness')}</dt>
                        <dd>{provider.readiness ? t(`map_settings.readiness_${provider.readiness}`, { defaultValue: provider.readiness }) : '-'}</dd>
                      </div>
                      <div>
                        <dt>{t('map_settings.attribution')}</dt>
                        <dd>{provider.attribution || '-'}</dd>
                      </div>
                    </dl>

                    {provider.credential_required && (
                      <div className="field-help">{credentialMaskText(provider, t)}</div>
                    )}
                    {provider.missing_secret_keys?.length ? (
                      <div className="warning-banner">{t('map_settings.missing_credentials')}: {provider.missing_secret_keys.map(key => secretFieldLabel(key, t)).join(', ')}</div>
                    ) : null}

                    {warning && <div className="warning-banner">{t(warning)}</div>}
                    {provider.runtime_warning && <div className="warning-banner">{t(provider.runtime_warning)}</div>}

                    <div className="provider-card-actions">
                      <button
                        className="btn-secondary"
                        type="button"
                        disabled={savingProviderID === provider.id}
                        onClick={() => setConfigProvider(provider)}
                      >
                        {t('map_settings.configure')}
                      </button>
                      <button
                        className="btn-primary"
                        disabled={provider.is_default || !selectable || savingProviderID === provider.id}
                        onClick={() => handleSetDefault(provider)}
                      >
                        {t('map_settings.set_default')}
                      </button>
                    </div>
                  </article>
                )
              })}
            </div>
          </section>
          {configProvider && (
            <MapProviderConfigModal
              busy={savingProviderID === configProvider.id}
              provider={configProvider}
              onClose={() => setConfigProvider(null)}
              onSubmit={handleSaveConfig}
            />
          )}
        </>
      )}
    </div>
  )
}

function MapProviderConfigModal({
  provider,
  busy,
  onClose,
  onSubmit,
}: {
  provider: MapProvider
  busy: boolean
  onClose: () => void
  onSubmit: (input: MapProviderConfigInput) => void
}) {
  const { t } = useTranslation()
  const secretFields = provider.required_secret_keys?.length ? provider.required_secret_keys : SECRET_FIELDS[provider.code] || []
  const [enabled, setEnabled] = useState(provider.enabled)
  const [secrets, setSecrets] = useState<Record<string, string>>({})
  const [clearSecretKeys, setClearSecretKeys] = useState<string[]>([])

  const toggleClear = (key: string, checked: boolean) => {
    setClearSecretKeys(current => checked ? Array.from(new Set([...current, key])) : current.filter(item => item !== key))
  }

  return (
    <div className="modal-overlay" onClick={onClose}>
      <form
        className="modal"
        role="dialog"
        aria-modal="true"
        aria-label={t('map_settings.configure')}
        onClick={event => event.stopPropagation()}
        onSubmit={event => {
          event.preventDefault()
          onSubmit({
            enabled,
            public_config: provider.public_config || {},
            secret_config: secrets,
            clear_secret_keys: clearSecretKeys,
          })
        }}
      >
        <h3>{provider.name}</h3>
        <label className="modal-checkbox">
          <input type="checkbox" checked={enabled} onChange={event => setEnabled(event.target.checked)} />
          {t('map_settings.enabled')}
        </label>
        <div className="modal-context">{t('map_settings.secret_not_prefilled')}</div>
        {secretFields.length ? secretFields.map(key => (
          <div key={key} className="modal-section">
            <label className="modal-field">
              <span>{secretFieldLabel(key, t)}</span>
              <input
                autoComplete="off"
                placeholder={credentialMaskValue(provider, key) || t('map_settings.secret_placeholder')}
                value={secrets[key] || ''}
                onChange={event => setSecrets(current => ({ ...current, [key]: event.target.value }))}
              />
            </label>
            {credentialMaskValue(provider, key) && (
              <label className="modal-checkbox">
                <input
                  type="checkbox"
                  checked={clearSecretKeys.includes(key)}
                  onChange={event => toggleClear(key, event.target.checked)}
                />
                {t('map_settings.clear_secret')}
              </label>
            )}
          </div>
        )) : (
          <div className="empty-state">{t('map_settings.no_credentials_required')}</div>
        )}
        <div className="modal-actions">
          <button type="button" onClick={onClose}>{t('common.cancel')}</button>
          <button className="btn-primary" disabled={busy} type="submit">{t('common.save')}</button>
        </div>
      </form>
    </div>
  )
}

function credentialStatusLabel(provider: MapProvider, t: (key: string) => string) {
  if (!provider.credential_required) return t('map_settings.credential_not_required')
  if (provider.credential_status === 'configured') return t('map_settings.credential_configured')
  if (provider.credential_status === 'invalid') return t('map_settings.credential_invalid')
  return t('map_settings.credential_not_configured')
}

function credentialMaskText(provider: MapProvider, t: (key: string) => string) {
  const values = (SECRET_FIELDS[provider.code] || [])
    .map(key => credentialMaskValue(provider, key))
    .filter(Boolean)
  return values.length ? `${t('map_settings.configured_secrets')}: ${values.join(', ')}` : t('map_settings.no_secret_configured')
}

function credentialMaskValue(provider: MapProvider, key: string) {
  const value = provider.credential_mask?.[key]
  if (!value) return ''
  if (typeof value === 'object' && value.last4) return `****${value.last4}`
  if (value === true) return '****'
  return ''
}

function renderModeLabel(mode: string | undefined, t: (key: string) => string) {
  if (mode === 'placeholder') return t('map_settings.render_mode_placeholder')
  if (mode === 'fallback') return t('map_settings.render_mode_fallback')
  return t('map_settings.render_mode_native')
}

function secretFieldLabel(key: string, t: (key: string) => string) {
  if (key === 'api_key') return t('map_settings.api_key')
  if (key === 'security_js_code') return t('map_settings.security_js_code')
  if (key === 'access_token') return t('map_settings.access_token')
  if (key === 'ak') return t('map_settings.ak')
  return key
}
