/**
 * Client-side WebP thumbnail generator matching the gallery thumbnail spec:
 * - EXIF orientation normalized (`imageOrientation: 'from-image'` / Image decode)
 * - Alpha transparency preserved (RGBA canvas, no background fill)
 * - Proportional downscale to fit within 500x500 (never upscaled, never cropped)
 * - Encoded as WebP quality 0.72 (EXIF metadata stripped automatically by canvas)
 */

async function loadImageSource(file) {
  if (typeof createImageBitmap === 'function') {
    try {
      const bitmap = await createImageBitmap(file, { imageOrientation: 'from-image' })
      return {
        source: bitmap,
        width: bitmap.width,
        height: bitmap.height,
        cleanup: () => bitmap.close && bitmap.close(),
      }
    } catch {
      try {
        const bitmap = await createImageBitmap(file)
        return {
          source: bitmap,
          width: bitmap.width,
          height: bitmap.height,
          cleanup: () => bitmap.close && bitmap.close(),
        }
      } catch {
        // Fallback to HTMLImageElement below
      }
    }
  }

  const objectUrl = URL.createObjectURL(file)
  try {
    const img = await new Promise((resolve, reject) => {
      const el = new Image()
      el.onload = () => resolve(el)
      el.onerror = () => reject(new Error('Failed to decode image'))
      el.src = objectUrl
    })
    return {
      source: img,
      width: img.naturalWidth || img.width,
      height: img.naturalHeight || img.height,
      cleanup: () => URL.revokeObjectURL(objectUrl),
    }
  } catch (err) {
    URL.revokeObjectURL(objectUrl)
    throw err
  }
}

function stepDownscale(source, srcW, srcH, dstW, dstH) {
  let curSource = source
  let curW = srcW
  let curH = srcH
  let ownedCanvas = null

  // Halve dimensions iteratively for sharp downscaling on large photos
  while (curW * 0.5 >= dstW && curH * 0.5 >= dstH) {
    const nextW = Math.max(dstW, Math.round(curW * 0.5))
    const nextH = Math.max(dstH, Math.round(curH * 0.5))
    const stepCanvas = document.createElement('canvas')
    stepCanvas.width = nextW
    stepCanvas.height = nextH
    const stepCtx = stepCanvas.getContext('2d', { alpha: true })
    if (!stepCtx) break
    stepCtx.imageSmoothingEnabled = true
    stepCtx.imageSmoothingQuality = 'high'
    stepCtx.drawImage(curSource, 0, 0, nextW, nextH)

    if (ownedCanvas) {
      ownedCanvas.width = 0
      ownedCanvas.height = 0
    }
    ownedCanvas = stepCanvas
    curSource = stepCanvas
    curW = nextW
    curH = nextH
  }

  const outCanvas = document.createElement('canvas')
  outCanvas.width = dstW
  outCanvas.height = dstH
  const outCtx = outCanvas.getContext('2d', { alpha: true })
  if (!outCtx) {
    if (ownedCanvas) {
      ownedCanvas.width = 0
      ownedCanvas.height = 0
    }
    throw new Error('Canvas 2D context unavailable')
  }

  outCtx.imageSmoothingEnabled = true
  outCtx.imageSmoothingQuality = 'high'
  outCtx.drawImage(curSource, 0, 0, dstW, dstH)

  if (ownedCanvas) {
    ownedCanvas.width = 0
    ownedCanvas.height = 0
  }
  return outCanvas
}

export async function generateWebpThumbnail(file, { maxSize = 500, quality = 0.72 } = {}) {
  if (!file || (file.type && !file.type.startsWith('image/'))) {
    return null
  }
  // Keep vector SVGs as-is without raster thumbnailing
  if (file.type === 'image/svg+xml') {
    return null
  }

  const decoded = await loadImageSource(file)
  try {
    const srcW = decoded.width
    const srcH = decoded.height
    if (!srcW || !srcH) return null

    const longest = Math.max(srcW, srcH)
    const scale = longest > maxSize ? maxSize / longest : 1
    const dstW = Math.max(1, Math.round(srcW * scale))
    const dstH = Math.max(1, Math.round(srcH * scale))

    const canvas = stepDownscale(decoded.source, srcW, srcH, dstW, dstH)
    try {
      const blob = await new Promise((resolve) => {
        canvas.toBlob(resolve, 'image/webp', quality)
      })
      if (!blob || blob.size === 0 || blob.type !== 'image/webp') {
        return null
      }
      return blob
    } finally {
      canvas.width = 0
      canvas.height = 0
    }
  } finally {
    decoded.cleanup()
  }
}

