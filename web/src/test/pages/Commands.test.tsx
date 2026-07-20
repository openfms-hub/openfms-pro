import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { renderWithProviders } from '../utils'

vi.mock('../../api/client', () => ({
  getCommandsPage: vi.fn(),
  getCommand: vi.fn(),
  cancelCommand: vi.fn(),
  retryCommand: vi.fn(),
}))

vi.mock('react-i18next', () => ({
  useTranslation: () => ({
    t: (key: string) => key,
    i18n: { language: 'en', changeLanguage: vi.fn() },
  }),
}))

import Commands from '../../pages/Commands'
import { getCommand, getCommandsPage } from '../../api/client'

const command = {
  id: 'command-1',
  command_type: 'start_live_video',
  asset_id: 'asset-1',
  asset_name: '沪A1002',
  device_id: 'device-1',
  device_name: 'MDVR-001',
  protocol: 'jtt1078',
  protocol_device_id: '013800001001',
  protocol_command: '0x9101',
  status: 'succeeded',
  params: { channel_id: 2, channel_no: 'CH2', av_type: 2, stream_type: 0 },
  result: {},
  queued_at: '2026-07-20T08:00:00Z',
  created_at: '2026-07-20T08:00:00Z',
  updated_at: '2026-07-20T08:00:00Z',
  live_stream: {
    id: 'stream-1',
    asset_id: 'asset-1',
    device_id: 'device-1',
    channel_id: 'channel-2',
    channel_no: 'CH2',
    command_id: 'command-1',
    status: 'active',
    stream_url: '',
    expires_at: '2026-07-20T08:10:00Z',
    metadata: {
      channel_name: 'Cabin Camera',
      channel_type: 'cabin_camera',
      channel_bound: true,
      interop_level: 'control_signal',
    },
    created_at: '2026-07-20T08:00:00Z',
    updated_at: '2026-07-20T08:00:00Z',
  },
}

describe('Commands', () => {
  beforeEach(() => {
    vi.mocked(getCommandsPage).mockResolvedValue({
      items: [command],
      pagination: { page: 1, page_size: 20, total: 1, total_pages: 1 },
    })
    vi.mocked(getCommand).mockResolvedValue(command)
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('renders live stream channel interop metadata in the command drawer', async () => {
    const user = userEvent.setup()
    renderWithProviders(<Commands />)

    await screen.findByText('沪A1002')
    await user.click(screen.getByRole('button', { name: 'common.view' }))

    await waitFor(() => expect(getCommand).toHaveBeenCalledWith('command-1'))
    expect(screen.getByText('command.stream_channel_name')).toBeInTheDocument()
    expect(screen.getByText('Cabin Camera')).toBeInTheDocument()
    expect(screen.getByText('command.stream_channel_type')).toBeInTheDocument()
    expect(screen.getByText('cabin_camera')).toBeInTheDocument()
    expect(screen.getByText('command.stream_channel_bound')).toBeInTheDocument()
    expect(screen.getByText('true')).toBeInTheDocument()
    expect(screen.getByText('command.stream_interop_level')).toBeInTheDocument()
    expect(screen.getByText('control_signal')).toBeInTheDocument()
  })
})
