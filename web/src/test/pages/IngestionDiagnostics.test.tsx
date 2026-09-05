import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { renderWithProviders } from '../utils'

vi.mock('../../api/client', () => ({
  getIngestionDiagnosticsPage: vi.fn(),
}))

vi.mock('react-i18next', () => ({
  useTranslation: () => ({
    t: (key: string) => key,
    i18n: { language: 'en', changeLanguage: vi.fn() },
  }),
}))

import IngestionDiagnostics from '../../pages/IngestionDiagnostics'
import { getIngestionDiagnosticsPage } from '../../api/client'

const rows = [
  {
    kind: 'device',
    device_id: 'device-1',
    device_name: 'MDVR-001',
    asset_id: 'asset-1',
    asset_name: '沪A1002',
    protocol: 'jtt808',
    protocol_identity: '013800001002',
    identity_type: 'phone',
    connection_status: 'online',
    diagnostic_status: 'connected',
    diagnostic_statuses: ['connected'],
    last_seen_at: '2026-07-21T08:00:00Z',
    last_connected_at: '2026-07-21T07:55:00Z',
    last_protocol_message_at: '2026-07-21T07:59:57Z',
    last_gateway_publish_at: '2026-07-21T07:59:58Z',
    last_telemetry_written_at: '2026-07-21T07:59:59Z',
    last_remote_addr: '10.0.0.8:51002',
    last_error_at: '2026-07-21T07:50:00Z',
    last_error_stage: 'frame_decode',
    last_error_summary: 'invalid checksum',
    last_telemetry_at: '2026-07-21T07:59:58Z',
    last_received_at: '2026-07-21T08:00:00Z',
    last_command_type: 'request_location_once',
    last_command_status: 'succeeded',
    open_alert_count: 0,
    media_channel_count: 4,
    live_stream_status: 'active',
  },
  {
    kind: 'unknown_device',
    unknown_device_id: 'unknown-1',
    protocol: 'jtt808',
    protocol_identity: '013899990001',
    identity_type: 'phone',
    connection_status: 'unknown',
    diagnostic_status: 'unknown',
    diagnostic_statuses: ['unknown'],
    first_seen_at: '2026-07-21T07:00:00Z',
    last_seen_at: '2026-07-21T07:30:00Z',
    seen_count: 3,
    sample_payload: { msg_id: '0x0200' },
  },
]

describe('IngestionDiagnostics', () => {
  beforeEach(() => {
    localStorage.setItem('access_token', 'fake-token')
    localStorage.setItem('user', JSON.stringify({
      id: '1',
      username: 'admin',
      display_name: 'Admin',
      roles: ['admin'],
      permissions: ['unknown_device:write'],
    }))
    vi.mocked(getIngestionDiagnosticsPage).mockResolvedValue({
      items: rows,
      pagination: { page: 1, page_size: 20, total: 2, total_pages: 1 },
    })
  })

  afterEach(() => {
    vi.clearAllMocks()
    localStorage.clear()
  })

  it('renders device and unknown diagnostic rows with drawer details', async () => {
    const user = userEvent.setup()
    renderWithProviders(<IngestionDiagnostics />)

    expect(await screen.findByText('MDVR-001')).toBeInTheDocument()
    expect(screen.getByText('ingestion_diagnostics.readiness_statuses.ready')).toBeInTheDocument()
    expect(screen.getByText('ingestion_diagnostics.readiness_statuses.unknown_device')).toBeInTheDocument()
    expect(screen.getByText('013899990001')).toBeInTheDocument()

    await user.click(screen.getAllByRole('button', { name: 'common.view' })[0])

    expect(screen.getByText('ingestion_diagnostics.media_channels')).toBeInTheDocument()
    expect(screen.getByText('ingestion_diagnostics.last_protocol_message_at')).toBeInTheDocument()
    expect(screen.getByText('ingestion_diagnostics.readiness_checks')).toBeInTheDocument()
    expect(screen.getByText('ingestion_diagnostics.readiness_help.ready')).toBeInTheDocument()
    expect(screen.getByText('10.0.0.8:51002')).toBeInTheDocument()
    expect(screen.getByText('frame_decode: invalid checksum')).toBeInTheDocument()
    expect(screen.getByText('active')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'ingestion_diagnostics.view_device' })).toHaveAttribute('href', '/devices/device-1')
    expect(screen.getByRole('link', { name: 'ingestion_diagnostics.view_asset' })).toHaveAttribute('href', '/assets/asset-1')
  })

  it('links unknown diagnostics to guided claim with return context', async () => {
    const user = userEvent.setup()
    renderWithProviders(<IngestionDiagnostics />)

    await screen.findByText('013899990001')
    await user.click(screen.getAllByRole('button', { name: 'common.view' })[1])

    const claimLink = screen.getByRole('link', { name: 'ingestion_diagnostics.action_claim_unknown' })
    expect(claimLink.getAttribute('href')).toContain('/unknown-devices?')
    expect(claimLink.getAttribute('href')).toContain('claim_id=unknown-1')
    expect(claimLink.getAttribute('href')).toContain('return_to=%2Fingestion-diagnostics')
  })

  it('applies protocol and diagnostic status filters on submit', async () => {
    const user = userEvent.setup()
    renderWithProviders(<IngestionDiagnostics />)

    await screen.findByText('MDVR-001')
    await user.selectOptions(screen.getByLabelText('ingestion_diagnostics.protocol'), 'jtt808')
    await user.selectOptions(screen.getByLabelText('ingestion_diagnostics.diagnostic_status'), 'unknown')
    await user.click(screen.getByRole('button', { name: 'common.filter' }))

    await waitFor(() => expect(getIngestionDiagnosticsPage).toHaveBeenLastCalledWith(expect.objectContaining({
      protocol: 'jtt808',
      status: 'unknown',
    })))
  })
})
