import { describe, it, expect, vi, beforeEach, beforeAll, afterAll } from 'vitest'
import { renderHook, act } from '@testing-library/react'
import { type ReactNode } from 'react'
import { AuthProvider, useAuth } from '../../hooks/useAuth'
import { login as apiLogin } from '../../api/client'
import type { User, LoginResponse } from '../../types'

// Mock the API client so no real network/axios code runs.
// The hook imports `login as apiLogin` from '../api/client'; this resolves to
// the same module we mock here, so the hook picks up the mock automatically.
vi.mock('../../api/client', () => ({
  login: vi.fn(),
}))

const mockUser: User = {
  id: 'usr_1',
  username: 'admin',
  display_name: 'Admin User',
  email: 'admin@example.com',
  roles: ['admin'],
  permissions: ['devices:read', 'vehicles:read'],
}

const mockLoginResponse: LoginResponse = {
  access_token: 'access-token-123',
  refresh_token: 'refresh-token-456',
  expires_in: 3600,
  user: mockUser,
}

// jsdom does not implement navigation, so `window.location.href = '/login'` in
// logout() logs a "Not implemented" error and cannot be asserted. Replace
// `window.location` with a plain writable mock for the whole file (vitest
// isolates environments per file, so this won't leak).
const originalLocation = window.location
beforeAll(() => {
  Object.defineProperty(window, 'location', {
    configurable: true,
    value: {
      href: '',
      assign: vi.fn(),
      replace: vi.fn(),
      reload: vi.fn(),
      pathname: '/',
      search: '',
      hash: '',
      origin: 'http://localhost',
      host: 'localhost',
      hostname: 'localhost',
      port: '',
      protocol: 'http:',
    },
  })
})
afterAll(() => {
  Object.defineProperty(window, 'location', {
    configurable: true,
    value: originalLocation,
  })
})

function wrapper({ children }: { children: ReactNode }) {
  return <AuthProvider>{children}</AuthProvider>
}

describe('useAuth hook', () => {
  beforeEach(() => {
    // Reset the mocked apiLogin between tests so implementations/calls do not
    // bleed across cases. The global setup.ts also clears localStorage.
    vi.mocked(apiLogin).mockReset()
  })

  describe('initial state', () => {
    it('is unauthenticated when no tokens are stored in localStorage', () => {
      const { result } = renderHook(() => useAuth(), { wrapper })

      expect(result.current.user).toBeNull()
      expect(result.current.accessToken).toBeNull()
      expect(result.current.isAuthenticated).toBe(false)
    })

    it('is authenticated and loads the user when tokens exist in localStorage', () => {
      localStorage.setItem('access_token', 'stored-access-token')
      localStorage.setItem('refresh_token', 'stored-refresh-token')
      localStorage.setItem('user', JSON.stringify(mockUser))

      const { result } = renderHook(() => useAuth(), { wrapper })

      expect(result.current.isAuthenticated).toBe(true)
      expect(result.current.accessToken).toBe('stored-access-token')
      expect(result.current.user).toEqual(mockUser)
    })

    it('handles corrupted user JSON in localStorage gracefully', () => {
      localStorage.setItem('access_token', 'stored-access-token')
      // Intentionally invalid JSON
      localStorage.setItem('user', '{not-valid-json')

      const { result } = renderHook(() => useAuth(), { wrapper })

      // loadAuth swallows the parse error and falls through to unauthenticated
      expect(result.current.isAuthenticated).toBe(false)
      expect(result.current.user).toBeNull()
      expect(result.current.accessToken).toBeNull()
    })
  })

  describe('login()', () => {
    it('stores tokens + user and authenticates on success', async () => {
      vi.mocked(apiLogin).mockResolvedValue(mockLoginResponse)

      const { result } = renderHook(() => useAuth(), { wrapper })
      expect(result.current.isAuthenticated).toBe(false)

      await act(async () => {
        await result.current.login('admin', 'secret')
      })

      // Called with the credentials the caller passed through.
      expect(apiLogin).toHaveBeenCalledTimes(1)
      expect(apiLogin).toHaveBeenCalledWith({ username: 'admin', password: 'secret' })

      // Persisted to localStorage.
      expect(localStorage.getItem('access_token')).toBe('access-token-123')
      expect(localStorage.getItem('refresh_token')).toBe('refresh-token-456')
      expect(localStorage.getItem('user')).toBe(JSON.stringify(mockUser))

      // State updated.
      expect(result.current.isAuthenticated).toBe(true)
      expect(result.current.accessToken).toBe('access-token-123')
      expect(result.current.user).toEqual(mockUser)
    })

    it('does not store anything and leaves state unchanged on failure', async () => {
      vi.mocked(apiLogin).mockRejectedValue(new Error('Invalid credentials'))

      const { result } = renderHook(() => useAuth(), { wrapper })
      expect(result.current.isAuthenticated).toBe(false)

      let caught: unknown
      await act(async () => {
        try {
          await result.current.login('admin', 'wrong')
        } catch (e) {
          caught = e
        }
      })

      // The error propagated out of login().
      expect(caught).toBeInstanceOf(Error)
      expect((caught as Error).message).toBe('Invalid credentials')

      // The API was still attempted with the provided credentials.
      expect(apiLogin).toHaveBeenCalledTimes(1)
      expect(apiLogin).toHaveBeenCalledWith({ username: 'admin', password: 'wrong' })

      // Nothing was persisted.
      expect(localStorage.getItem('access_token')).toBeNull()
      expect(localStorage.getItem('refresh_token')).toBeNull()
      expect(localStorage.getItem('user')).toBeNull()

      // State remained unauthenticated.
      expect(result.current.isAuthenticated).toBe(false)
      expect(result.current.user).toBeNull()
      expect(result.current.accessToken).toBeNull()
    })
  })

  describe('logout()', () => {
    it('clears localStorage, resets state, and redirects to /login', async () => {
      // Start from an authenticated state.
      vi.mocked(apiLogin).mockResolvedValue(mockLoginResponse)
      const { result } = renderHook(() => useAuth(), { wrapper })
      await act(async () => {
        await result.current.login('admin', 'secret')
      })
      expect(result.current.isAuthenticated).toBe(true)
      expect(localStorage.getItem('access_token')).toBe('access-token-123')

      act(() => {
        result.current.logout()
      })

      // localStorage cleared of auth entries.
      expect(localStorage.getItem('access_token')).toBeNull()
      expect(localStorage.getItem('refresh_token')).toBeNull()
      expect(localStorage.getItem('user')).toBeNull()

      // State reset to unauthenticated.
      expect(result.current.isAuthenticated).toBe(false)
      expect(result.current.user).toBeNull()
      expect(result.current.accessToken).toBeNull()

      // Redirected to the login page.
      expect(window.location.href).toBe('/login')
    })
  })

  describe('provider boundary', () => {
    it('throws when useAuth is used outside an AuthProvider', () => {
      // React logs the unhandled render error via console.error; silence it so
      // the test output stays clean while we assert the thrown message.
      const errorSpy = vi.spyOn(console, 'error').mockImplementation(() => {})

      expect(() => renderHook(() => useAuth())).toThrow(
        'useAuth must be used within AuthProvider',
      )

      errorSpy.mockRestore()
    })
  })
})
