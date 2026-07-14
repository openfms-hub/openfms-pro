import { describe, expect, it } from 'vitest'
import {
  deriveActiveOrganizationScope,
  organizationsWithinActiveScope,
  resolvePageOrganizationScope,
  type ActiveOrganizationScope,
} from '../../hooks/useOrganizationScope'
import type { OrganizationScope } from '../../types'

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
