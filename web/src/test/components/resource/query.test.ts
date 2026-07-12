import { describe, expect, it } from 'vitest'
import {
  buildResourceSearchParams,
  parseResourceQuery,
  resetResourcePage,
} from '../../../components/resource/query'

describe('resource query helpers', () => {
  it('parses empty params with page, page size, and sort defaults', () => {
    const query = parseResourceQuery(new URLSearchParams(), {
      defaultSort: 'last_seen_at:desc',
    })

    expect(query).toEqual({
      page: 1,
      page_size: 20,
      sort: 'last_seen_at:desc',
    })
  })

  it('serializes non-empty values and omits empty values', () => {
    const params = buildResourceSearchParams({
      page: 2,
      page_size: 50,
      keyword: 'truck',
      status: '',
      organization_id: undefined,
      sort: null,
      include_archived: false,
    })

    expect(params.toString()).toBe('page=2&page_size=50&keyword=truck&include_archived=false')
  })

  it('resets the page without changing the rest of the query', () => {
    expect(resetResourcePage({
      page: 4,
      page_size: 50,
      keyword: 'truck',
      status: 'active',
    })).toEqual({
      page: 1,
      page_size: 50,
      keyword: 'truck',
      status: 'active',
    })
  })
})
