import type { Page } from '@playwright/test'
import { readFileSync } from 'node:fs'

export const projectVersion = readFileSync(new URL('../../VERSION', import.meta.url), 'utf8').trim()

export async function loginAs(page: Page, username: string, password = 'admin123') {
  await page.goto('/login')
  await page.fill('input[type="text"]', username)
  await page.fill('input[type="password"]', password)
  await page.click('button[type="submit"]')
  await page.waitForURL('/')
}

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

export function listItems<T = any>(payload: T[] | { items?: T[] } | null | undefined): T[] {
  if (Array.isArray(payload)) return payload
  if (Array.isArray(payload?.items)) return payload.items
  return []
}
