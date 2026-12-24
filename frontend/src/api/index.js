import { generateWebpThumbnail } from '@/utils/thumbnail'

const BASE = import.meta.env.VITE_API_BASE || ''
const ENV_R2_PUBLIC_BASE = import.meta.env.VITE_R2_PUBLIC_BASE || ''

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

export function listAllGalleryFiles() {
  return request('/api/gallery/files?all=1')
}

export function listPendingReviews() {
  return request('/api/gallery/reviews')
}

export function presignReviewReplace(id, contentType = '', includeThumbnail = true) {
  return request('/api/gallery/reviews/presign-replace', {
    method: 'POST',
    body: JSON.stringify({
      id,
      content_type: contentType,
      include_thumbnail: Boolean(includeThumbnail),
    }),
  })
}

export function updateReviewCrop(
  id,
  { filePath = '', size = 0, thumbnailPath = '', hasThumbnail = false } = {}
) {
  return request('/api/gallery/reviews/crop', {
    method: 'POST',
    body: JSON.stringify({
      id,
      file_path: filePath,
      size,
      thumbnail_path: thumbnailPath,
      has_thumbnail: Boolean(hasThumbnail),
    }),
  })
}

export function approveReview(id, { name = '', size = 0, hasThumbnail = null } = {}) {
  const payload = { id }
  if (name) payload.name = name
  if (size > 0) payload.size = size
  if (hasThumbnail !== null) payload.has_thumbnail = Boolean(hasThumbnail)
  return request('/api/gallery/reviews/approve', {
    method: 'POST',
    body: JSON.stringify(payload),
  })
}

export function rejectReview(id) {
  return request('/api/gallery/reviews/reject', {
    method: 'POST',
    body: JSON.stringify({ id }),
  })
}

export function deriveR2ThumbnailPath(filePath) {
  const cleanPath = String(filePath || '').replace(/^\/+/, '')
  if (!cleanPath.startsWith('images/')) return ''
  const rel = cleanPath.slice('images/'.length)
  const dotIdx = rel.lastIndexOf('.')
  const stem = dotIdx !== -1 ? rel.slice(0, dotIdx) : rel
  return `thumbnails/${stem}.webp`
}

export function buildR2ImageUrl(
  publicBaseUrl,
  filePath,
  { width = 0, quality = 82, original = false, thumbnail = false } = {}
) {
  const base = String(publicBaseUrl || ENV_R2_PUBLIC_BASE || '').replace(/\/+$/, '')
  const cleanPath = String(filePath || '').replace(/^\/+/, '')
  if (!base || !cleanPath) return ''

  if (thumbnail) {
    const thumbPath = deriveR2ThumbnailPath(cleanPath)
    if (thumbPath) {
      return `${base}/${thumbPath}`
    }
  }

  if (original || !width) {
    return `${base}/${cleanPath}`
  }
  return `${base}/cdn-cgi/image/width=${width},quality=${quality},format=auto/${cleanPath}`
}

export function getUploadSignature(filename, fileType, includeThumbnail = false) {
  return request('/api/upload/get-signature', {
    method: 'POST',
    body: JSON.stringify({
      filename,
      file_type: fileType || '',
      include_thumbnail: Boolean(includeThumbnail),
    }),
  })
}

export function putFileToR2(
  uploadUrl,
  file,
  onProgress = null,
  { contentType = '', cacheControl = '' } = {}
) {
  return new Promise((resolve, reject) => {
    const xhr = new XMLHttpRequest()
    xhr.open('PUT', uploadUrl)
    const resolvedType = contentType || file.type
    if (resolvedType) {
      xhr.setRequestHeader('Content-Type', resolvedType)
    }
    if (cacheControl) {
      xhr.setRequestHeader('Cache-Control', cacheControl)
    }

    if (onProgress) {
      xhr.upload.onprogress = (event) => {
        if (event.lengthComputable) {
          onProgress(Math.round((event.loaded / event.total) * 100))
        }
      }
    }

    xhr.onload = () => {
      if (xhr.status >= 200 && xhr.status < 300) {
        resolve()
      } else {
        const err = new Error(`R2 upload failed: ${xhr.status}`)
        err.status = xhr.status
        reject(err)
      }
    }

    xhr.onerror = () => {
      reject(new Error('Network error uploading to R2 (check R2 bucket CORS policy)'))
    }

    xhr.send(file)
  })
}

export function completeGalleryUpload({
  filePath,
  title,
  size = 0,
  parentId = null,
  thumbnail = false,
}) {
  return request('/api/upload/complete', {
    method: 'POST',
    body: JSON.stringify({
      file_path: filePath,
      title,
      size,
      parent_id: parentId || null,
      thumbnail: Boolean(thumbnail),
    }),
  })
}

