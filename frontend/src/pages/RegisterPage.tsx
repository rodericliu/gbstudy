import { useState, type FormEvent } from 'react'
import { Link, Navigate, useNavigate } from 'react-router-dom'
import { ApiClientError } from '../api/client'
import { isApiErrorCode } from '../api/errors'
import { Layout } from '../components/Layout'
import { useAuth } from '../context/AuthContext'

export function RegisterPage() {
  const { user, register } = useAuth()
  const navigate = useNavigate()

  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState<string | null>(null)
  const [errorCode, setErrorCode] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)

  if (user) {
    return <Navigate to="/dashboard" replace />
  }

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    setError(null)
    setErrorCode(null)
    setSubmitting(true)
    try {
      await register(email.trim(), password)
      navigate('/dashboard', { replace: true })
    } catch (err) {
      if (err instanceof ApiClientError) {
        setError(err.message)
        setErrorCode(err.code ?? null)
      } else {
        setError('注册失败')
      }
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <Layout>
      <div className="auth-panel">
        <h1>注册</h1>
        <p className="muted">无需邮箱验证，注册后即可创建短链</p>
        <form className="form" onSubmit={onSubmit}>
          <label>
            邮箱
            <input
              type="email"
              autoComplete="email"
              value={email}
              onChange={(ev) => setEmail(ev.target.value)}
              required
            />
          </label>
          <label>
            密码
            <input
              type="password"
              autoComplete="new-password"
              value={password}
              onChange={(ev) => setPassword(ev.target.value)}
              required
              minLength={6}
            />
          </label>
          {error ? (
            <div role="alert" className="alert alert-error">
              <strong>{error}</strong>
              {errorCode === 'email_reserved' || isApiErrorCode(errorCode ?? undefined, 'email_reserved') ? (
                <p className="alert-detail">
                  错误码：<code>email_reserved</code> — 保留邮箱（如 rodericliu@gmail.com）无法用于注册。
                </p>
              ) : errorCode ? (
                <p className="alert-detail">
                  错误码：<code>{errorCode}</code>
                </p>
              ) : null}
            </div>
          ) : null}
          <button type="submit" className="btn btn-primary" disabled={submitting}>
            {submitting ? '注册中…' : '注册'}
          </button>
        </form>
        <p className="form-footer">
          已有账号？<Link to="/login">登录</Link>
        </p>
      </div>
    </Layout>
  )
}