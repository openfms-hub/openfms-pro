import { useEffect, useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { getMapProviders, getMapSettings, setDefaultMapProvider } from '../api/client'
import type { MapProvider, MapSettings as MapSettingsType } from '../types'
import { canSelectMapProvider, getCoordinateWarning } from '../utils/mapProviders'

export default function MapSettings() {
  const { t } = useTranslation()
  const [settings, setSettings] = useState<MapSettingsType | null>(null)
  const [providers, setProviders] = useState<MapProvider[]>([])
  const [loading, setLoading] = useState(true)
  const [savingProviderID, setSavingProviderID] = useState('')
  const [error, setError] = useState('')

  const currentProvider = useMemo(
    () => providers.find(provider => provider.is_default || provider.code === settings?.provider),
    [providers, settings?.provider],
  )

  const load = () => {
    setLoading(true)
    setError('')
    Promise.all([getMapSettings(), getMapProviders()])
      .then(([nextSettings, nextProviders]) => {
        setSettings(nextSettings)
        setProviders(Array.isArray(nextProviders) ? nextProviders : [])
      })
      .catch(() => {
        setSettings(null)
        setProviders([])
        setError(t('common.error'))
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
    } catch {
      setError(t('map_settings.set_default_failed'))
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
                        <dd>{selectable ? t('map_settings.renderable') : t('map_settings.unrenderable')}</dd>
                      </div>
                      <div>
                        <dt>{t('map_settings.attribution')}</dt>
                        <dd>{provider.attribution || '-'}</dd>
                      </div>
                    </dl>

                    {warning && <div className="warning-banner">{t(warning)}</div>}

                    <button
                      className="btn-primary"
                      disabled={provider.is_default || !selectable || savingProviderID === provider.id}
                      onClick={() => handleSetDefault(provider)}
                    >
                      {t('map_settings.set_default')}
                    </button>
                  </article>
                )
              })}
            </div>
          </section>
        </>
      )}
    </div>
  )
}