function dataUrlToBlob(dataUrl, fallbackMime) {
  const parts = String(dataUrl || '').split(',')
  if (parts.length !== 2) return null
  const mimeMatch = parts[0].match(/:(.*?);/)
  const mime = (mimeMatch && mimeMatch[1]) || fallbackMime
  const binStr = atob(parts[1])
  const len = binStr.length
  const bytes = new Uint8Array(len)
  for (let i = 0; i < len; i += 1) {
    bytes[i] = binStr.charCodeAt(i)
  }
  return new Blob([bytes], { type: mime })
}

async function canvasToBlob(canvas, mime, quality) {
  if (typeof canvas.toBlob === 'function') {
    const blob = await new Promise((resolve) => {
      try {
        canvas.toBlob(resolve, mime, quality)
      } catch {
        resolve(null)
      }
    })
    if (blob && blob.size > 0) {
      return blob
    }
  }

  try {
    const dataUrl = canvas.toDataURL(mime, quality)
    const fallback = dataUrlToBlob(dataUrl, mime)
    if (fallback && fallback.size > 0) {
      return fallback
    }
  } catch (err) {
    console.error('canvasToBlob fallback error:', err)
  }
  return null
}

export async function cropImageAndThumbnail(
  imageElement,
  cropRect,
  outputMime = 'image/jpeg',
  { maxSize = 500, quality = 0.72 } = {}
) {
  const natW = imageElement.naturalWidth || imageElement.width
  const natH = imageElement.naturalHeight || imageElement.height
  if (!natW || !natH) {
    throw new Error('Image dimensions unavailable')
  }

  const rawW = cropRect.width != null ? cropRect.width : cropRect.w
  const rawH = cropRect.height != null ? cropRect.height : cropRect.h
  const sx = Math.max(0, Math.min(natW - 1, Math.round(cropRect.x || 0)))
  const sy = Math.max(0, Math.min(natH - 1, Math.round(cropRect.y || 0)))
  const sw = Math.max(1, Math.min(natW - sx, Math.round(rawW)))
  const sh = Math.max(1, Math.min(natH - sy, Math.round(rawH)))

  const cropCanvas = document.createElement('canvas')
  cropCanvas.width = sw
  cropCanvas.height = sh
  const cropCtx = cropCanvas.getContext('2d', { alpha: true })
  if (!cropCtx) {
    throw new Error('Canvas 2D context unavailable')
  }
  cropCtx.imageSmoothingEnabled = true
  cropCtx.imageSmoothingQuality = 'high'
  cropCtx.drawImage(imageElement, sx, sy, sw, sh, 0, 0, sw, sh)

  try {
    const safeMime =
      outputMime === 'image/png' || outputMime === 'image/webp'
        ? outputMime
        : 'image/jpeg'
    const imageBlob = await canvasToBlob(
      cropCanvas,
      safeMime,
      safeMime === 'image/png' ? undefined : 0.92
    )
    if (!imageBlob || imageBlob.size === 0) {
      throw new Error(`Failed to encode cropped image (${sw}x${sh}, ${safeMime})`)
    }

    const longest = Math.max(sw, sh)
    const scale = longest > maxSize ? maxSize / longest : 1
    const dstW = Math.max(1, Math.round(sw * scale))
    const dstH = Math.max(1, Math.round(sh * scale))

    const thumbCanvas = stepDownscale(cropCanvas, sw, sh, dstW, dstH)
    let thumbBlob = null
    try {
      const candidate = await canvasToBlob(thumbCanvas, 'image/webp', quality)
      if (candidate && candidate.size > 0 && candidate.type === 'image/webp') {
        thumbBlob = candidate
      }
    } finally {
      thumbCanvas.width = 0
      thumbCanvas.height = 0
    }

    return {
      imageBlob,
      imageMime: imageBlob.type || safeMime,
      thumbBlob,
    }
  } finally {
    cropCanvas.width = 0
    cropCanvas.height = 0
  }
}
