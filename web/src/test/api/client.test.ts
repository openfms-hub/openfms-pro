import { describe, it, expect, vi, beforeEach, beforeAll, afterAll } from 'vitest'
import axios from 'axios'
import { login, refreshToken } from '../../api/client'

/* ------------------------------------------------------------------ *
 * Mock axios
 *
 * client.ts does `import axios from 'axios'` and uses:
 *   - axios.create({...})  -> builds the `api` instance (interceptors are
 *     registered on it at module-load time)
 *   - axios.post(url, body) -> the *raw* axios call used inside the
 *     response interceptor to hit /api/auth/refresh
 *
 * The `api` instance must also be callable: the 401 retry path ends with
 * `return api(original)`, i.e. invoking the instance as a function. We
 * therefore make `apiInstance` a `vi.fn()` (callable) that also carries
 * .get/.post/.put/.delete/.patch and .interceptors as mock properties.
 *
 * vi.hoisted guarantees the mock objects exist before the vi.mock factory
 * (and thus before client.ts is evaluated) runs, and remain referenceable
 * inside every test.
 * ------------------------------------------------------------------ */
const mocks = vi.hoisted(() => {
  const apiInstance: any = vi.fn()
  apiInstance.get = vi.fn()
  apiInstance.post = vi.fn()
  apiInstance.put = vi.fn()
  apiInstance.delete = vi.fn()
  apiInstance.patch = vi.fn()
  apiInstance.interceptors = {
    request: { use: vi.fn() },
    response: { use: vi.fn() },
  }
  return { apiInstance, axiosPost: vi.fn() }
})

vi.mock('axios', () => ({
  default: {
    create: vi.fn(() => mocks.apiInstance),
    post: mocks.axiosPost,
  },
}))

/* ------------------------------------------------------------------ *
 * jsdom does not implement navigation, so `window.location.href = '/login'`
 * logs a "Not implemented" error and cannot be asserted directly. Replace
 * `window.location` with a plain writable mock for the whole file (mirrors
 * the approach in useAuth.test.tsx). Restored in afterAll.
 * ------------------------------------------------------------------ */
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

// Captured interceptor handlers. They are registered exactly once when
// client.ts is first imported, so we grab them in beforeAll (before the
// global setup's afterEach clearAllMocks wipes the call records).
let requestInterceptor: (config: any) => any
let responseSuccess: (res: any) => any
let responseError: (err: any) => any

type MockRequestConfig = {
  url?: string
  headers: Record<string, string>
  _retry?: boolean
}

beforeAll(() => {
  const reqCalls = mocks.apiInstance.interceptors.request.use.mock.calls
  const resCalls = mocks.apiInstance.interceptors.response.use.mock.calls
  expect(reqCalls.length).toBeGreaterThanOrEqual(1)
  expect(resCalls.length).toBeGreaterThanOrEqual(1)
  requestInterceptor = reqCalls[0][0]
  responseSuccess = resCalls[0][0]
  responseError = resCalls[0][1]
})

beforeEach(() => {
  // Start each test with clean mock state. mockReset clears call history,
  // results, and any lingering mockResolvedValue implementations so tests
  // cannot bleed into each other. Each test re-sets the behaviour it needs.
  mocks.apiInstance.get.mockReset()
  mocks.apiInstance.post.mockReset()
  mocks.apiInstance.put.mockReset()
  mocks.apiInstance.delete.mockReset()
  mocks.apiInstance.patch.mockReset()
  mocks.apiInstance.mockReset()
  mocks.axiosPost.mockReset()
  window.location.href = ''
})

describe('axios instance configuration', () => {
  it('creates the api instance with baseURL /api and JSON content type', () => {
    expect(axios.create).toHaveBeenCalledTimes(1)
    expect(axios.create).toHaveBeenCalledWith({
      baseURL: '/api',
      headers: { 'Content-Type': 'application/json' },
    })
  })

  it('registers a request interceptor and a response interceptor', () => {
    expect(requestInterceptor).toBeTypeOf('function')
    expect(responseSuccess).toBeTypeOf('function')
    expect(responseError).toBeTypeOf('function')
  })
})

