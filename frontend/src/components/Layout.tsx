import { Link, useNavigate } from 'react-router-dom'
import { useAuth } from '../context/AuthContext'

export function Layout({ children }: { children: React.ReactNode }) {
  const { user, logout } = useAuth()
  const navigate = useNavigate()

  return (
    <div className="app-shell">
      <header className="topbar">
        <Link to={user ? '/dashboard' : '/login'} className="brand">
          团队短链
        </Link>
        <nav className="nav-links">
          {user ? (
            <>
              <Link to="/dashboard">我的短链</Link>
              {user.is_admin ? <Link to="/admin">管理端</Link> : null}
              <span className="nav-email">{user.email}</span>
              <button
                type="button"
                className="btn btn-ghost"
                onClick={async () => {
                  await logout()
                  navigate('/login')
                }}
              >
                退出
              </button>
            </>
          ) : (
            <>
              <Link to="/login">登录</Link>
              <Link to="/register">注册</Link>
            </>
          )}
        </nav>
      </header>
      <main className="main-content">{children}</main>
    </div>
  )
}