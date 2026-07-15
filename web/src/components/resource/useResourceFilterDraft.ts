import { useEffect, useMemo, useState } from 'react'
import type { ResourceListParams } from '../../types'
import { resetResourcePage } from './query'

export function resourceStringParam(query: ResourceListParams, key: string) {
  const value = query[key]
  return typeof value === 'string' && value !== '' ? value : undefined
}

export function useResourceFilterDraft(query: ResourceListParams, keys: readonly string[]) {
  const keySignature = keys.join('\0')
  const queryValues = useMemo(() => {
    const values: Record<string, string> = {}
    keys.forEach(key => { values[key] = resourceStringParam(query, key) || '' })
    return values
  }, [keySignature, query])
  const [draft, setDraft] = useState<Record<string, string>>(queryValues)

  useEffect(() => {
    setDraft(queryValues)
  }, [queryValues])

  const draftValue = (key: string) => draft[key] || ''
  const setDraftValue = (key: string, value: string) => {
    setDraft(current => ({ ...current, [key]: value }))
  }
  const applyDraft = (baseQuery: ResourceListParams) => {
    const nextQuery: ResourceListParams = { ...baseQuery }
    keys.forEach(key => { nextQuery[key] = draftValue(key) || undefined })
    return resetResourcePage(nextQuery)
  }

  return { draftValue, setDraftValue, applyDraft }
}