export async function uploadFile(driveType, file, parentId = null, onProgress = null) {
  // Gallery uploads go directly from browser -> Cloudflare R2 via presigned PUT
  if (driveType === 'gallery') {
    let thumbBlob = null
    try {
      thumbBlob = await generateWebpThumbnail(file, { maxSize: 500, quality: 0.72 })
    } catch {
      thumbBlob = null
    }

    const hasThumb = Boolean(thumbBlob)
    const sig = await getUploadSignature(file.name, file.type, hasThumb)
    const canUploadThumb = Boolean(hasThumb && sig.thumbnail_upload_url)

    await putFileToR2(sig.upload_url, file, (pct) => {
      if (onProgress) {
        onProgress(canUploadThumb ? Math.min(85, Math.round(pct * 0.85)) : pct)
      }
    })

    let thumbnailUploaded = false
    if (canUploadThumb) {
      await putFileToR2(
        sig.thumbnail_upload_url,
        thumbBlob,
        (pct) => {
          if (onProgress) {
            onProgress(85 + Math.round(pct * 0.15))
          }
        },
        {
          contentType: 'image/webp',
          cacheControl: 'public, max-age=31536000, immutable',
        }
      )
      thumbnailUploaded = true
    }

    return completeGalleryUpload({
      filePath: sig.file_path,
      title: file.name,
      size: file.size,
      parentId,
      thumbnail: thumbnailUploaded,
    })
  }

  // Personal Drive & Music Drive upload directly to VPS
  const formData = new FormData()
  formData.append('file', file)
  if (parentId) {
    formData.append('parent_id', parentId)
  }

  return new Promise((resolve, reject) => {
    const xhr = new XMLHttpRequest()
    xhr.open('POST', `${BASE}/api/${driveType}/files`)

    const token = localStorage.getItem('token')
    if (token) {
      xhr.setRequestHeader('Authorization', `Bearer ${token}`)
    }

    if (onProgress) {
      xhr.upload.onprogress = (event) => {
        if (event.lengthComputable) {
          onProgress(Math.round((event.loaded / event.total) * 100))
        }
      }
    }

    xhr.onload = () => {
      if (xhr.status >= 200 && xhr.status < 300) {
        try {
          resolve(JSON.parse(xhr.responseText || '{}'))
        } catch {
          resolve({})
        }
      } else {
        const err = new Error(`Failed: ${xhr.status}`)
        err.status = xhr.status
        reject(err)
      }
    }

    xhr.onerror = () => {
      reject(new Error('Network error'))
    }

    xhr.send(formData)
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

export function renameItem(driveType, id, name) {
  return request(`/api/${driveType}/files`, {
    method: 'PATCH',
    body: JSON.stringify({ id, name }),
  })
}

export function batchDeleteItems(driveType, ids) {
  return request(`/api/${driveType}/files/batch-delete`, {
    method: 'POST',
    body: JSON.stringify({ ids }),
  })
}

export function listPlaylists() {
  return request('/api/music/playlists')
}

export function createPlaylist(name) {
  return request('/api/music/playlists', {
    method: 'POST',
    body: JSON.stringify({ name }),
  })
}

export function renamePlaylist(id, name) {
  return request('/api/music/playlists', {
    method: 'PATCH',
    body: JSON.stringify({ id, name }),
  })
}

export function deletePlaylist(id) {
  const params = new URLSearchParams({ id })
  return request(`/api/music/playlists?${params.toString()}`, {
    method: 'DELETE',
  })
}

export function listPlaylistTracks(id) {
  const params = new URLSearchParams({ id })
  return request(`/api/music/playlists/tracks?${params.toString()}`)
}

export function addTracksToPlaylist(playlistId, fileIds) {
  return request('/api/music/playlists/tracks', {
    method: 'POST',
    body: JSON.stringify({
      playlist_id: playlistId,
      file_ids: fileIds,
    }),
  })
}

export function removeTracksFromPlaylist(playlistId, fileIds) {
  return request('/api/music/playlists/tracks/remove', {
    method: 'POST',
    body: JSON.stringify({
      playlist_id: playlistId,
      file_ids: fileIds,
    }),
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

export function getStreamUrl(driveType, id) {
  const params = new URLSearchParams({ id, inline: '1' })
  const token = localStorage.getItem('token')
  if (token) {
    params.set('token', token)
  }
  return `${BASE}/api/${driveType}/files/download?${params.toString()}`
}

export async function downloadFile(driveType, item, publicBaseUrl = '') {
  if (driveType === 'gallery' && item.file_path) {
    const r2Url = buildR2ImageUrl(publicBaseUrl, item.file_path, { original: true })
    if (r2Url) {
      const link = document.createElement('a')
      link.href = r2Url
      link.target = '_blank'
      link.rel = 'noopener'
      link.download = item.name || 'image'
      document.body.appendChild(link)
      link.click()
      link.remove()
      return
    }
  }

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