describe('request interceptor — token injection', () => {
  it('attaches Authorization header when access_token is in localStorage', () => {
    localStorage.setItem('access_token', 'secret-token')

    const config: MockRequestConfig = { headers: {} }
    const result = requestInterceptor(config)

    expect(result).toBe(config)
    expect(config.headers.Authorization).toBe('Bearer secret-token')
  })

  it('does not attach Authorization header when no access_token is stored', () => {
    const config: MockRequestConfig = { headers: {} }
    const result = requestInterceptor(config)

    expect(result).toBe(config)
    expect(config.headers.Authorization).toBeUndefined()
  })

  it('returns the config unchanged (same reference)', () => {
    localStorage.setItem('access_token', 't')
    const config: MockRequestConfig = { headers: { foo: 'bar' } }
    const result = requestInterceptor(config)
    expect(result).toBe(config)
    // existing headers preserved
    expect(result.headers.foo).toBe('bar')
  })
})

describe('response interceptor — success path', () => {
  it('passes successful responses through unchanged', () => {
    const res = { data: { data: 'ok' }, status: 200 }
    expect(responseSuccess(res)).toBe(res)
  })
})

describe('response interceptor — 401 refresh flow', () => {
  it('refreshes the token and retries the original request on 401', async () => {
    localStorage.setItem('access_token', 'old-access')
    localStorage.setItem('refresh_token', 'old-refresh')

    // Raw axios.post used by the interceptor to call /api/auth/refresh.
    mocks.axiosPost.mockResolvedValue({
      data: {
        data: {
          access_token: 'new-access',
          refresh_token: 'new-refresh',
        },
      },
    })
    // The retried request `api(original)` resolves to a normal response.
    mocks.apiInstance.mockResolvedValue({ data: { data: 'retried-body' } })

    const original: MockRequestConfig = { url: '/devices', headers: {} }
    const error = { config: original, response: { status: 401 } }

    const result = await responseError(error)

    // The original request was flagged so we don't loop forever.
    expect(original._retry).toBe(true)

    // Refresh call hit the raw axios.post with the stored refresh token.
    expect(mocks.axiosPost).toHaveBeenCalledTimes(1)
    expect(mocks.axiosPost).toHaveBeenCalledWith('/api/auth/refresh', {
      refresh_token: 'old-refresh',
    })

    // New tokens persisted to localStorage.
    expect(localStorage.getItem('access_token')).toBe('new-access')
    expect(localStorage.getItem('refresh_token')).toBe('new-refresh')

    // The retried request carries the new bearer token.
    expect(original.headers.Authorization).toBe('Bearer new-access')
    expect(mocks.apiInstance).toHaveBeenCalledTimes(1)
    expect(mocks.apiInstance).toHaveBeenCalledWith(original)

    // The retry response bubbles back up to the caller.
    expect(result).toEqual({ data: { data: 'retried-body' } })

    // No redirect happened.
    expect(window.location.href).toBe('')
  })

  it('clears tokens and redirects to /login when the refresh call fails', async () => {
    localStorage.setItem('access_token', 'old-access')
    localStorage.setItem('refresh_token', 'old-refresh')

    mocks.axiosPost.mockRejectedValue(new Error('refresh expired'))

    const original: MockRequestConfig = { url: '/devices', headers: {} }
    const error = { config: original, response: { status: 401 } }

    await expect(responseError(error)).rejects.toBe(error)

    // Tokens wiped.
    expect(localStorage.getItem('access_token')).toBeNull()
    expect(localStorage.getItem('refresh_token')).toBeNull()

    // Redirected to login.
    expect(window.location.href).toBe('/login')

    // The original request was NOT retried through the api instance.
    expect(mocks.apiInstance).not.toHaveBeenCalled()
  })

  it('redirects to /login immediately when there is no refresh token', async () => {
    // access_token present but no refresh_token
    localStorage.setItem('access_token', 'old-access')

    const original: MockRequestConfig = { url: '/devices', headers: {} }
    const error = { config: original, response: { status: 401 } }

    await expect(responseError(error)).rejects.toBe(error)

    // No refresh attempt was made.
    expect(mocks.axiosPost).not.toHaveBeenCalled()
    expect(mocks.apiInstance).not.toHaveBeenCalled()

    // Redirected to login.
    expect(window.location.href).toBe('/login')
  })

  it('does not attempt refresh when the request was already retried (_retry)', async () => {
    localStorage.setItem('refresh_token', 'old-refresh')

    const original: MockRequestConfig = { url: '/devices', headers: {}, _retry: true }
    const error = { config: original, response: { status: 401 } }

    await expect(responseError(error)).rejects.toBe(error)

    expect(mocks.axiosPost).not.toHaveBeenCalled()
    expect(mocks.apiInstance).not.toHaveBeenCalled()
    expect(window.location.href).toBe('')
  })

  it('rejects login 401 without global redirect so the login page can show its error', async () => {
    const original: MockRequestConfig = { url: '/auth/login', headers: {} }
    const error = { config: original, response: { status: 401 } }

    await expect(responseError(error)).rejects.toBe(error)

    expect(mocks.axiosPost).not.toHaveBeenCalled()
    expect(mocks.apiInstance).not.toHaveBeenCalled()
    expect(window.location.href).toBe('')
  })

  it('rejects without redirect for non-401 errors', async () => {
    const error = { config: { headers: {} } as MockRequestConfig, response: { status: 500 } }

    await expect(responseError(error)).rejects.toBe(error)

    expect(mocks.axiosPost).not.toHaveBeenCalled()
    expect(mocks.apiInstance).not.toHaveBeenCalled()
    expect(window.location.href).toBe('')
  })

  it('rejects without redirect for network errors (no response object)', async () => {
    // A network/timeout error in axios has no `response` property.
    const error = { config: { headers: {} } as MockRequestConfig }

    await expect(responseError(error)).rejects.toBe(error)

    expect(mocks.axiosPost).not.toHaveBeenCalled()
    expect(mocks.apiInstance).not.toHaveBeenCalled()
    expect(window.location.href).toBe('')
  })
})

