import { expect, test } from '@playwright/test'
import { apiGet, listItems, loginAs } from './helpers'

test.describe.serial('Driver asset assignments', () => {
  test('administrator creates, inspects, conflicts, links, and ends an assignment', async ({ page }) => {
    test.setTimeout(90_000)
    const consoleErrors: string[] = []
    page.on('console', message => { if (message.type() === 'error') consoleErrors.push(message.text()) })
    await loginAs(page, 'admin')
    const token = await page.evaluate(() => localStorage.getItem('access_token'))
    expect(token).toBeTruthy()
    const headers = { Authorization: `Bearer ${token}` }
    const suffix = Date.now().toString()
    const request = page.request

    const scopeResponse = await request.get('/api/organization-scope', { headers })
    expect(scopeResponse.ok()).toBeTruthy()
    const organizations = (await scopeResponse.json()).data.organizations as any[]
    const shanghai = organizations.find(org => org.code === 'FLEET-SH')
    expect(shanghai).toBeTruthy()

    const createDriver = async (sequence: number) => {
      const response = await request.post('/api/drivers', {
        headers,
        data: {
          org_id: shanghai.id,
          name: `E2E 指派司机 ${suffix}-${sequence}`,
          phone: `13900008${sequence.toString().padStart(3, '0')}`,
          email: `e2e-asg-driver-${suffix}-${sequence}@openfms.local`,
          employee_no: `E2E-ASG-DRV-${suffix}-${sequence}`,
          license_no: `E2E-ASG-LIC-${suffix}-${sequence}`,
          license_class: 'B2',
          license_expiry: '2032-12-31',
        },
      })
      expect(response.status()).toBe(201)
      return (await response.json()).data
    }
    const createAsset = async (sequence: number) => {
      const plate = `E2E-ASG-${suffix.slice(-6)}-${sequence}`
      const response = await request.post('/api/vehicles', {
        headers,
        data: { plate, model: 'E2E Assignment Vehicle', fleet_id: shanghai.id },
      })
      expect(response.status()).toBe(201)
      return { ...(await response.json()).data, plate }
    }

    const [driverA, driverB, assetA, assetB] = await Promise.all([
      createDriver(1), createDriver(2), createAsset(1), createAsset(2),
    ])

    await page.goto(`/drivers?driver_id=${driverA.id}`)
    const drawer = page.locator('.resource-drawer')
    await expect(drawer).toContainText(driverA.name)
    const assignButton = drawer.getByRole('button', { name: /Assign asset|指派资产/ })
    await expect(assignButton).toBeVisible()
    await assignButton.click()
    const dialog = page.getByRole('dialog', { name: /Assign asset|指派资产/ })
    await dialog.getByLabel(/Asset|资产/).selectOption({ label: assetA.plate })
    await dialog.getByLabel(/Assignment type|指派类型/).selectOption('temporary')
    await dialog.getByRole('button', { name: /Save|保存/ }).click()

    await expect(drawer).toContainText(assetA.plate)
    const assetLink = drawer.getByRole('link', { name: assetA.plate }).first()
    await expect(assetLink).toHaveAttribute('href', `/assets/${assetA.id}`)
    await page.screenshot({ path: '/tmp/openfms-v113-driver-assignment.png' })

    const assignmentsResponse = await request.get(`/api/driver-asset-assignments?driver_id=${driverA.id}`, { headers })
    expect(assignmentsResponse.ok()).toBeTruthy()
    const assignment = listItems((await assignmentsResponse.json()).data)[0] as any
    expect(assignment).toMatchObject({ driver_id: driverA.id, asset_id: assetA.id, status: 'current' })

    const overlappingFrom = new Date(Date.now() + 1_000).toISOString()
    const driverConflict = await request.post('/api/driver-asset-assignments', {
      headers,
      data: { driver_id: driverA.id, asset_id: assetB.id, assignment_type: 'primary', effective_from: overlappingFrom, effective_to: null },
    })
    expect(driverConflict.status()).toBe(409)
    expect((await driverConflict.json()).error.code).toBe('assignment.driver_time_conflict')

    const assetConflict = await request.post('/api/driver-asset-assignments', {
      headers,
      data: { driver_id: driverB.id, asset_id: assetA.id, assignment_type: 'shift', effective_from: overlappingFrom, effective_to: null },
    })
    expect(assetConflict.status()).toBe(409)
    expect((await assetConflict.json()).error.code).toBe('assignment.asset_time_conflict')

    await assetLink.click()
    await expect(page).toHaveURL(`/assets/${assetA.id}`)
    const driverLink = page.getByRole('link', { name: driverA.name }).first()
    await expect(driverLink).toHaveAttribute('href', `/drivers?driver_id=${driverA.id}`)
    await driverLink.click()
    await expect(page).toHaveURL(new RegExp(`/drivers\\?driver_id=${driverA.id}`))

    const reopenedDrawer = page.locator('.resource-drawer')
    page.once('dialog', confirmation => confirmation.accept())
    await reopenedDrawer.getByRole('button', { name: /End assignment|结束指派/ }).click()
    await expect(reopenedDrawer).toContainText(/Ended|已结束/)
    const endedResponse = await request.get(`/api/driver-asset-assignments/${assignment.id}`, { headers })
    expect(endedResponse.ok()).toBeTruthy()
    expect((await endedResponse.json()).data.status).toBe('ended')
    const applicationErrors = consoleErrors.filter(message => !message.startsWith('TypeError: Failed to fetch'))
    expect(applicationErrors).toEqual([])
  })

  test('organization-scoped operators only read assignments visible on both sides', async ({ page }) => {
    await loginAs(page, 'east_ops')
    const eastScopeResponse = await apiGet(page, '/api/organization-scope')
    expect(eastScopeResponse.ok()).toBeTruthy()
    const eastOrganizationIDs = new Set(((await eastScopeResponse.json()).data.organization_ids || []) as string[])
    const eastResponse = await apiGet(page, '/api/driver-asset-assignments?page=1&page_size=100')
    expect(eastResponse.ok()).toBeTruthy()
    const eastItems = listItems((await eastResponse.json()).data)
    expect(eastItems.length).toBeGreaterThan(0)
    expect(eastItems.every((item: any) => eastOrganizationIDs.has(item.driver_org_id) && eastOrganizationIDs.has(item.asset_org_id))).toBeTruthy()
    await page.goto('/drivers')
    await page.locator('tbody tr').first().getByRole('button', { name: /Inspect|查看详情/ }).click()
    await expect(page.locator('.resource-drawer').getByRole('button', { name: /Assign asset|指派资产/ })).toHaveCount(0)

    await page.evaluate(() => localStorage.clear())
    await loginAs(page, 'west_ops')
    const westScopeResponse = await apiGet(page, '/api/organization-scope')
    expect(westScopeResponse.ok()).toBeTruthy()
    const westOrganizationIDs = new Set(((await westScopeResponse.json()).data.organization_ids || []) as string[])
    const westResponse = await apiGet(page, '/api/driver-asset-assignments?page=1&page_size=100')
    expect(westResponse.ok()).toBeTruthy()
    const westItems = listItems((await westResponse.json()).data)
    expect(westItems.length).toBeGreaterThan(0)
    expect(westItems.every((item: any) => westOrganizationIDs.has(item.driver_org_id) && westOrganizationIDs.has(item.asset_org_id))).toBeTruthy()
  })

  test('no-scope account cannot read assignment resources', async ({ page }) => {
    await loginAs(page, 'noscope')
    expect((await apiGet(page, '/api/driver-asset-assignments')).status()).toBe(403)
  })
})
