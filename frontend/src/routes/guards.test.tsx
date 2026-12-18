import { describe, expect, it, vi, beforeEach, afterEach } from 'vitest'
import { screen, waitFor } from '@testing-library/react'
import { Routes, Route } from 'react-router-dom'
import { renderWithRouter } from '../test/test-utils'
import { ProtectedRoute } from '../components/ProtectedRoute'
import { AdminRoute } from '../components/AdminRoute'
import * as client from '../api/client'

function DashboardStub() {
  return <div>dashboard</div>
}
function LoginStub() {
  return <div>login-page</div>
}
function AdminStub() {
  return <div>admin-page</div>
}

describe('route guards', () => {
  beforeEach(() => {
    vi.spyOn(client.api, 'me').mockRejectedValue(
      new client.ApiClientError('未登录', 401, 'unauthorized'),
    )
  })

  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('redirects unauthenticated users from dashboard to login', async () => {
    renderWithRouter(
      <Routes>
        <Route path="/login" element={<LoginStub />} />
        <Route
          path="/dashboard"
          element={
            <ProtectedRoute>
              <DashboardStub />
            </ProtectedRoute>
          }
        />
      </Routes>,
      { initialEntries: ['/dashboard'] },
    )

    await waitFor(() => {
      expect(screen.getByText('login-page')).toBeInTheDocument()
    })
  })

  it('blocks non-admin from admin route', async () => {
    vi.spyOn(client.api, 'me').mockResolvedValue({
      id: 'u1',
      email: 'user@example.com',
      is_admin: false,
    })

    renderWithRouter(
      <Routes>
        <Route path="/dashboard" element={<div>dash</div>} />
        <Route
          path="/admin"
          element={
            <AdminRoute>
              <AdminStub />
            </AdminRoute>
          }
        />
      </Routes>,
      { initialEntries: ['/admin'] },
    )

    await waitFor(() => {
      expect(screen.queryByText('admin-page')).not.toBeInTheDocument()
    })
  })

  it('allows admin into admin route', async () => {
    vi.spyOn(client.api, 'me').mockResolvedValue({
      id: 'a1',
      email: 'admin@example.com',
      is_admin: true,
    })

    renderWithRouter(
      <Routes>
        <Route
          path="/admin"
          element={
            <AdminRoute>
              <AdminStub />
            </AdminRoute>
          }
        />
      </Routes>,
      { initialEntries: ['/admin'] },
    )

    await waitFor(() => {
      expect(screen.getByText('admin-page')).toBeInTheDocument()
    })
  })
})