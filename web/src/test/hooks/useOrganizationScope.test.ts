import { act, renderHook, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import {
  deriveActiveOrganizationScope,
  organizationsWithinActiveScope,
  resolvePageOrganizationScope,
  useOrganizationScope,
  type ActiveOrganizationScope,
} from '../../hooks/useOrganizationScope'
import type { OrganizationScope } from '../../types'
import { getOrganizationScope } from '../../api/client'

vi.mock('../../api/client', () => ({
  getOrganizationScope: vi.fn(),
}))

function makeScope(overrides: Partial<OrganizationScope> = {}): OrganizationScope {
  return {
    tenant_id: 'tenant-1',
    has_tenant_scope: false,
    direct_scopes: [],
    root_organization_ids: ['org-root'],
    organization_ids: ['org-root', 'org-child'],
    organizations: [
      { id: 'org-root', parent_id: null, code: 'ORG-001', name: 'Root', type: 'company', path: '/org-root/', status: 'active' },
      { id: 'org-child', parent_id: 'org-root', code: 'FLEET-001', name: 'Fleet', type: 'fleet', path: '/org-root/org-child/', status: 'active' },
    ],
    ...overrides,
  }
}

beforeEach(() => {
  localStorage.clear()
  vi.mocked(getOrganizationScope).mockReset()
})

describe('deriveActiveOrganizationScope', () => {
  it('defaults tenant-scope accounts to the whole tenant', () => {
    expect(deriveActiveOrganizationScope(makeScope({ has_tenant_scope: true })))
      .toEqual({ kind: 'tenant' })
  })

  it('defaults organization-scope accounts to a visible root', () => {
    expect(deriveActiveOrganizationScope(makeScope()))
      .toEqual({ kind: 'organization', organization_id: 'org-root' })
  })

  it('returns none when the account has no organization or tenant scope', () => {
    expect(deriveActiveOrganizationScope(makeScope({
      root_organization_ids: [],
      organization_ids: [],
      organizations: [],
    }))).toEqual({ kind: 'none' })
  })

  it('recovers from a stale persisted organization scope', () => {
    const stale: ActiveOrganizationScope = { kind: 'organization', organization_id: 'org-removed' }
    expect(deriveActiveOrganizationScope(makeScope(), stale))
      .toEqual({ kind: 'organization', organization_id: 'org-root' })
  })

  it('keeps a persisted organization only while it remains visible', () => {
    const visible: ActiveOrganizationScope = { kind: 'organization', organization_id: 'org-child' }
    expect(deriveActiveOrganizationScope(makeScope({ has_tenant_scope: true }), visible))
      .toEqual(visible)
  })
})

describe('page organization scope', () => {
  it('limits organization options to the selected organization subtree', () => {
    const scope = makeScope({
      organization_ids: ['org-root', 'org-child', 'org-other'],
      organizations: [
        ...makeScope().organizations,
        { id: 'org-other', parent_id: null, code: 'ORG-002', name: 'Other', type: 'company', path: '/org-other/', status: 'active' },
      ],
    })
    const active: ActiveOrganizationScope = { kind: 'organization', organization_id: 'org-root' }

    expect(organizationsWithinActiveScope(scope, active).map(item => item.id))
      .toEqual(['org-root', 'org-child'])
  })

  it('uses the active organization when the page has no narrower filter', () => {
    const active: ActiveOrganizationScope = { kind: 'organization', organization_id: 'org-root' }
    const organizations = organizationsWithinActiveScope(makeScope(), active)

    expect(resolvePageOrganizationScope(active, organizations))
      .toEqual({ organizationId: 'org-root', outOfScope: false })
  })

  it('marks a stale page organization filter as out of scope', () => {
    const active: ActiveOrganizationScope = { kind: 'organization', organization_id: 'org-root' }
    const organizations = organizationsWithinActiveScope(makeScope(), active)

    expect(resolvePageOrganizationScope(active, organizations, 'org-other'))
      .toEqual({ organizationId: 'org-other', outOfScope: true })
  })
})

describe('reloadScope', () => {
  it('falls back to tenant scope when the selected organization disappears', async () => {
    vi.mocked(getOrganizationScope)
      .mockResolvedValueOnce(makeScope({ has_tenant_scope: true }))
      .mockResolvedValueOnce(makeScope({
        has_tenant_scope: true,
        root_organization_ids: ['org-root'],
        organization_ids: ['org-root'],
        organizations: [makeScope().organizations[0]],
      }))
    const { result } = renderHook(() => useOrganizationScope())
    await waitFor(() => expect(result.current.loading).toBe(false))
    act(() => result.current.setActiveScope({ kind: 'organization', organization_id: 'org-child' }))

    await act(async () => result.current.reloadScope())

    expect(result.current.activeScope).toEqual({ kind: 'tenant' })
    expect(JSON.parse(localStorage.getItem('openfms.active_organization_scope') || 'null'))
      .toEqual({ kind: 'tenant' })
  })

  it('falls back to a visible root and then none without tenant scope', async () => {
    vi.mocked(getOrganizationScope)
      .mockResolvedValueOnce(makeScope())
      .mockResolvedValueOnce(makeScope({
        root_organization_ids: ['org-new-root'],
        organization_ids: ['org-new-root'],
        organizations: [{
          id: 'org-new-root', parent_id: null, code: 'ORG-NEW', name: 'New Root',
          type: 'company', path: '/org-new-root/', status: 'active',
        }],
      }))
      .mockResolvedValueOnce(makeScope({
        root_organization_ids: [],
        organization_ids: [],
        organizations: [],
      }))
    const { result } = renderHook(() => useOrganizationScope())
    await waitFor(() => expect(result.current.loading).toBe(false))
    act(() => result.current.setActiveScope({ kind: 'organization', organization_id: 'org-child' }))

    await act(async () => result.current.reloadScope())
    expect(result.current.activeScope).toEqual({ kind: 'organization', organization_id: 'org-new-root' })

    await act(async () => result.current.reloadScope())
    expect(result.current.activeScope).toEqual({ kind: 'none' })
    expect(result.current.hasBusinessScope).toBe(false)
  })

  it('keeps the previous scope and exposes an error when reload fails', async () => {
    vi.mocked(getOrganizationScope)
      .mockResolvedValueOnce(makeScope({ has_tenant_scope: true }))
      .mockRejectedValueOnce(new Error('reload failed'))
    const { result } = renderHook(() => useOrganizationScope())
    await waitFor(() => expect(result.current.loading).toBe(false))
    act(() => result.current.setActiveScope({ kind: 'organization', organization_id: 'org-child' }))

    let reloadError: unknown
    await act(async () => {
      try {
        await result.current.reloadScope()
      } catch (error) {
        reloadError = error
      }
    })

    expect(reloadError).toEqual(new Error('reload failed'))
    expect(result.current.error).toBe(true)
    expect(result.current.loading).toBe(false)
    expect(result.current.activeScope).toEqual({ kind: 'organization', organization_id: 'org-child' })
  })

  it('does not let an older reload overwrite a newer result', async () => {
    const older = deferred<OrganizationScope>()
    const newer = deferred<OrganizationScope>()
    vi.mocked(getOrganizationScope)
      .mockResolvedValueOnce(makeScope({ has_tenant_scope: true }))
      .mockImplementationOnce(() => older.promise)
      .mockImplementationOnce(() => newer.promise)
    const { result } = renderHook(() => useOrganizationScope())
    await waitFor(() => expect(result.current.loading).toBe(false))

    let olderReload!: Promise<void>
    let newerReload!: Promise<void>
    act(() => {
      olderReload = result.current.reloadScope()
      newerReload = result.current.reloadScope()
    })
    newer.resolve(makeScope({
      has_tenant_scope: true,
      root_organization_ids: ['org-new'],
      organization_ids: ['org-new'],
      organizations: [{
        id: 'org-new', parent_id: null, code: 'ORG-NEW', name: 'New',
        type: 'company', path: '/org-new/', status: 'active',
      }],
    }))
    await act(async () => newerReload)
    older.resolve(makeScope())
    await act(async () => olderReload)

    expect(result.current.scope?.organization_ids).toEqual(['org-new'])
    expect(result.current.activeScope).toEqual({ kind: 'tenant' })
  })
})

function deferred<T>() {
  let resolve!: (value: T) => void
  const promise = new Promise<T>(resolvePromise => {
    resolve = resolvePromise
  })
  return { promise, resolve }
}
