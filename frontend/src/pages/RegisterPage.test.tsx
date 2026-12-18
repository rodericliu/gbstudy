import { describe, expect, it, vi, beforeEach, afterEach } from 'vitest'
import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { RegisterPage } from './RegisterPage'
import { renderWithRouter } from '../test/test-utils'
import * as client from '../api/client'

describe('RegisterPage', () => {
  beforeEach(() => {
    vi.spyOn(client.api, 'me').mockRejectedValue(
      new client.ApiClientError('未登录', 401, 'unauthorized'),
    )
  })

  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('shows email_reserved error clearly', async () => {
    const user = userEvent.setup()
    vi.spyOn(client.api, 'register').mockRejectedValue(
      new client.ApiClientError('该邮箱为保留账号，无法注册', 409, 'email_reserved'),
    )

    renderWithRouter(<RegisterPage />, { initialEntries: ['/register'] })

    await user.type(screen.getByLabelText('邮箱'), 'rodericliu@gmail.com')
    await user.type(screen.getByLabelText('密码'), 'password1')
    await user.click(screen.getByRole('button', { name: '注册' }))

    await waitFor(() => {
      expect(screen.getByRole('alert')).toHaveTextContent('保留')
      expect(screen.getByRole('alert')).toHaveTextContent('email_reserved')
    })
  })
})