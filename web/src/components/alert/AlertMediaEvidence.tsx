import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { getMediaPreviewBlob } from '../../api/client'
import type { AlertDetail, MediaEvidence } from '../../types'

type MediaHint = NonNullable<AlertDetail['media_hints']>[number]

interface AlertMediaEvidenceProps {
  evidence?: MediaEvidence[]
  hints?: MediaHint[]
}

function formatDate(value?: string | null) {
  if (!value) return '-'
  return new Date(value).toLocaleString()
}

function channelLabel(item: MediaEvidence) {
  const channel = item.channel
  if (!channel) return '-'
  return [channel.channel_no, channel.name].filter(Boolean).join(' · ') || '-'
}

function previewAlt(item: MediaEvidence) {
  return [item.media_type, item.channel?.channel_no].filter(Boolean).join(' / ')
}

export default function AlertMediaEvidence({ evidence = [], hints = [] }: AlertMediaEvidenceProps) {
  const { t } = useTranslation()
  const [selected, setSelected] = useState<MediaEvidence | null>(null)
  const [previewURL, setPreviewURL] = useState<string | null>(null)
  const [previewError, setPreviewError] = useState(false)

  useEffect(() => {
    if (!selected) return

    let active = true
    let objectURL: string | null = null
    setPreviewURL(null)
    setPreviewError(false)

    getMediaPreviewBlob(selected.id)
      .then(blob => {
        if (!active) return
        objectURL = URL.createObjectURL(blob)
        setPreviewURL(objectURL)
      })
      .catch(() => {
        if (active) setPreviewError(true)
      })

    return () => {
      active = false
      if (objectURL) URL.revokeObjectURL(objectURL)
    }
  }, [selected])

  useEffect(() => {
    if (!selected) return
    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape') setSelected(null)
    }
    document.addEventListener('keydown', handleKeyDown)
    return () => document.removeEventListener('keydown', handleKeyDown)
  }, [selected])

  return (
    <div className="alert-media-evidence">
      <h4>{t('media.evidence_title')}</h4>
      {evidence.length ? (
        <div className="alert-media-list">
          {evidence.map(item => (
            <article key={item.id} className="alert-media-item">
              <div className="alert-media-item-main">
                <div>
                  <strong>{item.media_type}</strong>
                  <span>{channelLabel(item)}</span>
                </div>
                <span className={`media-status media-status-${item.preview.status}`}>
                  {t(`media.status_${item.preview.status}`)}
                </span>
              </div>
              <dl className="alert-media-meta">
                {item.started_at ? <div><dt>{t('media.started_at')}</dt><dd>{formatDate(item.started_at)}</dd></div> : null}
                {item.duration_seconds != null ? <div><dt>{t('media.duration')}</dt><dd>{t('media.duration_seconds', { count: item.duration_seconds })}</dd></div> : null}
                {Object.entries(item.metadata || {}).map(([key, value]) => (
                  <div key={key}><dt>{t(`media.${key}`, { defaultValue: key })}</dt><dd>{String(value)}</dd></div>
                ))}
              </dl>
              {item.preview.status === 'available' && item.preview.kind === 'image' ? (
                <button className="btn-secondary media-preview-button" type="button" onClick={() => setSelected(item)}>
                  {t('media.preview')}
                </button>
              ) : null}
            </article>
          ))}
        </div>
      ) : hints.length ? (
        <div className="alert-media-list">
          {hints.map((hint, index) => (
            <div key={`${hint.media_type}-${hint.channel_no || index}`} className="alert-media-hint">
              <strong>{hint.media_type}</strong>
              <span>{hint.channel_no || '-'} · {hint.status || t('media.status_unavailable')}</span>
            </div>
          ))}
        </div>
      ) : (
        <p className="empty-block">{t('media.no_evidence')}</p>
      )}

      {selected ? (
        <div className="modal-overlay media-preview-overlay" onClick={() => setSelected(null)}>
          <div
            className="modal modal-large media-preview-modal"
            role="dialog"
            aria-modal="true"
            aria-label={t('media.preview_title')}
            onClick={event => event.stopPropagation()}
          >
            <header className="media-preview-header">
              <div>
                <h3>{t('media.preview_title')}</h3>
                <p>{selected.media_type} · {channelLabel(selected)}</p>
              </div>
              <button className="icon-button" type="button" aria-label={t('common.close')} onClick={() => setSelected(null)}>
                X
              </button>
            </header>
            <div className="media-preview-stage">
              {previewURL ? <img src={previewURL} alt={previewAlt(selected)} /> : null}
              {!previewURL && !previewError ? <p>{t('common.loading')}</p> : null}
              {previewError ? (
                <div className="media-preview-failure">
                  <strong>{t('media.preview_failed')}</strong>
                </div>
              ) : null}
            </div>
            <dl className="alert-media-meta media-preview-details">
              {Object.entries(selected.metadata || {}).map(([key, value]) => (
                <div key={key}><dt>{t(`media.${key}`, { defaultValue: key })}</dt><dd>{String(value)}</dd></div>
              ))}
            </dl>
          </div>
        </div>
      ) : null}
    </div>
  )
}
