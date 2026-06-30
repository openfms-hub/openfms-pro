import { createContext, useContext, useState, useCallback, type ReactNode } from 'react'
import { login as apiLogin } from '../api/client'
import type { User, LoginResponse } from '../types'

interface AuthState {
  user: User | null
  accessToken: string | null
  isAuthenticated: boolean
}

interface AuthContextType extends AuthState {
  login: (username: string, password: string) => Promise<void>
  logout: () => void
}

const AuthContext = createContext<AuthContextType | null>(null)

function loadAuth(): AuthState {
  const token = localStorage.getItem('access_token')
  const userJson = localStorage.getItem('user')
  if (token && userJson) {
    try {
      return { user: JSON.parse(userJson), accessToken: token, isAuthenticated: true }
    } catch { /* fall through */ }
  }
  return { user: null, accessToken: null, isAuthenticated: false }
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const [state, setState] = useState<AuthState>(loadAuth)

  const login = useCallback(async (username: string, password: string) => {
    const resp: LoginResponse = await apiLogin({ username, password })
    localStorage.setItem('access_token', resp.access_token)
    localStorage.setItem('refresh_token', resp.refresh_token)
    localStorage.setItem('user', JSON.stringify(resp.user))
    setState({ user: resp.user, accessToken: resp.access_token, isAuthenticated: true })
  }, [])

  const logout = useCallback(() => {
    localStorage.removeItem('access_token')
    localStorage.removeItem('refresh_token')
    localStorage.removeItem('user')
    setState({ user: null, accessToken: null, isAuthenticated: false })
    window.location.href = '/login'
  }, [])

  return (
    <AuthContext.Provider value={{ ...state, login, logout }}>
      {children}
    </AuthContext.Provider>
  )
}

export function useAuth() {
  const ctx = useContext(AuthContext)
  if (!ctx) throw new Error('useAuth must be used within AuthProvider')
  return ctx
}