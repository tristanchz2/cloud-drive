const BASE = import.meta.env.VITE_API_BASE || ''

export async function request(path, options = {}) {
  const headers = { ...options.headers }
  const token = localStorage.getItem('token')
  if (token && !headers['Authorization']) {
    headers['Authorization'] = `Bearer ${token}`
  }
  if (!(options.body instanceof FormData) && !headers['Content-Type']) {
    headers['Content-Type'] = 'application/json'
  }

  const res = await fetch(`${BASE}${path}`, {
    ...options,
    headers,
  })

  if (!res.ok) {
    throw new Error(`Failed: ${res.status}`)
  }
  return res.json()
}

export default request
