import { render, type RenderOptions } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter } from 'react-router-dom'
import { AuthProvider } from '../hooks/useAuth'
import { type ReactNode } from 'react'

function createTestQueryClient() {
  return new QueryClient({
    defaultOptions: {
      queries: { retry: false, gcTime: 0 },
      mutations: { retry: false },
    },
  })
}

interface WrapperProps {
  children: ReactNode
  initialEntries?: string[]
  withRouter?: boolean
}

function AllProviders({ children, initialEntries = ['/'], withRouter = true }: WrapperProps) {
  const queryClient = createTestQueryClient()
  const content = <AuthProvider>{children}</AuthProvider>
  return (
    <QueryClientProvider client={queryClient}>
      {withRouter ? <MemoryRouter initialEntries={initialEntries}>{content}</MemoryRouter> : content}
    </QueryClientProvider>
  )
}

export function renderWithProviders(
  ui: ReactNode,
  options?: RenderOptions & { initialEntries?: string[]; withRouter?: boolean },
) {
  const { initialEntries, withRouter, ...renderOptions } = options || {}
  return render(ui, {
    wrapper: ({ children }) => (
      <AllProviders initialEntries={initialEntries} withRouter={withRouter}>{children}</AllProviders>
    ),
    ...renderOptions,
  })
}

export { AllProviders }
