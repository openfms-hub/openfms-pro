import type { Page } from '@playwright/test'

export async function apiGet(page: Page, path: string) {
  const token = await page.evaluate(() => localStorage.getItem('access_token'))
  return page.request.get(path, {
    headers: token ? { Authorization: `Bearer ${token}` } : undefined,
  })
}

export async function apiPost(page: Page, path: string, data: any) {
  const token = await page.evaluate(() => localStorage.getItem('access_token'))
  return page.request.post(path, {
    data,
    headers: token ? { Authorization: `Bearer ${token}` } : undefined,
  })
}
