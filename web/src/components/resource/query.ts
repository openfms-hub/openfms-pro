import type { ResourceListParams } from '../../types'

export type ResourceQueryDefaults = {
  defaultSort?: string
  defaultPageSize?: number
}

const DEFAULT_PAGE = 1
const DEFAULT_PAGE_SIZE = 20

function parsePositiveInteger(value: string | null, fallback: number) {
  if (!value) return fallback
  const parsed = Number(value)
  if (!Number.isInteger(parsed) || parsed <= 0) return fallback
  return parsed
}

function hasValue(value: unknown) {
  return value !== undefined && value !== null && value !== ''
}

export function parseResourceQuery(
  searchParams: URLSearchParams,
  defaults: ResourceQueryDefaults = {},
): ResourceListParams {
  const defaultPageSize = defaults.defaultPageSize && defaults.defaultPageSize > 0
    ? defaults.defaultPageSize
    : DEFAULT_PAGE_SIZE
  const query: ResourceListParams = {
    page: parsePositiveInteger(searchParams.get('page'), DEFAULT_PAGE),
    page_size: parsePositiveInteger(searchParams.get('page_size'), defaultPageSize),
  }

  if (defaults.defaultSort && !searchParams.get('sort')) {
    query.sort = defaults.defaultSort
  }

  searchParams.forEach((value, key) => {
    if (!hasValue(value)) return
    if (key === 'page' || key === 'page_size') return
    query[key] = value
  })

  return query
}

export function buildResourceSearchParams(query: ResourceListParams): URLSearchParams {
  const params = new URLSearchParams()

  Object.entries(query).forEach(([key, value]) => {
    if (!hasValue(value)) return
    params.set(key, String(value))
  })

  return params
}

export function resetResourcePage(query: ResourceListParams): ResourceListParams {
  return {
    ...query,
    page: DEFAULT_PAGE,
  }
}
