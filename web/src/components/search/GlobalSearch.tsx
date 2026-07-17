import { useEffect, useMemo, useRef, useState, type KeyboardEvent } from 'react'
import { useNavigate } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { searchGlobal } from '../../api/client'
import { useOrganizationScope } from '../../hooks/useOrganizationScope'
import type { GlobalSearchResult } from '../../types'

const MIN_QUERY_LENGTH = 2
const SEARCH_DEBOUNCE_MS = 300

function uniqueSearchResults(items: GlobalSearchResult[]): GlobalSearchResult[] {
  const seen = new Set<string>()
  return items.filter(item => {
    const key = `${item.type}:${item.id}`
    if (seen.has(key)) return false
    seen.add(key)
    return true
  })
}

export function GlobalSearch() {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const { activeScope } = useOrganizationScope()
  const [query, setQuery] = useState('')
  const [items, setItems] = useState<GlobalSearchResult[]>([])
  const [open, setOpen] = useState(false)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState(false)
  const [activeIndex, setActiveIndex] = useState(0)
  const rootRef = useRef<HTMLDivElement | null>(null)
  const requestSequenceRef = useRef(0)

  const trimmedQuery = query.trim()
  const organizationId = activeScope.kind === 'organization' ? activeScope.organization_id : undefined
  const canSearch = Array.from(trimmedQuery).length >= MIN_QUERY_LENGTH

  useEffect(() => {
    if (!canSearch) {
      requestSequenceRef.current += 1
      setItems([])
      setLoading(false)
      setError(false)
      setOpen(false)
      setActiveIndex(0)
      return
    }

    const requestSequence = ++requestSequenceRef.current
    setLoading(true)
    setError(false)
    setOpen(true)

    const timer = window.setTimeout(() => {
      searchGlobal({ q: trimmedQuery, limit: 8, organization_id: organizationId })
        .then(response => {
          if (requestSequence !== requestSequenceRef.current) return
          setItems(uniqueSearchResults(response.items || []))
          setActiveIndex(0)
        })
        .catch(() => {
          if (requestSequence !== requestSequenceRef.current) return
          setItems([])
          setError(true)
        })
        .finally(() => {
          if (requestSequence === requestSequenceRef.current) setLoading(false)
        })
    }, SEARCH_DEBOUNCE_MS)

    return () => window.clearTimeout(timer)
  }, [canSearch, organizationId, trimmedQuery])

  useEffect(() => {
    if (!open) return
    const onPointerDown = (event: MouseEvent) => {
      if (rootRef.current && !rootRef.current.contains(event.target as Node)) setOpen(false)
    }
    window.addEventListener('mousedown', onPointerDown)
    return () => window.removeEventListener('mousedown', onPointerDown)
  }, [open])

  const visibleState = useMemo(() => {
    if (loading) return 'loading'
    if (error) return 'error'
    if (canSearch && items.length === 0) return 'empty'
    return 'results'
  }, [canSearch, error, items.length, loading])

  const openResult = (item: GlobalSearchResult | undefined) => {
    if (!item) return
    navigate(item.href)
    setQuery('')
    setItems([])
    setOpen(false)
    setActiveIndex(0)
  }

  const onKeyDown = (event: KeyboardEvent<HTMLInputElement>) => {
    if (event.key === 'Escape') {
      setOpen(false)
      return
    }
    if (!open || items.length === 0) return
    if (event.key === 'ArrowDown') {
      event.preventDefault()
      setActiveIndex(current => Math.min(current + 1, items.length - 1))
      return
    }
    if (event.key === 'ArrowUp') {
      event.preventDefault()
      setActiveIndex(current => Math.max(current - 1, 0))
      return
    }
    if (event.key === 'Enter') {
      event.preventDefault()
      openResult(items[activeIndex] || items[0])
    }
  }

  return (
    <div className="global-search" ref={rootRef}>
      <label className="global-search-label">
        <span className="sr-only">{t('global_search.label')}</span>
        <input
          aria-label={t('global_search.label')}
          value={query}
          onChange={event => setQuery(event.target.value)}
          onFocus={() => { if (canSearch) setOpen(true) }}
          onKeyDown={onKeyDown}
          placeholder={t('global_search.placeholder')}
        />
      </label>
      {query && (
        <button
          type="button"
          className="global-search-clear"
          aria-label={t('common.clear')}
          onClick={() => {
            setQuery('')
            setItems([])
            setOpen(false)
          }}
        >
          x
        </button>
      )}
      {open && (
        <div className="global-search-panel" role="listbox" aria-label={t('global_search.results')}>
          {visibleState === 'loading' && <div className="global-search-state">{t('common.loading')}</div>}
          {visibleState === 'error' && <div className="global-search-state error">{t('global_search.error')}</div>}
          {visibleState === 'empty' && <div className="global-search-state">{t('global_search.no_results')}</div>}
          {visibleState === 'results' && items.map((item, index) => (
            <button
              type="button"
              key={`${item.type}:${item.id}`}
              className={index === activeIndex ? 'global-search-result active' : 'global-search-result'}
              role="option"
              aria-selected={index === activeIndex}
              onMouseEnter={() => setActiveIndex(index)}
              onClick={() => openResult(item)}
            >
              <span className={`global-search-type type-${item.type}`}>{t(`global_search.types.${item.type}`)}</span>
              <span className="global-search-copy">
                <strong>{item.title}</strong>
                {item.subtitle && <small>{item.subtitle}</small>}
              </span>
              {item.status && <span className="global-search-status">{item.status}</span>}
            </button>
          ))}
        </div>
      )}
    </div>
  )
}
