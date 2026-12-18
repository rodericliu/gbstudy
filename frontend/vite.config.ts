import react from '@vitejs/plugin-react'
import http from 'node:http'
import type { Plugin } from 'vite'
import { defineConfig } from 'vitest/config'

const API_TARGET = process.env.VITE_API_PROXY_TARGET ?? 'http://127.0.0.1:8080'

/** 与 backend/internal/reserved/reserved.go 及前端路由对齐 */
const SPA_PATHS = new Set(['/login', '/register', '/dashboard', '/admin'])
const RESERVED_SLUGS = new Set([
  'login',
  'register',
  'signup',
  'logout',
  'admin',
  'api',
  'dashboard',
  'settings',
  'static',
  'assets',
  'health',
  'healthz',
  'docs',
  'me',
  'auth',
  'favicon.ico',
  'robots.txt',
])

function devShortLinkProxy(): Plugin {
  return {
    name: 'dev-short-link-proxy',
    configureServer(server) {
      server.middlewares.use((req, res, next) => {
        const raw = req.url ?? '/'
        const pathname = raw.split('?')[0] ?? '/'
        if (
          pathname.startsWith('/api') ||
          pathname.startsWith('/@') ||
          pathname.startsWith('/src') ||
          pathname.startsWith('/node_modules') ||
          pathname === '/' ||
          pathname === '/favicon.svg' ||
          pathname === '/icons.svg'
        ) {
          next()
          return
        }
        if (SPA_PATHS.has(pathname) || [...SPA_PATHS].some((p) => pathname.startsWith(`${p}/`))) {
          next()
          return
        }
        const slug = pathname.replace(/^\//, '').split('/')[0] ?? ''
        if (!slug || RESERVED_SLUGS.has(slug.toLowerCase())) {
          next()
          return
        }
        if (!/^[A-Za-z0-9_-]{4,32}$/.test(slug)) {
          next()
          return
        }

        const backend = new URL(raw, API_TARGET)
        const forwarded = { ...req.headers, host: backend.host }
        const proxyReq = http.request(
          backend,
          { method: req.method, headers: forwarded },
          (proxyRes) => {
            res.writeHead(proxyRes.statusCode ?? 502, proxyRes.headers)
            proxyRes.pipe(res)
          },
        )
        proxyReq.on('error', (err) => {
          res.statusCode = 502
          res.end(String(err))
        })
        req.pipe(proxyReq)
      })
    },
  }
}

// https://vite.dev/config/
export default defineConfig({
  plugins: [react(), devShortLinkProxy()],
  server: {
    proxy: {
      '/api': {
        target: API_TARGET,
        changeOrigin: true,
      },
    },
  },
  test: {
    environment: 'jsdom',
    setupFiles: ['./src/test/setup.ts'],
    globals: true,
  },
})