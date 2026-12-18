/**
 * 本地 mock 后端，供 vite proxy 与截图使用。
 * node scripts/mock-api.mjs
 */
import http from 'node:http'
import { URL } from 'node:url'

const PORT = 3001

/** @type {Map<string, { cookie: string, user: object }>} */
const sessions = new Map()
/** @type {Map<string, object>} */
const usersByEmail = new Map([
  [
    'admin@example.com',
    {
      internalId: 1,
      email: 'admin@example.com',
      is_admin: true,
      password: 'admin123',
    },
  ],
  [
    'user@example.com',
    {
      internalId: 2,
      email: 'user@example.com',
      is_admin: false,
      password: 'user1234',
    },
  ],
])

let links = [
  {
    id: 1,
    owner_id: 2,
    original_url: 'https://example.com/docs',
    slug: 'demo123',
    status: 'active',
    expires_at: null,
    created_at: new Date().toISOString(),
    deleted: false,
  },
  {
    id: 2,
    owner_id: 2,
    original_url: 'https://example.com/old',
    slug: 'expired1',
    status: 'expired',
    expires_at: '2020-01-01T00:00:00.000Z',
    created_at: new Date().toISOString(),
    deleted: false,
  },
]

function json(res, status, body) {
  const payload = JSON.stringify(body)
  res.writeHead(status, {
    'Content-Type': 'application/json',
    'Content-Length': Buffer.byteLength(payload),
  })
  res.end(payload)
}

function parseBody(req) {
  return new Promise((resolve) => {
    let data = ''
    req.on('data', (chunk) => {
      data += chunk
    })
    req.on('end', () => {
      try {
        resolve(data ? JSON.parse(data) : {})
      } catch {
        resolve({})
      }
    })
  })
}

function getCookie(req, name) {
  const raw = req.headers.cookie ?? ''
  for (const part of raw.split(';')) {
    const [k, v] = part.trim().split('=')
    if (k === name) return decodeURIComponent(v ?? '')
  }
  return null
}

function sessionUser(req) {
  const sid = getCookie(req, 'sid')
  if (!sid) return null
  return sessions.get(sid)?.user ?? null
}

function newSession(res, user) {
  const sid = `s_${Math.random().toString(36).slice(2)}`
  sessions.set(sid, {
    cookie: sid,
    user: { email: user.email, is_admin: user.is_admin, internalId: user.internalId },
  })
  res.setHeader(
    'Set-Cookie',
    `sid=${encodeURIComponent(sid)}; Path=/; HttpOnly; SameSite=Lax`,
  )
}

function toApiItem(link) {
  return {
    id: link.id,
    slug: link.slug,
    original_url: link.original_url,
    status: link.status,
    expires_at: link.expires_at,
    created_at: link.created_at,
    updated_at: link.updated_at ?? link.created_at,
  }
}

function shanghaiDateDaysAgo(n) {
  const d = new Date(Date.now() - n * 86400000)
  return new Intl.DateTimeFormat('en-CA', {
    timeZone: 'Asia/Shanghai',
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
  }).format(d)
}

