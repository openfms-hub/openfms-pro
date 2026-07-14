import { test, expect } from '@playwright/test'
import { apiGet, listItems } from './helpers'

test.beforeEach(async ({ page }) => {
  await page.goto('/login')
  await page.fill('input[type="text"]', 'admin')
  await page.fill('input[type="password"]', 'admin123')
  await page.click('button[type="submit"]')
  await page.waitForURL('/')
})

test.describe('Track History Flow', () => {
  test('can open track history from navigation and query asset points', async ({ page }) => {
    const assetsResponse = await apiGet(page, '/api/assets')
    expect(assetsResponse.ok()).toBeTruthy()
    const assetsBody = await assetsResponse.json()
    const assets = listItems(assetsBody.data)
    expect(assets.length).toBeGreaterThan(0)
    const asset = assets.find((item: any) => item.id === '30000000-0000-0000-0000-000000000002') ?? assets[0]

    await page.click('a[href="/tracks"]')
    await expect(page).toHaveURL('/tracks')
    await expect(page.locator('.detail-page')).toBeVisible()

    await page.selectOption('select[aria-label="Asset"], select[aria-label="资产"]', asset.id)
    await page.fill('input[aria-label="From"], input[aria-label="开始时间"]', '2026-07-05T00:00')
    await page.fill('input[aria-label="To"], input[aria-label="结束时间"]', '2026-07-06T00:00')
    await page.click('button:has-text("Query"), button:has-text("查询")')

    await expect(page.locator('.data-table tbody')).toContainText(/wgs84|gcj02|MDVR|20000000/)
    await expect(page.locator('text=/Point count|轨迹点数/').first()).toBeVisible()
    await expect(page.getByTestId('track-map')).toBeVisible()
    await expect(page.getByRole('heading', { name: /^(Playback|轨迹回放)$/ })).toBeVisible()
    await expect(page.getByText(/^(Current Point|当前点)$/)).toBeVisible()
    await expect(page.getByTestId('playback-index')).toContainText(/1 \//)

    const indexText = await page.getByTestId('playback-index').innerText()
    const total = Number(indexText.split('/')[1]?.trim() || '0')
    expect(total).toBeGreaterThan(0)
    if (total > 1) {
      await page.getByLabel(/Playback speed|播放速度/).selectOption('4')
      await page.getByRole('button', { name: /Play|播放/ }).click()
      await expect(page.getByTestId('playback-index')).not.toContainText(/:\s*1\s*\//, { timeout: 3000 })
      await page.getByRole('button', { name: /^(Reset|重置)$/ }).click()
      await expect(page.getByTestId('playback-index')).toContainText(/1 \//)
    }
    await expect(page.locator(`a[href="/assets/${asset.id}"]`)).toBeVisible()
  })

  test('asset track API returns ordered telemetry points', async ({ page }) => {
    const response = await apiGet(page, '/api/assets/30000000-0000-0000-0000-000000000002/track?from=2026-07-04T16:00:00Z&to=2026-07-05T16:00:00Z')
    expect(response.ok()).toBeTruthy()
    const body = await response.json()
    expect(Array.isArray(body.data)).toBeTruthy()
    expect(body.data.length).toBeGreaterThan(0)

    const point = body.data[0]
    expect(point.ts).toBeTruthy()
    expect(point.device_id).toBeTruthy()
    expect(point.position.type).toBe('Point')
    expect(point.position.coordinates.length).toBe(2)
    expect(point.position.coord_system).toBeTruthy()
  })
})

test.describe('Alert Rule Configuration Flow', () => {
  test('can open alert rules page from navigation', async ({ page }) => {
    await page.click('a[href="/alert-rules"]')
    await expect(page).toHaveURL('/alert-rules')
    await expect(page.locator('.data-table')).toBeVisible()
    await expect(page.locator('tbody tr').first()).not.toBeEmpty()
    await expect(page.locator('thead')).toContainText(/Name|名称/)
    await expect(page.locator('thead')).toContainText(/Type|类型/)
  })

  test('can create an overspeed alert policy from the builder', async ({ page }) => {
    await page.goto('/alert-rules')
    await page.waitForSelector('.data-table')

    const suffix = Date.now()
    await page.getByRole('button', { name: /Create Rule|创建规则/ }).click()
    await page.getByLabel(/Name|名称/).fill(`E2E Overspeed Builder ${suffix}`)
    await page.getByLabel(/Type|类型/).selectOption('overspeed')
    await page.getByLabel(/Threshold|阈值/).fill('88')
    await page.getByLabel(/Duration Seconds|持续时间/).fill('30')
    await page.getByLabel(/Email|邮件/).check()
    await page.getByLabel(/Dedup Window|去重窗口/).fill('300')
    await page.getByRole('button', { name: /Save|保存/ }).click()

    await expect(page.locator('tbody')).toContainText(`E2E Overspeed Builder ${suffix}`)
  })

  test('can create and update an alert rule via API', async ({ page }) => {
    const token = await page.evaluate(() => localStorage.getItem('access_token'))
    const headers = token ? { Authorization: `Bearer ${token}` } : undefined
    const suffix = Date.now()

    const createResponse = await page.request.post('/api/alert-rules', {
      headers,
      data: {
        name: `E2E Door Open ${suffix}`,
        type: 'door_open',
        severity: 'warning',
        condition: { door_open: true },
      },
    })
    expect(createResponse.ok()).toBeTruthy()
    const created = await createResponse.json()
    expect(created.data.enabled).toBe(false)

    const updateResponse = await page.request.put(`/api/alert-rules/${created.data.id}`, {
      headers,
      data: {
        name: `E2E Door Open Updated ${suffix}`,
        type: 'door_open',
        severity: 'critical',
        enabled: true,
        condition: { door_open: true, duration_seconds_gt: 30 },
      },
    })
    expect(updateResponse.ok()).toBeTruthy()
    const updated = await updateResponse.json()
    expect(updated.data.enabled).toBe(true)
    expect(updated.data.severity).toBe('critical')
  })
})
