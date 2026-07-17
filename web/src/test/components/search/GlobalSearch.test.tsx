import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { act, fireEvent, render, screen } from '@testing-library/react'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { GlobalSearch } from '../../../components/search'
import { searchGlobal } from '../../../api/client'

vi.mock('../../../api/client', () => ({
  searchGlobal: vi.fn(),
}))

const scopeState = vi.hoisted(() => ({
  activeScope: { kind: 'organization', organization_id: 'org-1' },
}))

vi.mock('../../../hooks/useOrganizationScope', () => ({
  useOrganizationScope: () => ({
    activeScope: scopeState.activeScope,
  }),
}))

vi.mock('react-i18next', () => ({
  useTranslation: () => ({
    t: (key: string) => key,
  }),
}))

function renderGlobalSearch() {
  return render(
    <MemoryRouter initialEntries={['/']}>
      <Routes>
        <Route path="/" element={<GlobalSearch />} />
        <Route path="/assets/:id" element={<div>Asset detail route</div>} />
      </Routes>
    </MemoryRouter>,
  )
}

describe('GlobalSearch', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    vi.mocked(searchGlobal).mockReset()
    scopeState.activeScope = { kind: 'organization', organization_id: 'org-1' }
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  it('waits for at least two characters before searching', async () => {
    renderGlobalSearch()

    fireEvent.change(screen.getByLabelText('global_search.label'), { target: { value: 'A' } })
    await act(async () => {
      await vi.advanceTimersByTimeAsync(SEARCH_WAIT)
    })

    expect(searchGlobal).not.toHaveBeenCalled()
  })

  it('debounces search and passes active organization scope', async () => {
    vi.mocked(searchGlobal).mockResolvedValue({
      query: '沪A1002',
      items: [{
        type: 'asset',
        id: 'asset-1',
        title: '沪A1002',
        subtitle: 'VH-SH-A1002',
        status: 'online',
        href: '/assets/asset-1',
      }],
    })
    renderGlobalSearch()

    fireEvent.change(screen.getByLabelText('global_search.label'), { target: { value: '沪A1002' } })
    await act(async () => {
      await vi.advanceTimersByTimeAsync(SEARCH_WAIT)
    })

    expect(searchGlobal).toHaveBeenCalledWith({ q: '沪A1002', limit: 8, organization_id: 'org-1' })
    expect(screen.getByText('沪A1002')).toBeInTheDocument()
  })

  it('deduplicates results by resource identity', async () => {
    vi.mocked(searchGlobal).mockResolvedValue({
      query: '沪A1002',
      items: [
        {
          type: 'asset',
          id: 'asset-1',
          title: '沪A1002',
          subtitle: 'VH-SH-A1002',
          href: '/assets/asset-1',
        },
        {
          type: 'asset',
          id: 'asset-1',
          title: '沪A1002',
          subtitle: 'Duplicate source device match',
          href: '/assets/asset-1',
        },
        {
          type: 'device',
          id: 'device-1',
          title: 'MDVR-001',
          href: '/devices/device-1',
        },
      ],
    })
    renderGlobalSearch()

    fireEvent.change(screen.getByLabelText('global_search.label'), { target: { value: '沪A1002' } })
    await act(async () => {
      await vi.advanceTimersByTimeAsync(SEARCH_WAIT)
    })

    expect(screen.getAllByText('沪A1002')).toHaveLength(1)
    expect(screen.getByText('MDVR-001')).toBeInTheDocument()
  })

  it('opens the first result with Enter', async () => {
    vi.mocked(searchGlobal).mockResolvedValue({
      query: '沪A1002',
      items: [{
        type: 'asset',
        id: 'asset-1',
        title: '沪A1002',
        href: '/assets/asset-1',
      }],
    })
    renderGlobalSearch()
    const input = screen.getByLabelText('global_search.label')

    fireEvent.change(input, { target: { value: '沪A1002' } })
    await act(async () => {
      await vi.advanceTimersByTimeAsync(SEARCH_WAIT)
    })
    expect(screen.getByText('沪A1002')).toBeInTheDocument()
    await act(async () => {
      fireEvent.keyDown(input, { key: 'Enter' })
    })

    expect(screen.getByText('Asset detail route')).toBeInTheDocument()
  })
})

const SEARCH_WAIT = 300