const server = http.createServer(async (req, res) => {
  const url = new URL(req.url ?? '/', `http://127.0.0.1:${PORT}`)
  const path = url.pathname
  const method = req.method ?? 'GET'

  if (method === 'POST' && path === '/api/auth/register') {
    const body = await parseBody(req)
    const email = String(body.email ?? '').toLowerCase()
    if (email === 'rodericliu@gmail.com') {
      return json(res, 409, {
        error: 'email_reserved',
        message: '该邮箱为保留账号，无法注册',
      })
    }
    if (usersByEmail.has(email)) {
      return json(res, 409, { error: 'email_taken', message: '邮箱已注册' })
    }
    const user = {
      internalId: 1000 + usersByEmail.size,
      email,
      is_admin: false,
      password: body.password,
    }
    usersByEmail.set(email, user)
    newSession(res, user)
    return json(res, 201, { email: user.email, is_admin: user.is_admin })
  }

  if (method === 'POST' && path === '/api/auth/login') {
    const body = await parseBody(req)
    const email = String(body.email ?? '').toLowerCase()
    const user = usersByEmail.get(email)
    if (!user || user.password !== body.password) {
      return json(res, 401, { error: 'unauthorized', message: '邮箱或密码错误' })
    }
    newSession(res, user)
    return json(res, 200, { email: user.email, is_admin: user.is_admin })
  }

  if (method === 'POST' && path === '/api/auth/logout') {
    const sid = getCookie(req, 'sid')
    if (sid) sessions.delete(sid)
    res.setHeader('Set-Cookie', 'sid=; Path=/; Max-Age=0')
    return json(res, 204, {})
  }

  if (method === 'GET' && path === '/api/auth/me') {
    const user = sessionUser(req)
    if (!user) return json(res, 401, { error: 'unauthorized', message: '未登录' })
    return json(res, 200, { email: user.email, is_admin: user.is_admin })
  }

  if (method === 'GET' && path === '/api/links') {
    const user = sessionUser(req)
    if (!user) return json(res, 401, { error: 'unauthorized', message: '未登录' })
    const list = links
      .filter((l) => l.owner_id === user.internalId && !l.deleted)
      .map(toApiItem)
    return json(res, 200, { links: list })
  }

  if (method === 'POST' && path === '/api/links') {
    const user = sessionUser(req)
    if (!user) return json(res, 401, { error: 'unauthorized', message: '未登录' })
    const body = await parseBody(req)
    const original_url = body.original_url ?? body.url
    if (!original_url || !String(original_url).startsWith('http')) {
      return json(res, 400, { error: 'invalid_url', message: '请输入有效的 http(s) URL' })
    }
    const slugInput = body.slug
    if (slugInput === 'admin') {
      return json(res, 400, { error: 'slug_reserved', message: '该路径为系统保留' })
    }
    if (slugInput === 'taken') {
      return json(res, 409, { error: 'slug_taken', message: '别名已被占用' })
    }
    if (slugInput && !/^[A-Za-z0-9_-]{4,32}$/.test(slugInput)) {
      return json(res, 400, { error: 'invalid_slug', message: '别名格式无效' })
    }
    const slug =
      slugInput ||
      Math.random().toString(36).slice(2, 9).replace(/[^a-z0-9]/gi, 'x').slice(0, 7)
    const link = {
      id: Date.now(),
      owner_id: user.internalId,
      original_url,
      slug,
      status: 'active',
      expires_at: body.expires_at ?? null,
      created_at: new Date().toISOString(),
      deleted: false,
    }
    links.push(link)
    return json(res, 201, toApiItem(link))
  }

  const deleteMatch = path.match(/^\/api\/links\/([^/]+)$/)
  if (method === 'DELETE' && deleteMatch) {
    const user = sessionUser(req)
    if (!user) return json(res, 401, { error: 'unauthorized', message: '未登录' })
    const id = deleteMatch[1]
    const link = links.find((l) => String(l.id) === id && l.owner_id === user.internalId)
    if (link) link.deleted = true
    return json(res, 204, {})
  }

  const statsMatch = path.match(/^\/api\/links\/([^/]+)\/stats$/)
  if (method === 'GET' && statsMatch) {
    const user = sessionUser(req)
    if (!user) return json(res, 401, { error: 'unauthorized', message: '未登录' })
    // 故意只返回部分天，便于前端补 0 逻辑在真实环境也可工作
    const days = [
      { date: shanghaiDateDaysAgo(2), count: 5 },
      { date: shanghaiDateDaysAgo(0), count: 12 },
    ]
    return json(res, 200, { days })
  }

  if (method === 'GET' && path === '/api/admin/links') {
    const user = sessionUser(req)
    if (!user) return json(res, 401, { error: 'unauthorized', message: '未登录' })
    if (!user.is_admin) return json(res, 403, { error: 'forbidden', message: '需要管理员权限' })
    return json(res, 200, { links: links.filter((l) => !l.deleted).map(toApiItem) })
  }

  const disableMatch = path.match(/^\/api\/admin\/links\/([^/]+)\/disable$/)
  if (method === 'POST' && disableMatch) {
    const user = sessionUser(req)
    if (!user?.is_admin) return json(res, 403, { error: 'forbidden', message: '需要管理员权限' })
    const link = links.find((l) => String(l.id) === disableMatch[1])
    if (link) link.status = 'disabled'
    return json(res, 200, link ? toApiItem(link) : null)
  }

  const enableMatch = path.match(/^\/api\/admin\/links\/([^/]+)\/enable$/)
  if (method === 'POST' && enableMatch) {
    const user = sessionUser(req)
    if (!user?.is_admin) return json(res, 403, { error: 'forbidden', message: '需要管理员权限' })
    const link = links.find((l) => String(l.id) === enableMatch[1])
    if (link) link.status = 'active'
    return json(res, 200, link ? toApiItem(link) : null)
  }

  json(res, 404, { error: 'not_found', message: 'Not found' })
})

server.listen(PORT, '127.0.0.1', () => {
  console.log(`Mock API listening on http://127.0.0.1:${PORT}`)
  console.log('Demo users: user@example.com / user1234 , admin@example.com / admin123')
})