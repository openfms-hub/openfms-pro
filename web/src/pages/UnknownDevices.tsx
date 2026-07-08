import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import {
  blockUnknownDevice,
  claimUnknownDevice,
  getUnknownDevices,
  ignoreUnknownDevice,
} from '../api/client'
import { PermissionDeniedState } from '../components/ScopeState'
import { useOrganizationScope } from '../hooks/useOrganizationScope'
import type { UnknownDevice } from '../types'

type ClaimDraft = {
  unknown: UnknownDevice
  device_id: string
  identity_id: string
}

function formatDate(value?: string | null) {
  if (!value) return '-'
  return new Date(value).toLocaleString()
}

function seenCount(device: UnknownDevice) {
  return device.seen_count ?? device.observation_count ?? 0
}

export default function UnknownDevices() {
  const { t } = useTranslation()
  const { loading: scopeLoading, hasTenantScope } = useOrganizationScope()
  const [devices, setDevices] = useState<UnknownDevice[]>([])
  const [status, setStatus] = useState('')
  const [loading, setLoading] = useState(true)
  const [claimDraft, setClaimDraft] = useState<ClaimDraft | null>(null)

  const load = () => {
    if (!hasTenantScope) {
      setDevices([])
      setLoading(false)
      return
    }
    setLoading(true)
    getUnknownDevices({ status: status || undefined })
      .then(res => setDevices(Array.isArray(res) ? res : []))
      .catch(() => setDevices([]))
      .finally(() => setLoading(false))
  }

  useEffect(() => {
    if (!scopeLoading) load()
  }, [scopeLoading, hasTenantScope, status])

  const updateRow = (updated?: UnknownDevice) => {
    if (!updated?.id) {
      load()
      return
    }
    setDevices(prev => prev.map(item => item.id === updated.id ? updated : item))
  }

  const handleIgnore = async (id: string) => {
    updateRow(await ignoreUnknownDevice(id))
  }

  const handleBlock = async (id: string) => {
    updateRow(await blockUnknownDevice(id))
  }

  const handleClaim = async () => {
    if (!claimDraft?.device_id || !claimDraft.identity_id) return
    updateRow(await claimUnknownDevice(claimDraft.unknown.id, {
      device_id: claimDraft.device_id,
      identity_id: claimDraft.identity_id,
    }))
    setClaimDraft(null)
  }

  return (
    <div className="page">
      <div className="page-header">
        <h2>{t('unknown_device.title')}</h2>
        <label className="field-inline">
          <span>{t('unknown_device.status_filter')}</span>
          <select
            aria-label={t('unknown_device.status_filter')}
            value={status}
            onChange={event => setStatus(event.target.value)}
          >
            <option value="">{t('common.filter')}</option>
            <option value="new">{t('unknown_device.status_new')}</option>
            <option value="ignored">{t('unknown_device.status_ignored')}</option>
            <option value="blocked">{t('unknown_device.status_blocked')}</option>
            <option value="claimed">{t('unknown_device.status_claimed')}</option>
          </select>
        </label>
      </div>

      {claimDraft && (
        <div className="modal-overlay" onClick={() => setClaimDraft(null)}>
          <div className="modal" onClick={event => event.stopPropagation()}>
            <h3>{t('unknown_device.claim')}</h3>
            <p className="modal-context">{claimDraft.unknown.protocol} / {claimDraft.unknown.normalized_value || claimDraft.unknown.raw_value}</p>
            <input
              placeholder={t('unknown_device.device_id')}
              value={claimDraft.device_id}
              onChange={event => setClaimDraft(prev => prev ? { ...prev, device_id: event.target.value } : prev)}
            />
            <input
              placeholder={t('unknown_device.identity_id')}
              value={claimDraft.identity_id}
              onChange={event => setClaimDraft(prev => prev ? { ...prev, identity_id: event.target.value } : prev)}
            />
            <div className="modal-actions">
              <button onClick={() => setClaimDraft(null)}>{t('common.cancel')}</button>
              <button className="btn-primary" onClick={handleClaim}>{t('common.save')}</button>
            </div>
          </div>
        </div>
      )}

      {scopeLoading || loading ? <p>{t('common.loading')}</p> : !hasTenantScope ? <PermissionDeniedState /> : (
        <table className="data-table">
          <thead>
            <tr>
              <th>{t('unknown_device.protocol')}</th>
              <th>{t('unknown_device.identity_type')}</th>
              <th>{t('unknown_device.raw_value')}</th>
              <th>{t('unknown_device.normalized_value')}</th>
              <th>{t('unknown_device.status')}</th>
              <th>{t('unknown_device.first_seen')}</th>
              <th>{t('unknown_device.last_seen')}</th>
              <th>{t('unknown_device.count')}</th>
              <th>{t('common.action')}</th>
            </tr>
          </thead>
          <tbody>
            {devices.length === 0 ? (
              <tr><td colSpan={9} className="empty">{t('unknown_device.no_data')}</td></tr>
            ) : devices.map(device => (
              <tr key={device.id} className={device.status === 'ignored' || device.status === 'claimed' ? 'row-dim' : ''}>
                <td>{device.protocol}</td>
                <td>{device.identity_type}</td>
                <td><strong>{device.raw_value}</strong></td>
                <td>{device.normalized_value || '-'}</td>
                <td><span className={`badge badge-${device.status}`}>{device.status}</span></td>
                <td>{formatDate(device.first_seen_at)}</td>
                <td>{formatDate(device.last_seen_at)}</td>
                <td>{seenCount(device)}</td>
                <td>
                  <button className="btn-secondary" onClick={() => setClaimDraft({ unknown: device, device_id: '', identity_id: '' })}>{t('unknown_device.claim')}</button>
                  <button className="btn-secondary" onClick={() => handleIgnore(device.id)}>{t('unknown_device.ignore')}</button>
                  <button className="btn-danger" onClick={() => handleBlock(device.id)}>{t('unknown_device.block')}</button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </div>
  )
}
