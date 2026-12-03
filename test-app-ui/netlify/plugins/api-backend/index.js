const defaultNgrokUrl = 'https://meningococcic-semireflexively-harlee.ngrok-free.dev'

export function onPreBuild({ netlifyConfig, utils }) {
  const backend = process.env.TRACKER_BACKEND?.trim() || 'render'
  if (backend === 'render') return
  if (backend !== 'ngrok') {
    return utils.build.failBuild('Set TRACKER_BACKEND to render or ngrok.')
  }

  const tunnelUrl = process.env.NGROK_BACKEND_URL?.trim() || defaultNgrokUrl
  const invalidUrl = 'Set NGROK_BACKEND_URL to the HTTPS origin of the ngrok tunnel.'
  let tunnel
  try {
    tunnel = new URL(tunnelUrl)
  } catch {
    return utils.build.failBuild(invalidUrl)
  }
  if (
    tunnel.protocol !== 'https:' ||
    tunnel.username || tunnel.password ||
    tunnel.pathname !== '/' || tunnel.search || tunnel.hash
  ) {
    return utils.build.failBuild(invalidUrl)
  }

  const apiRewrite = netlifyConfig.redirects.find(({ from }) => from === '/api/*')
  if (!apiRewrite) return utils.build.failBuild('The /api/* rewrite is missing from netlify.toml.')

  apiRewrite.to = `${tunnel.origin}/api/:splat`
  apiRewrite.headers = { ...apiRewrite.headers, 'ngrok-skip-browser-warning': '1' }
}
