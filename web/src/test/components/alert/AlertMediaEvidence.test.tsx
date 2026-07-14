import { beforeEach, describe, expect, it, vi } from 'vitest'
import { render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'

vi.mock('../../../api/client', () => ({
  getMediaPreviewBlob: vi.fn(),
}))

vi.mock('react-i18next', () => ({
  useTranslation: () => ({
    t: (key: string, options?: Record<string, unknown>) => options?.count !== undefined ? `${key}:${options.count}` : key,
  }),
}))

import AlertMediaEvidence from '../../../components/alert/AlertMediaEvidence'
import { getMediaPreviewBlob } from '../../../api/client'
import type { MediaEvidence } from '../../../types'

const availableEvidence: MediaEvidence = {
  id: 'media-1',
  media_type: 'clip',
  channel: {
    id: 'channel-1',
    channel_no: 'CH1',
    name: 'Front Camera',
    channel_type: 'front_camera',
    status: 'active',
  },
  started_at: '2026-07-05T02:19:50Z',
  ended_at: '2026-07-05T02:20:20Z',
  duration_seconds: 30,
  preview: { status: 'available', kind: 'image', url: '/api/media/media-1/preview' },
  metadata: { codec: 'h264', resolution: '1080p' },
}

const unavailableEvidence: MediaEvidence = {
  id: 'media-2',
  media_type: 'video',
  channel: {
    id: 'channel-2',
    channel_no: 'CH2',
    name: 'Cabin Camera',
    channel_type: 'cabin_camera',
    status: 'active',
  },
  preview: { status: 'unavailable', kind: 'none' },
  metadata: {},
}

describe('AlertMediaEvidence', () => {
  beforeEach(() => {
    Object.defineProperty(URL, 'createObjectURL', {
      configurable: true,
      value: vi.fn(() => 'blob:media-preview'),
    })
    Object.defineProperty(URL, 'revokeObjectURL', {
      configurable: true,
      value: vi.fn(),
    })
  })

  it('renders rich evidence and distinct preview states', () => {
    render(<AlertMediaEvidence evidence={[availableEvidence, unavailableEvidence]} hints={[]} />)

    expect(screen.getByText('media.evidence_title')).toBeInTheDocument()
    expect(screen.getByText('clip')).toBeInTheDocument()
    expect(screen.getByText('video')).toBeInTheDocument()
    expect(screen.getByText('CH1 · Front Camera')).toBeInTheDocument()
    expect(screen.getByText('CH2 · Cabin Camera')).toBeInTheDocument()
    expect(screen.getByText('media.duration_seconds:30')).toBeInTheDocument()
    expect(screen.getByText('media.status_available')).toBeInTheDocument()
    expect(screen.getByText('media.status_unavailable')).toBeInTheDocument()
    expect(screen.getAllByRole('button', { name: 'media.preview' })).toHaveLength(1)
  })

  it('downloads preview with auth client and revokes object URL when closed', async () => {
    vi.mocked(getMediaPreviewBlob).mockResolvedValue(new Blob(['jpeg'], { type: 'image/jpeg' }))
    const user = userEvent.setup()
    render(<AlertMediaEvidence evidence={[availableEvidence]} hints={[]} />)

    await user.click(screen.getByRole('button', { name: 'media.preview' }))

    expect(await screen.findByRole('dialog', { name: 'media.preview_title' })).toBeInTheDocument()
    await waitFor(() => expect(getMediaPreviewBlob).toHaveBeenCalledWith('media-1'))
    expect(URL.createObjectURL).toHaveBeenCalledTimes(1)
    expect(await screen.findByRole('img', { name: 'clip / CH1' })).toHaveAttribute('src', 'blob:media-preview')

    await user.click(screen.getByRole('button', { name: 'common.close' }))
    await waitFor(() => expect(URL.revokeObjectURL).toHaveBeenCalledWith('blob:media-preview'))
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
  })

  it('shows preview failure without breaking evidence metadata', async () => {
    vi.mocked(getMediaPreviewBlob).mockRejectedValue(new Error('preview failed'))
    const user = userEvent.setup()
    render(<AlertMediaEvidence evidence={[availableEvidence]} hints={[]} />)

    await user.click(screen.getByRole('button', { name: 'media.preview' }))

    const dialog = await screen.findByRole('dialog', { name: 'media.preview_title' })
    expect(await within(dialog).findByText('media.preview_failed')).toBeInTheDocument()
    expect(within(dialog).getByText('h264')).toBeInTheDocument()
  })

  it('falls back to compatibility hints when rich evidence is absent', () => {
    render(<AlertMediaEvidence evidence={[]} hints={[{ media_type: 'event_video', channel_no: 'CH3', status: 'placeholder' }]} />)

    expect(screen.getByText('event_video')).toBeInTheDocument()
    expect(screen.getByText('CH3 · placeholder')).toBeInTheDocument()
  })

  it('renders an explicit empty state', () => {
    render(<AlertMediaEvidence evidence={[]} hints={[]} />)
    expect(screen.getByText('media.no_evidence')).toBeInTheDocument()
  })
})
