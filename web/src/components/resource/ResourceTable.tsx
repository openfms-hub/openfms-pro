import type { ReactNode } from 'react'

export type ResourceColumn<T> = {
  key: string
  header: ReactNode
  render: (row: T) => ReactNode
  className?: string
}

export function ResourceTable<T>({
  rows,
  rowKey,
  columns,
  selectedKeys = [],
  onSelectionChange,
  empty,
}: {
  rows: T[]
  rowKey: (row: T) => string
  columns: ResourceColumn<T>[]
  selectedKeys?: string[]
  onSelectionChange?: (keys: string[]) => void
  empty?: ReactNode
}) {
  const selectedSet = new Set(selectedKeys)

  const toggleRow = (key: string) => {
    if (!onSelectionChange) return
    if (selectedSet.has(key)) {
      onSelectionChange(selectedKeys.filter(selectedKey => selectedKey !== key))
      return
    }
    onSelectionChange([...selectedKeys, key])
  }

  const toggleAll = () => {
    if (!onSelectionChange) return
    if (rows.length > 0 && selectedKeys.length === rows.length) {
      onSelectionChange([])
      return
    }
    onSelectionChange(rows.map(rowKey))
  }

  return (
    <div className="resource-table-wrap">
      <table className="data-table resource-table">
        <thead>
          <tr>
            {onSelectionChange ? (
              <th className="resource-table-select">
                <input
                  type="checkbox"
                  aria-label="Select all rows"
                  checked={rows.length > 0 && selectedKeys.length === rows.length}
                  onChange={toggleAll}
                />
              </th>
            ) : null}
            {columns.map(column => (
              <th key={column.key} className={column.className}>{column.header}</th>
            ))}
          </tr>
        </thead>
        <tbody>
          {rows.length ? rows.map(row => {
            const key = rowKey(row)
            return (
              <tr key={key}>
                {onSelectionChange ? (
                  <td className="resource-table-select">
                    <input
                      type="checkbox"
                      aria-label="Select row"
                      checked={selectedSet.has(key)}
                      onChange={() => toggleRow(key)}
                    />
                  </td>
                ) : null}
                {columns.map(column => (
                  <td key={column.key} className={column.className}>{column.render(row)}</td>
                ))}
              </tr>
            )
          }) : (
            <tr>
              <td className="empty" colSpan={columns.length + (onSelectionChange ? 1 : 0)}>
                {empty || 'No data'}
              </td>
            </tr>
          )}
        </tbody>
      </table>
    </div>
  )
}
