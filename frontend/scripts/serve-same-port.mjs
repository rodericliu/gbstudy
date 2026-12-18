/**
 * 模拟「Go 同端口提供 dist + /api + /{slug}」：
 * - /api/* 反代到 BACKEND（默认 127.0.0.1:8080）
 * - 前端应用路由与静态资源从 dist 提供，其余未知路径反代到 BACKEND（短链跳转）
 *
 * 启动前：npm run build；后端 APP_BASE_URL 应设为本服务监听地址（默认 http://127.0.0.1:9080）
 */
import { createServer } from 'node:http'
import { readFile } from 'node:fs/promises'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const __dirname = path.dirname(fileURLToPath(import.meta.url))
const DIST = path.resolve(__dirname, '../dist')
const BACKEND = process.env.BACKEND_TARGET ?? 'http://127.0.0.1:8080'
const PORT = Number(process.env.SAME_PORT ?? 9080)

const SPA_PREFIXES = ['/login', '/register', '/dashboard', '/admin']
const RESERVED_SLUGS = new Set([
  'login', 'register', 'signup', 'logout', 'admin', 'api', 'dashboard',
  'settings', 'static', 'assets', 'health', 'healthz', 'docs', 'me', 'auth',
])

async function proxy(req, res, targetUrl) {
  const headers = { ...req.headers, host: new URL(targetUrl).host }
  delete headers.connection
  const body = req.method !== 'GET' && req.method !== 'HEAD'
    ? await new Promise((resolve, reject) => {
        const chunks = []
        req.on('data', (c) => chunks.push(c))
        req.on('end', () => resolve(Buffer.concat(chunks)))
        req.on('error', reject)
      })
    : undefined
  const upstream = await fetch(targetUrl, { method: req.method, headers, body, redirect: 'manual' })
  res.statusCode = upstream.status
  upstream.headers.forEach((v, k) => {
    if (k.toLowerCase() === 'transfer-encoding') return
    res.setHeader(k, v)
  })
  const buf = Buffer.from(await upstream.arrayBuffer())
  res.end(buf)
}

function isSpaRoute(urlPath) {
  if (urlPath === '/' ) return true
  return SPA_PREFIXES.some((p) => urlPath === p || urlPath.startsWith(`${p}/`))
}

const MIME = {
  '.html': 'text/html; charset=utf-8',
  '.js': 'text/javascript; charset=utf-8',
  '.css': 'text/css; charset=utf-8',
  '.svg': 'image/svg+xml',
}

function mimeFor(filePath) {
  return MIME[path.extname(filePath)] ?? 'application/octet-stream'
}

async function serveFile(res, filePath, contentType) {
  const data = await readFile(filePath)
  res.setHeader('Content-Type', contentType ?? mimeFor(filePath))
  res.end(data)
}

const server = createServer(async (req, res) => {
  try {
    const url = new URL(req.url ?? '/', `http://127.0.0.1:${PORT}`)
    const p = url.pathname

    if (p.startsWith('/api/')) {
      await proxy(req, res, `${BACKEND}${p}${url.search}`)
      return
    }

    if (p.startsWith('/assets/') || p === '/favicon.svg' || p === '/icons.svg') {
      const file = path.join(DIST, p)
      await serveFile(res, file)
      return
    }

    if (isSpaRoute(p)) {
      await serveFile(res, path.join(DIST, 'index.html'), 'text/html; charset=utf-8')
      return
    }

    const slug = p.replace(/^\//, '').split('/')[0]
    if (slug && !RESERVED_SLUGS.has(slug.toLowerCase()) && /^[A-Za-z0-9_-]{4,32}$/.test(slug)) {
      await proxy(req, res, `${BACKEND}${p}${url.search}`)
      return
    }

    if (p === '/') {
      await serveFile(res, path.join(DIST, 'index.html'), 'text/html; charset=utf-8')
      return
    }

    await serveFile(res, path.join(DIST, 'index.html'), 'text/html; charset=utf-8')
  } catch (e) {
    res.statusCode = 500
    res.end(String(e))
  }
})

server.listen(PORT, '127.0.0.1', () => {
  console.log(`same-port gateway http://127.0.0.1:${PORT} → api/static; slugs → ${BACKEND}`)
})