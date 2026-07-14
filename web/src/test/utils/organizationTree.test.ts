import { describe, expect, it } from 'vitest'
import type { OrganizationListItem } from '../../types'
import {
  buildOrganizationTree,
  filterOrganizationTree,
  flattenVisibleOrganizationTree,
  organizationAncestorIds,
} from '../../utils/organizationTree'

const base = {
  tenant_id: 'tenant-1',
  type: 'department' as const,
  status: 'active' as const,
  path: '',
  depth: 0,
  created_at: '2026-07-14T00:00:00Z',
  updated_at: '2026-07-14T00:00:00Z',
}

function organization(id: string, name: string, parent_id: string | null = null): OrganizationListItem {
  return { ...base, id, name, code: id.toUpperCase(), parent_id }
}

describe('organization tree utilities', () => {
  it('builds stable parent-child relationships independent of input order', () => {
    const tree = buildOrganizationTree([
      organization('child', 'Child', 'root'),
      organization('root', 'Root'),
      organization('grandchild', 'Grandchild', 'child'),
    ])

    expect(tree.map(node => node.id)).toEqual(['root'])
    expect(tree[0].children.map(node => node.id)).toEqual(['child'])
    expect(tree[0].children[0].children.map(node => node.id)).toEqual(['grandchild'])
  })

  it('keeps orphaned organizations as visible roots', () => {
    expect(buildOrganizationTree([organization('orphan', 'Orphan', 'missing')]).map(node => node.id))
      .toEqual(['orphan'])
  })

  it('keeps ancestor chains when filtering', () => {
    const tree = buildOrganizationTree([
      organization('root', 'Root'),
      organization('child', 'Operations', 'root'),
      organization('grandchild', 'Pudong Team', 'child'),
      organization('other', 'Other', 'root'),
    ])

    const filtered = filterOrganizationTree(tree, 'pudong')

    expect(filtered[0].id).toBe('root')
    expect(filtered[0].children[0].id).toBe('child')
    expect(filtered[0].children[0].children[0].id).toBe('grandchild')
    expect(filtered[0].children).toHaveLength(1)
  })

  it('finds ancestors without parsing materialized paths', () => {
    const organizations = [
      organization('root', 'Root'),
      organization('child', 'Child', 'root'),
      organization('grandchild', 'Grandchild', 'child'),
    ]
    expect(organizationAncestorIds(organizations, 'grandchild')).toEqual(['root', 'child'])
  })

  it('flattens only expanded branches with stable levels', () => {
    const tree = buildOrganizationTree([
      organization('root', 'Root'),
      organization('child', 'Child', 'root'),
      organization('grandchild', 'Grandchild', 'child'),
    ])
    expect(flattenVisibleOrganizationTree(tree, new Set(['root'])).map(node => [node.organization.id, node.level]))
      .toEqual([['root', 0], ['child', 1]])
  })
})
