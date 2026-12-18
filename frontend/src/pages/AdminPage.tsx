import { useCallback, useEffect, useState } from 'react'
import { ApiClientError, api } from '../api/client'
import { Layout } from '../components/Layout'
import type { ShortLink } from '../api/types'
import { linkStatusLabel, shortLinkUrl } from '../utils/linkStatus'

export function AdminPage() {
  const [links, setLinks] = useState<ShortLink[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [busyId, setBusyId] = useState<string | null>(null)

  const load = useCallback(async () => {
    setError(null)
    setLoading(true)
    try {
      const data = await api.adminListLinks()
      setLinks(data)
    } catch (err) {
      if (err instanceof ApiClientError && err.status === 403) {
        setError('非管理员无法访问管理端（403）')
      } else {
        setError(err instanceof ApiClientError ? err.message : '加载失败')
      }
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    void load()
  }, [load])

  async function toggleDisable(link: ShortLink) {
    setBusyId(link.id)
    try {
      if (link.status === 'disabled') {
        await api.adminEnableLink(link.id)
      } else {
        await api.adminDisableLink(link.id)
      }
      await load()
    } catch (err) {
      alert(err instanceof ApiClientError ? err.message : '操作失败')
    } finally {
      setBusyId(null)
    }
  }

  return (
    <Layout>
      <div className="page-header">
        <h1>管理端</h1>
        <p className="muted">查看全部短链，禁用或解除禁用（本次不含用户与权限管理）</p>
      </div>

      <section className="card">
        {loading ? <p className="muted">加载中…</p> : null}
        {error ? (
          <div role="alert" className="alert alert-error">
            {error}
          </div>
        ) : null}
        {!loading && links.length === 0 && !error ? <p className="muted">暂无短链</p> : null}
        {links.length > 0 ? (
          <div className="table-wrap">
            <table className="data-table">
              <thead>
                <tr>
                  <th>短链</th>
                  <th>目标 URL</th>
                  <th>所属用户</th>
                  <th>状态</th>
                  <th>操作</th>
                </tr>
              </thead>
              <tbody>
                {links.map((link) => (
                  <tr key={link.id}>
                    <td>
                      <a href={shortLinkUrl(link.short_path)} target="_blank" rel="noreferrer">
                        {link.slug}
                      </a>
                    </td>
                    <td className="cell-url" title={link.original_url}>
                      {link.original_url}
                    </td>
                    <td>{link.owner_email ?? '—'}</td>
                    <td>
                      <span className={`badge badge-${link.status}`}>{linkStatusLabel(link)}</span>
                    </td>
                    <td>
                      <button
                        type="button"
                        className="btn btn-secondary btn-sm"
                        disabled={busyId === link.id}
                        onClick={() => void toggleDisable(link)}
                      >
                        {link.status === 'disabled' ? '解除禁用' : '禁用'}
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        ) : null}
      </section>
    </Layout>
  )
}