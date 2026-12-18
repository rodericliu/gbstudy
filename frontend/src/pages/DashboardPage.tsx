import { useCallback, useEffect, useState, type FormEvent } from 'react'
import { ApiClientError, api } from '../api/client'
import { Layout } from '../components/Layout'
import { StatsChart } from '../components/StatsChart'
import type { ShortLink } from '../api/types'
import { linkStatusLabel, shortLinkUrl } from '../utils/linkStatus'
import { normalizeDailyStats } from '../utils/stats'

const CREATE_ERROR_HINT: Record<string, string> = {
  slug_taken: 'slug_taken — 已被占用',
  slug_reserved: 'slug_reserved — 保留路径',
  invalid_url: 'invalid_url — URL 无效',
  invalid_slug: 'invalid_slug — 别名无效',
  invalid_expiry: 'invalid_expiry — 过期时间无效',
}

export function DashboardPage() {
  const [links, setLinks] = useState<ShortLink[]>([])
  const [loading, setLoading] = useState(true)
  const [listError, setListError] = useState<string | null>(null)

  const [originalUrl, setOriginalUrl] = useState('')
  const [slug, setSlug] = useState('')
  const [expiresAt, setExpiresAt] = useState('')
  const [createError, setCreateError] = useState<string | null>(null)
  const [createErrorCode, setCreateErrorCode] = useState<string | null>(null)
  const [creating, setCreating] = useState(false)

  const [selectedId, setSelectedId] = useState<string | null>(null)
  const [statsLoading, setStatsLoading] = useState(false)
  const [statsData, setStatsData] = useState(() => normalizeDailyStats([]))

  const loadLinks = useCallback(async () => {
    setListError(null)
    setLoading(true)
    try {
      const data = await api.listMyLinks()
      setLinks(data)
      if (data.length && !selectedId) {
        setSelectedId(data[0].id)
      }
    } catch (err) {
      setListError(err instanceof ApiClientError ? err.message : '加载失败')
    } finally {
      setLoading(false)
    }
  }, [selectedId])

  useEffect(() => {
    void loadLinks()
  }, [loadLinks])

  const loadStatsFor = useCallback(async (id: string) => {
    setStatsLoading(true)
    try {
      const res = await api.linkStats(id)
      setStatsData(normalizeDailyStats(res.daily))
    } catch {
      setStatsData(normalizeDailyStats([]))
    } finally {
      setStatsLoading(false)
    }
  }, [])

  useEffect(() => {
    if (!selectedId) {
      setStatsData(normalizeDailyStats([]))
      return
    }
    void loadStatsFor(selectedId)
  }, [selectedId, loadStatsFor])

  async function onCreate(e: FormEvent) {
    e.preventDefault()
    setCreateError(null)
    setCreateErrorCode(null)
    setCreating(true)
    try {
      const body: { url: string; slug?: string; expires_at?: string | null } = {
        url: originalUrl.trim(),
      }
      if (slug.trim()) body.slug = slug.trim()
      if (expiresAt) {
        body.expires_at = new Date(expiresAt).toISOString()
      }
      const created = await api.createLink(body)
      setOriginalUrl('')
      setSlug('')
      setExpiresAt('')
      await loadLinks()
      setSelectedId(created.id)
    } catch (err) {
      if (err instanceof ApiClientError) {
        setCreateError(err.message)
        setCreateErrorCode(err.code ?? null)
      } else {
        setCreateError('创建失败')
      }
    } finally {
      setCreating(false)
    }
  }

  async function onDelete(id: string) {
    if (!confirm('确定删除该短链？（软删除，不可恢复展示）')) return
    try {
      await api.deleteLink(id)
      if (selectedId === id) setSelectedId(null)
      await loadLinks()
    } catch (err) {
      alert(err instanceof ApiClientError ? err.message : '删除失败')
    }
  }

  return (
    <Layout>
      <div className="page-header">
        <h1>我的短链</h1>
        <p className="muted">创建、管理与查看最近 30 天点击统计</p>
      </div>

      <div className="grid-2">
        <section className="card">
          <h2>创建短链</h2>
          <form className="form" onSubmit={onCreate}>
            <label>
              原始 URL <span className="required">*</span>
              <input
                type="url"
                placeholder="https://example.com/page"
                value={originalUrl}
                onChange={(ev) => setOriginalUrl(ev.target.value)}
                required
              />
            </label>
            <label>
              自定义别名（可选，4–32 位）
              <input
                type="text"
                placeholder="留空则自动生成 7 位"
                value={slug}
                onChange={(ev) => setSlug(ev.target.value)}
                pattern="[A-Za-z0-9_-]{4,32}"
                title="字母、数字、连字符、下划线，区分大小写"
              />
            </label>
            <label>
              过期时间（可选）
              <input
                type="datetime-local"
                value={expiresAt}
                onChange={(ev) => setExpiresAt(ev.target.value)}
              />
            </label>
            {createError ? (
              <div role="alert" className="alert alert-error">
                <strong>{createError}</strong>
                {createErrorCode && CREATE_ERROR_HINT[createErrorCode] ? (
                  <p className="alert-detail">{CREATE_ERROR_HINT[createErrorCode]}</p>
                ) : createErrorCode ? (
                  <p className="alert-detail">
                    错误码：<code>{createErrorCode}</code>
                  </p>
                ) : null}
              </div>
            ) : null}
            <button type="submit" className="btn btn-primary" disabled={creating}>
              {creating ? '创建中…' : '创建'}
            </button>
          </form>
        </section>

        <section className="card">
          {statsLoading ? <p className="muted">加载统计…</p> : <StatsChart data={statsData} />}
          {!selectedId && !statsLoading ? (
            <p className="muted chart-empty">选择下方短链查看点击图</p>
          ) : null}
        </section>
      </div>

      <section className="card">
        <h2>短链列表</h2>
        {loading ? <p className="muted">加载中…</p> : null}
        {listError ? (
          <div role="alert" className="alert alert-error">
            {listError}
          </div>
        ) : null}
        {!loading && !links.length ? <p className="muted">暂无短链，请先创建</p> : null}
        {links.length > 0 ? (
          <div className="table-wrap">
            <table className="data-table">
              <thead>
                <tr>
                  <th>短链</th>
                  <th>目标 URL</th>
                  <th>状态</th>
                  <th>过期时间</th>
                  <th />
                </tr>
              </thead>
              <tbody>
                {links.map((link) => (
                  <tr
                    key={link.id}
                    className={selectedId === link.id ? 'row-selected' : ''}
                    onClick={() => {
                      if (selectedId === link.id) {
                        void loadStatsFor(link.id)
                      } else {
                        setSelectedId(link.id)
                      }
                    }}
                  >
                    <td>
                      <a
                        href={shortLinkUrl(link.short_path)}
                        target="_blank"
                        rel="noreferrer"
                        onClick={(ev) => ev.stopPropagation()}
                      >
                        {shortLinkUrl(link.short_path)}
                      </a>
                    </td>
                    <td className="cell-url" title={link.original_url}>
                      {link.original_url}
                    </td>
                    <td>
                      <span className={`badge badge-${link.status}`}>{linkStatusLabel(link)}</span>
                    </td>
                    <td>{link.expires_at ? new Date(link.expires_at).toLocaleString('zh-CN') : '—'}</td>
                    <td>
                      <button
                        type="button"
                        className="btn btn-danger btn-sm"
                        onClick={(ev) => {
                          ev.stopPropagation()
                          void onDelete(link.id)
                        }}
                      >
                        删除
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