describe('extractData unwrapping — auth helpers', () => {
  it('login posts to /auth/login and unwraps the nested LoginResponse', async () => {
    const loginResponse = {
      access_token: 'a',
      refresh_token: 'r',
      expires_in: 3600,
      user: { id: 'u1', username: 'admin', display_name: 'Admin', email: 'a@b.c', roles: [], permissions: [] },
    }
    mocks.apiInstance.post.mockResolvedValue({ data: { data: loginResponse } })

    const result = await login({ username: 'admin', password: 'secret' })

    expect(mocks.apiInstance.post).toHaveBeenCalledTimes(1)
    expect(mocks.apiInstance.post).toHaveBeenCalledWith('/auth/login', {
      username: 'admin',
      password: 'secret',
    })
    expect(result).toEqual(loginResponse)
  })

  it('refreshToken posts to /auth/refresh with the token and unwraps the result', async () => {
    const refreshed = {
      access_token: 'new-a',
      refresh_token: 'new-r',
      expires_in: 3600,
      user: { id: 'u1', username: 'admin', display_name: 'Admin', email: 'a@b.c', roles: [], permissions: [] },
    }
    mocks.apiInstance.post.mockResolvedValue({ data: { data: refreshed } })

    const result = await refreshToken('my-refresh-token')

    expect(mocks.apiInstance.post).toHaveBeenCalledTimes(1)
    expect(mocks.apiInstance.post).toHaveBeenCalledWith('/auth/refresh', {
      refresh_token: 'my-refresh-token',
    })
    expect(result).toEqual(refreshed)
  })

  it('propagates errors from login', async () => {
    mocks.apiInstance.post.mockRejectedValue(new Error('bad credentials'))

    await expect(login({ username: 'x', password: 'y' })).rejects.toThrow('bad credentials')
  })

  it('propagates errors from refreshToken', async () => {
    mocks.apiInstance.post.mockRejectedValue(new Error('invalid refresh'))

    await expect(refreshToken('bad')).rejects.toThrow('invalid refresh')
  })
})
