import { expect, test } from '@playwright/test'
import { apiGet, listItems, loginAs } from './helpers'

test.describe('Alert media evidence', () => {
  test.beforeEach(async ({ page }) => {
    await loginAs(page, 'admin')
  })

  test('operator can preview evidence and inspect its device channels', async ({ page }) => {
    const alertsResponse = await apiGet(page, '/api/alerts?page_size=100')
    expect(alertsResponse.ok()).toBeTruthy()
    const alertsBody = await alertsResponse.json()
    const alerts = listItems(alertsBody.data)

    let evidenceAlert: any = null
    let alertDetail: any = null
    for (const alert of alerts) {
      const detailResponse = await apiGet(page, `/api/alerts/${alert.id}`)
      if (!detailResponse.ok()) continue
      const detailBody = await detailResponse.json()
      if (detailBody.data?.media_evidence?.length >= 2) {
        evidenceAlert = alert
        alertDetail = detailBody.data
        break
      }
    }

    expect(evidenceAlert, 'seeded alert with media evidence').toBeTruthy()
    const available = alertDetail.media_evidence.find((item: any) => item.preview?.status === 'available')
    const unavailable = alertDetail.media_evidence.find((item: any) => item.preview?.status === 'unavailable')
    expect(available).toBeTruthy()
    expect(unavailable).toBeTruthy()

    await page.goto(`/alerts?alert_id=${evidenceAlert.id}`)
    await expect(page.getByRole('heading', { name: /Alert Detail|告警详情/i })).toBeVisible()
    await expect(page.getByRole('heading', { name: /Media Evidence|媒体证据/i })).toBeVisible()
    await expect(page.getByText('CH1 · 前向视频通道')).toBeVisible()
    await expect(page.getByText(/30 seconds|30 秒/i)).toBeVisible()
    await expect(page.getByText(/Unavailable|不可用/i)).toBeVisible()

    await page.getByRole('button', { name: /Preview|查看预览/i }).click()
    const previewDialog = page.getByRole('dialog', { name: /Evidence Preview|证据预览/i })
    await expect(previewDialog).toBeVisible()
    const preview = previewDialog.getByRole('img')
    await expect(preview).toBeVisible()
    expect(await preview.evaluate((image: HTMLImageElement) => image.naturalWidth)).toBeGreaterThan(0)
    expect(await preview.evaluate((image: HTMLImageElement) => image.naturalHeight)).toBeGreaterThan(0)

    await previewDialog.getByRole('button', { name: /Close|关闭/i }).click()
    await expect(previewDialog).toBeHidden()
    await expect(page.getByRole('button', { name: /Acknowledge|确认/i })).toBeVisible()

    const deviceID = alertDetail.device?.id || available.device_id
    expect(deviceID).toBeTruthy()
    await page.goto(`/devices/${deviceID}`)
    const mediaChannelsHeading = page.getByRole('heading', { name: /Media Channels|媒体通道/i })
    await expect(mediaChannelsHeading).toBeVisible()
    const mediaChannelsSection = page.locator('.detail-section').filter({ has: mediaChannelsHeading })
    await expect(mediaChannelsSection.getByRole('cell', { name: 'CH1' })).toBeVisible()
    await expect(mediaChannelsSection.getByRole('cell', { name: 'CH2' })).toBeVisible()
  })
})
