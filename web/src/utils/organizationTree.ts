import type { OrganizationListItem, OrganizationScopeNode } from '../types'

export type OrganizationTreeItem = OrganizationListItem | OrganizationScopeNode

export type OrganizationTreeNode = OrganizationTreeItem & {
  children: OrganizationTreeNode[]
}

export interface VisibleOrganizationTreeNode {
  organization: OrganizationTreeNode
  level: number
  hasChildren: boolean
  expanded: boolean
}

export function buildOrganizationTree<T extends OrganizationTreeItem>(organizations: T[]): OrganizationTreeNode[] {
  const nodes = new Map<string, OrganizationTreeNode>()
  for (const organization of organizations) {
    nodes.set(organization.id, { ...organization, children: [] })
  }

  const roots: OrganizationTreeNode[] = []
  for (const node of nodes.values()) {
    const parent = node.parent_id ? nodes.get(node.parent_id) : undefined
    if (parent && parent.id !== node.id) {
      parent.children.push(node)
    } else {
      roots.push(node)
    }
  }
  sortTree(roots)
  return roots
}

export function filterOrganizationTree(
  tree: OrganizationTreeNode[],
  keyword: string,
): OrganizationTreeNode[] {
  const normalized = keyword.trim().toLocaleLowerCase()
  if (!normalized) return tree

  const filterNode = (node: OrganizationTreeNode): OrganizationTreeNode | null => {
    const matches = node.name.toLocaleLowerCase().includes(normalized)
      || node.code.toLocaleLowerCase().includes(normalized)
    if (matches) return cloneTree(node)
    const children = node.children.map(filterNode).filter((child): child is OrganizationTreeNode => child !== null)
    return children.length ? { ...node, children } : null
  }

  return tree.map(filterNode).filter((node): node is OrganizationTreeNode => node !== null)
}

export function organizationAncestorIds(
  organizations: OrganizationTreeItem[],
  organizationId: string,
): string[] {
  const byID = new Map(organizations.map(organization => [organization.id, organization]))
  const ancestors: string[] = []
  const visited = new Set<string>([organizationId])
  let current = byID.get(organizationId)
  while (current?.parent_id && !visited.has(current.parent_id)) {
    ancestors.unshift(current.parent_id)
    visited.add(current.parent_id)
    current = byID.get(current.parent_id)
  }
  return ancestors
}

export function flattenVisibleOrganizationTree(
  tree: OrganizationTreeNode[],
  expandedIds: Set<string>,
): VisibleOrganizationTreeNode[] {
  const visible: VisibleOrganizationTreeNode[] = []
  const visit = (nodes: OrganizationTreeNode[], level: number) => {
    for (const organization of nodes) {
      const expanded = expandedIds.has(organization.id)
      visible.push({
        organization,
        level,
        hasChildren: organization.children.length > 0,
        expanded,
      })
      if (expanded) visit(organization.children, level + 1)
    }
  }
  visit(tree, 0)
  return visible
}

function cloneTree(node: OrganizationTreeNode): OrganizationTreeNode {
  return { ...node, children: node.children.map(cloneTree) }
}

function sortTree(nodes: OrganizationTreeNode[]) {
  nodes.sort((left, right) => left.name.localeCompare(right.name) || left.code.localeCompare(right.code))
  for (const node of nodes) sortTree(node.children)
}
