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
    const err = new Error(`Failed: ${res.status}`)
    err.status = res.status
    throw err
  }
  return res.json()
}

export function listFiles(driveType, { parentId = null, limit = 50, offset = 0 } = {}) {
  const params = new URLSearchParams({
    limit: String(limit),
    offset: String(offset),
  })
  if (parentId) {
    params.set('parent_id', parentId)
  }
  return request(`/api/${driveType}/files?${params.toString()}`)
}

export function uploadFile(driveType, file, parentId = null) {
  const formData = new FormData()
  formData.append('file', file)
  if (parentId) {
    formData.append('parent_id', parentId)
  }
  return request(`/api/${driveType}/files`, {
    method: 'POST',
    body: formData,
  })
}

export function createFolder(driveType, name, parentId = null) {
  return request(`/api/${driveType}/folders`, {
    method: 'POST',
    body: JSON.stringify({
      name,
      parent_id: parentId || null,
    }),
  })
}

export function deleteItem(driveType, id) {
  const params = new URLSearchParams({ id })
  return request(`/api/${driveType}/files?${params.toString()}`, {
    method: 'DELETE',
  })
}

export function batchDeleteItems(driveType, ids) {
  return request(`/api/${driveType}/files/batch-delete`, {
    method: 'POST',
    body: JSON.stringify({ ids }),
  })
}

async function fetchFileBlob(driveType, id) {
  const headers = {}
  const token = localStorage.getItem('token')
  if (token) {
    headers['Authorization'] = `Bearer ${token}`
  }

  const params = new URLSearchParams({ id })
  const res = await fetch(`${BASE}/api/${driveType}/files/download?${params.toString()}`, {
    headers,
  })
  if (!res.ok) {
    const err = new Error(`Download failed: ${res.status}`)
    err.status = res.status
    throw err
  }
  return res.blob()
}

export async function fetchFileBlobUrl(driveType, id) {
  const blob = await fetchFileBlob(driveType, id)
  return URL.createObjectURL(blob)
}

export async function downloadFile(driveType, item) {
  const blob = await fetchFileBlob(driveType, item.id)
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = item.name || 'download'
  document.body.appendChild(link)
  link.click()
  link.remove()
  URL.revokeObjectURL(url)
}

export default request
