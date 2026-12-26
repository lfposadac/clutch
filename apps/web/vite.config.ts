import { defineConfig, loadEnv, type Plugin } from 'vite'
import react from '@vitejs/plugin-react'

// En Cloudflare Pages las cabeceras van en public/_headers; el <meta> cubre
// cualquier otro hosting estático. connect-src: solo el propio origen y la API.
function csp(apiUrl: string, demo: boolean): Plugin {
  const api = apiUrl ? ' ' + new URL(apiUrl).origin : ''
  const policy = [
    "default-src 'self'",
    // La demo ejecuta el motor de brackets en WebAssembly.
    demo ? "script-src 'self' 'wasm-unsafe-eval'" : "script-src 'self'",
    "style-src 'self'",
    "img-src 'self' data:",
    "font-src 'self'",
    `connect-src 'self'${api}`,
    "object-src 'none'",
    "base-uri 'self'",
    "form-action 'self'",
  ].join('; ')
  return {
    name: 'clutch-csp',
    apply: 'build',
    transformIndexHtml: (html) =>
      html.replace('<meta charset="UTF-8" />', `<meta charset="UTF-8" />\n    <meta http-equiv="Content-Security-Policy" content="${policy}" />`),
  }
}

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), 'VITE_')
  return {
    // BASE_PATH: carpeta de la demo en GitHub Pages (/clutch/).
    base: process.env.BASE_PATH ?? '/',
    plugins: [react(), csp(env.VITE_API_URL ?? '', env.VITE_DEMO === 'true')],
    server: {
      port: 5174,
      // En desarrollo /v1 va a la API de Go: mismo origen, sin CORS.
      proxy: { '/v1': { target: process.env.VITE_API_PROXY ?? 'http://localhost:8080', changeOrigin: true } },
    },
    build: { sourcemap: false },
  }
})
