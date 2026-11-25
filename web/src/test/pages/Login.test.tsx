import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { renderWithProviders } from '../utils'
import { productRuntimeVersion } from '../../version'

vi.mock('../../hooks/useAuth', () => ({
  AuthProvider: ({ children }: { children: React.ReactNode }) => children,
  useAuth: vi.fn(() => ({
    login: vi.fn().mockResolvedValue(undefined),
    logout: vi.fn(),
    user: null,
    accessToken: null,
    isAuthenticated: false,
  })),
}))

vi.mock('react-i18next', () => ({
  useTranslation: () => ({
    t: (key: string, options?: Record<string, string>) =>
      key === 'app.subtitle' && options?.version ? `${key}:${options.version}` : key,
    i18n: { language: 'en', changeLanguage: vi.fn() },
  }),
}))

import Login from '../../pages/Login'

describe('Login', () => {
  beforeEach(() => {
    localStorage.clear()
  })

  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('renders login form', () => {
    renderWithProviders(<Login />)
    expect(screen.getByPlaceholderText('auth.username')).toBeInTheDocument()
    expect(screen.getByPlaceholderText('auth.password')).toBeInTheDocument()
  })

  it('renders app title', () => {
    renderWithProviders(<Login />)
    expect(screen.getByText('app.title')).toBeInTheDocument()
  })

  it('renders app subtitle with runtime version', () => {
    renderWithProviders(<Login />)
    expect(screen.getByText((_, element) => element?.classList.contains('login-subtitle') && element.textContent?.includes(`app.subtitle:${productRuntimeVersion()}`) === true)).toBeInTheDocument()
  })

  it('renders submit button', () => {
    renderWithProviders(<Login />)
    expect(screen.getByText('auth.submit')).toBeInTheDocument()
  })

  it('renders error message on failed login', async () => {
    const { useAuth } = await import('../../hooks/useAuth')
    vi.mocked(useAuth).mockReturnValue({
      login: vi.fn().mockRejectedValue(new Error('Invalid')),
      logout: vi.fn(),
      user: null,
      accessToken: null,
      isAuthenticated: false,
    })

    const user = userEvent.setup()
    const { getByText, getByPlaceholderText } = renderWithProviders(<Login />)
    const usernameInput = getByPlaceholderText('auth.username')
    const passwordInput = getByPlaceholderText('auth.password')
    const submitBtn = getByText('auth.submit')

    await user.type(usernameInput, 'admin')
    await user.type(passwordInput, 'wrong-password')
    await user.click(submitBtn)

    expect(await screen.findByText('auth.error')).toBeInTheDocument()
  })
})
