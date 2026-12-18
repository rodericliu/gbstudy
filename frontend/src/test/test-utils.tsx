import { render, type RenderOptions } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import type { ReactElement } from 'react'
import { AuthProvider } from '../context/AuthContext'

export function renderWithRouter(ui: ReactElement, options?: RenderOptions & { initialEntries?: string[] }) {
  const { initialEntries = ['/'], ...rest } = options ?? {}
  return render(
    <MemoryRouter initialEntries={initialEntries}>
      <AuthProvider>{ui}</AuthProvider>
    </MemoryRouter>,
    rest,
  )
}