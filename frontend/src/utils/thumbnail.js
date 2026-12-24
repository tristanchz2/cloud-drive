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

  const sx = Math.max(0, Math.min(natW - 1, Math.round(cropRect.x)))
  const sy = Math.max(0, Math.min(natH - 1, Math.round(cropRect.y)))
  const sw = Math.max(1, Math.min(natW - sx, Math.round(cropRect.width)))
  const sh = Math.max(1, Math.min(natH - sy, Math.round(cropRect.height)))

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
    const imageBlob = await new Promise((resolve) => {
      cropCanvas.toBlob(resolve, safeMime, safeMime === 'image/png' ? undefined : 0.92)
    })
    if (!imageBlob || imageBlob.size === 0) {
      throw new Error('Failed to encode cropped image')
    }

    const longest = Math.max(sw, sh)
    const scale = longest > maxSize ? maxSize / longest : 1
    const dstW = Math.max(1, Math.round(sw * scale))
    const dstH = Math.max(1, Math.round(sh * scale))

    const thumbCanvas = stepDownscale(cropCanvas, sw, sh, dstW, dstH)
    let thumbBlob = null
    try {
      thumbBlob = await new Promise((resolve) => {
        thumbCanvas.toBlob(resolve, 'image/webp', quality)
      })
      if (!thumbBlob || thumbBlob.size === 0 || thumbBlob.type !== 'image/webp') {
        thumbBlob = null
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
