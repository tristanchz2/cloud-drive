<template>
  <div class="review-page">
    <header class="page-header">
      <h2>Gallery Review Queue ({{ items.length }})</h2>
      <div class="page-header__actions">
        <el-button size="small" :loading="loading" @click="loadItems">
          Refresh
        </el-button>
        <el-button size="small" @click="router.push({ name: 'drive_home' })">
          Back
        </el-button>
      </div>
    </header>

    <el-empty
      v-if="!loading && items.length === 0"
      description="No pending images to review"
    />

    <div v-else class="review-list">
      <div v-for="item in items" :key="item.id" class="review-card">
        <div class="review-card__meta">
          <el-input
            v-model="item.name"
            size="small"
            style="max-width: 340px"
            placeholder="Image name"
          />
          <span class="meta-text">
            {{ formatSize(item.size) }} · {{ item.file_path }}
          </span>
        </div>

        <div class="review-card__previews">
          <div class="preview-box">
            <div class="preview-label">Original</div>
            <img
              :src="getOriginalUrl(item)"
              :alt="item.name"
              class="preview-img"
            />
          </div>

          <div class="preview-box">
            <div class="preview-label">
              Thumbnail ({{ item.has_thumbnail ? 'R2' : 'CF Transform' }})
            </div>
            <img
              :src="getThumbUrl(item)"
              :alt="item.name"
              class="preview-img preview-img--thumb"
            />
          </div>
        </div>

        <div class="review-card__actions">
          <el-button
            type="success"
            size="small"
            :loading="busyId === item.id"
            @click="handleApprove(item)"
          >
            Approve
          </el-button>
          <el-button
            type="primary"
            size="small"
            :disabled="busyId === item.id"
            @click="openCropper(item)"
          >
            Crop
          </el-button>
          <el-button
            type="danger"
            size="small"
            :loading="busyId === item.id"
            @click="handleReject(item)"
          >
            Reject &amp; Delete
          </el-button>
        </div>
      </div>
    </div>

    <!-- Client-side interactive cropper dialog -->
    <el-dialog
      v-model="cropDialogVisible"
      title="Manual Crop (Client-Side)"
      width="720px"
      destroy-on-close
      @closed="cleanupCropBlob"
    >
      <div v-if="cropItem" class="cropper-body">
        <div class="cropper-toolbar">
          <span class="meta-text">
            Crop: {{ Math.round(cropBox.w) }} × {{ Math.round(cropBox.h) }} px
          </span>
          <el-button size="small" @click="resetCropBox">Reset</el-button>
        </div>

        <div
          v-if="cropLoadingImage"
          class="meta-text"
          style="padding: 24px 0; text-align: center"
        >
          Loading image for cropping...
        </div>

        <div
          v-else-if="cropBlobUrl"
          ref="stageRef"
          class="crop-stage"
          @mousedown="startDrag"
        >
          <img
            ref="cropImgRef"
            :src="cropBlobUrl"
            class="crop-stage__img"
            draggable="false"
            @load="onCropImgLoad"
          />
          <div
            v-if="displaySize.w > 0"
            class="crop-rect"
            :style="cropRectStyle"
            @mousedown.stop="startMove"
          >
            <span class="crop-handle crop-handle--nw" @mousedown.stop="startResize('nw', $event)" />
            <span class="crop-handle crop-handle--ne" @mousedown.stop="startResize('ne', $event)" />
            <span class="crop-handle crop-handle--sw" @mousedown.stop="startResize('sw', $event)" />
            <span class="crop-handle crop-handle--se" @mousedown.stop="startResize('se', $event)" />
          </div>
        </div>
      </div>

      <template #footer>
        <el-button @click="cropDialogVisible = false">Cancel</el-button>
        <el-button
          type="primary"
          :loading="cropping"
          @click="saveCrop(false)"
        >
          Save Crop
        </el-button>
        <el-button
          type="success"
          :loading="cropping"
          @click="saveCrop(true)"
        >
          Save Crop &amp; Approve
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted, onBeforeUnmount } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  listPendingReviews,
  presignReviewReplace,
  updateReviewCrop,
  approveReview,
  rejectReview,
  putFileToR2,
  buildR2ImageUrl,
} from '@/api'
import { cropImageAndThumbnail } from '@/utils/thumbnail'

const router = useRouter()
const items = ref([])
const publicBaseUrl = ref('')
const loading = ref(false)
const busyId = ref('')
const cacheBusterMap = reactive({})

// Cropper state
const cropDialogVisible = ref(false)
const cropItem = ref(null)
const cropImgRef = ref(null)
const stageRef = ref(null)
const cropping = ref(false)
const cropLoadingImage = ref(false)
const cropBlobUrl = ref('')

const naturalSize = reactive({ w: 0, h: 0 })
const displaySize = reactive({ w: 0, h: 0 })
// cropBox is in natural image pixels
const cropBox = reactive({ x: 0, y: 0, w: 0, h: 0 })

let dragState = null

function withCacheBuster(url, id) {
  const v = cacheBusterMap[id]
  if (!url || !v) return url
  return `${url}${url.includes('?') ? '&' : '?'}v=${v}`
}

function getOriginalUrl(item) {
  return withCacheBuster(
    buildR2ImageUrl(publicBaseUrl.value, item.file_path, { original: true }),
    item.id
  )
}

function getThumbUrl(item) {
  if (item.has_thumbnail) {
    return withCacheBuster(
      buildR2ImageUrl(publicBaseUrl.value, item.file_path, { thumbnail: true }),
      item.id
    )
  }
  return withCacheBuster(
    buildR2ImageUrl(publicBaseUrl.value, item.file_path, { width: 500, quality: 72 }),
    item.id
  )
}

function formatSize(bytes) {
  if (!bytes) return '0 B'
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / (1024 * 1024)).toFixed(2)} MB`
}

async function loadItems() {
  loading.value = true
  try {
    const res = await listPendingReviews()
    items.value = res.data?.items || []
    publicBaseUrl.value = res.data?.public_base_url || ''
  } catch (err) {
    ElMessage.error(err.message || 'Failed to load review queue')
  } finally {
    loading.value = false
  }
}

async function handleApprove(item) {
  busyId.value = item.id
  try {
    await approveReview(item.id, { name: item.name })
    items.value = items.value.filter((x) => x.id !== item.id)
    ElMessage.success('Approved and published to gallery')
  } catch (err) {
    ElMessage.error(err.message || 'Approve failed')
  } finally {
    busyId.value = ''
  }
}

async function handleReject(item) {
  try {
    await ElMessageBox.confirm(
      `Reject and delete "${item.name}" from R2?`,
      'Confirm Reject',
      { type: 'warning' }
    )
  } catch {
    return
  }

  busyId.value = item.id
  try {
    await rejectReview(item.id)
    items.value = items.value.filter((x) => x.id !== item.id)
    ElMessage.success('Rejected and deleted from R2')
  } catch (err) {
    ElMessage.error(err.message || 'Reject failed')
  } finally {
    busyId.value = ''
  }
}

function cleanupCropBlob() {
  if (cropBlobUrl.value) {
    URL.revokeObjectURL(cropBlobUrl.value)
    cropBlobUrl.value = ''
  }
}

async function openCropper(item) {
  cleanupCropBlob()
  cropItem.value = item
  naturalSize.w = 0
  naturalSize.h = 0
  displaySize.w = 0
  displaySize.h = 0
  cropLoadingImage.value = true
  cropDialogVisible.value = true

  try {
    const resp = await fetch(getOriginalUrl(item), { mode: 'cors', cache: 'no-store' })
    if (!resp.ok) {
      throw new Error(`Failed to fetch image (${resp.status})`)
    }
    const blob = await resp.blob()
    cropBlobUrl.value = URL.createObjectURL(blob)
  } catch (err) {
    console.error('openCropper fetch error:', err)
    ElMessage.error(err.message || 'Failed to load image (check R2 CORS GET policy)')
    cropDialogVisible.value = false
  } finally {
    cropLoadingImage.value = false
  }
}

function onCropImgLoad() {
  const img = cropImgRef.value
  if (!img) return
  naturalSize.w = img.naturalWidth
  naturalSize.h = img.naturalHeight
  displaySize.w = img.clientWidth
  displaySize.h = img.clientHeight
  resetCropBox()
}

function resetCropBox() {
  cropBox.x = 0
  cropBox.y = 0
  cropBox.w = naturalSize.w
  cropBox.h = naturalSize.h
}

const cropRectStyle = computed(() => {
  if (!naturalSize.w || !displaySize.w) return {}
  const sx = displaySize.w / naturalSize.w
  const sy = displaySize.h / naturalSize.h
  return {
    left: `${cropBox.x * sx}px`,
    top: `${cropBox.y * sy}px`,
    width: `${cropBox.w * sx}px`,
    height: `${cropBox.h * sy}px`,
  }
})

function clientToNatural(e) {
  const img = cropImgRef.value
  const rect = img.getBoundingClientRect()
  const rx = Math.max(0, Math.min(rect.width, e.clientX - rect.left))
  const ry = Math.max(0, Math.min(rect.height, e.clientY - rect.top))
  return {
    x: (rx / rect.width) * naturalSize.w,
    y: (ry / rect.height) * naturalSize.h,
  }
}

function startDrag(e) {
  if (!cropImgRef.value || !naturalSize.w) return
  const pt = clientToNatural(e)
  dragState = { mode: 'draw', startX: pt.x, startY: pt.y }
}

function startMove(e) {
  if (!cropImgRef.value || !naturalSize.w) return
  const pt = clientToNatural(e)
  dragState = {
    mode: 'move',
    startX: pt.x,
    startY: pt.y,
    orig: { ...cropBox },
  }
}

function startResize(handle, e) {
  if (!cropImgRef.value || !naturalSize.w) return
  const pt = clientToNatural(e)
  dragState = {
    mode: 'resize',
    handle,
    startX: pt.x,
    startY: pt.y,
    orig: { ...cropBox },
  }
}

function onWindowMouseMove(e) {
  if (!dragState || !cropImgRef.value) return
  const pt = clientToNatural(e)
  const minSize = 20

  if (dragState.mode === 'draw') {
    const x1 = Math.min(dragState.startX, pt.x)
    const y1 = Math.min(dragState.startY, pt.y)
    const x2 = Math.max(dragState.startX, pt.x)
    const y2 = Math.max(dragState.startY, pt.y)
    cropBox.x = x1
    cropBox.y = y1
    cropBox.w = Math.max(minSize, x2 - x1)
    cropBox.h = Math.max(minSize, y2 - y1)
    return
  }

  if (dragState.mode === 'move') {
    const dx = pt.x - dragState.startX
    const dy = pt.y - dragState.startY
    cropBox.x = Math.max(0, Math.min(naturalSize.w - dragState.orig.w, dragState.orig.x + dx))
    cropBox.y = Math.max(0, Math.min(naturalSize.h - dragState.orig.h, dragState.orig.y + dy))
    return
  }

  if (dragState.mode === 'resize') {
    let { x, y, w, h } = dragState.orig
    const dx = pt.x - dragState.startX
    const dy = pt.y - dragState.startY
    if (dragState.handle.includes('e')) {
      w = Math.max(minSize, Math.min(naturalSize.w - x, w + dx))
    }
    if (dragState.handle.includes('s')) {
      h = Math.max(minSize, Math.min(naturalSize.h - y, h + dy))
    }
    if (dragState.handle.includes('w')) {
      const nx = Math.max(0, Math.min(x + w - minSize, x + dx))
      w = w + (x - nx)
      x = nx
    }
    if (dragState.handle.includes('n')) {
      const ny = Math.max(0, Math.min(y + h - minSize, y + dy))
      h = h + (y - ny)
      y = ny
    }
    cropBox.x = x
    cropBox.y = y
    cropBox.w = w
    cropBox.h = h
  }
}

function onWindowMouseUp() {
  dragState = null
}

function inferMimeFromPath(filePath) {
  const lower = String(filePath || '').toLowerCase()
  if (lower.endsWith('.png')) return 'image/png'
  if (lower.endsWith('.webp')) return 'image/webp'
  return 'image/jpeg'
}

async function saveCrop(andApprove) {
  if (!cropItem.value || !cropImgRef.value) return
  cropping.value = true
  try {
    const targetItem = cropItem.value
    const outMime = inferMimeFromPath(targetItem.file_path)
    const { imageBlob, imageMime, thumbBlob } = await cropImageAndThumbnail(
      cropImgRef.value,
      { x: cropBox.x, y: cropBox.y, width: cropBox.w, height: cropBox.h },
      outMime
    )

    const sigRes = await presignReviewReplace(targetItem.id, imageMime, Boolean(thumbBlob))
    const sig = sigRes.data

    await putFileToR2(sig.upload_url, imageBlob, null, { contentType: imageMime })

    let hasThumb = false
    if (thumbBlob && sig.thumbnail_upload_url) {
      await putFileToR2(sig.thumbnail_upload_url, thumbBlob, null, {
        contentType: 'image/webp',
        cacheControl: 'public, max-age=31536000, immutable',
      })
      hasThumb = true
    }

    await updateReviewCrop(targetItem.id, {
      filePath: sig.file_path,
      size: imageBlob.size,
      thumbnailPath: sig.thumbnail_path || '',
      hasThumbnail: hasThumb,
    })
    targetItem.file_path = sig.file_path
    targetItem.size = imageBlob.size
    targetItem.has_thumbnail = hasThumb
    if (sig.thumbnail_path) targetItem.thumbnail_path = sig.thumbnail_path

    if (andApprove) {
      await approveReview(targetItem.id, {
        name: targetItem.name,
        size: imageBlob.size,
        hasThumbnail: hasThumb,
      })
      items.value = items.value.filter((x) => x.id !== targetItem.id)
      ElMessage.success('Cropped, uploaded, and approved')
    } else {
      cacheBusterMap[targetItem.id] = Date.now()
      ElMessage.success('Crop saved to R2')
    }

    cropDialogVisible.value = false
  } catch (err) {
    console.error('saveCrop error:', err)
    ElMessage.error(err.message || 'Crop upload failed')
  } finally {
    cropping.value = false
  }
}

onMounted(() => {
  loadItems()
  window.addEventListener('mousemove', onWindowMouseMove)
  window.addEventListener('mouseup', onWindowMouseUp)
})

onBeforeUnmount(() => {
  cleanupCropBlob()
  window.removeEventListener('mousemove', onWindowMouseMove)
  window.removeEventListener('mouseup', onWindowMouseUp)
})
</script>

<style scoped>
.review-page {
  max-width: 1000px;
  margin: 0 auto;
  padding: 24px;
}

.page-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 20px;
}

.page-header__actions {
  display: flex;
  gap: 8px;
}

.review-list {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.review-card {
  border: 1px solid #e4e7ed;
  border-radius: 8px;
  padding: 16px;
  background: #fff;
}

.review-card__meta {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 12px;
  margin-bottom: 12px;
}

.meta-text {
  font-size: 12px;
  color: #606266;
}

.review-card__previews {
  display: flex;
  flex-wrap: wrap;
  gap: 16px;
  margin-bottom: 12px;
}

.preview-box {
  flex: 1 1 280px;
  border: 1px solid #ebeef5;
  border-radius: 6px;
  padding: 8px;
  background: #fafafa;
}

.preview-label {
  font-size: 12px;
  color: #909399;
  margin-bottom: 6px;
}

.preview-img {
  display: block;
  max-width: 100%;
  max-height: 280px;
  object-fit: contain;
}

.preview-img--thumb {
  max-height: 220px;
}

.review-card__actions {
  display: flex;
  gap: 8px;
}

.cropper-toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
}

.crop-stage {
  position: relative;
  display: inline-block;
  user-select: none;
  max-width: 100%;
  background: #111;
}

.crop-stage__img {
  display: block;
  max-width: 670px;
  max-height: 60vh;
}

.crop-rect {
  position: absolute;
  border: 2px solid #409eff;
  box-shadow: 0 0 0 9999px rgba(0, 0, 0, 0.45);
  cursor: move;
  box-sizing: border-box;
}

.crop-handle {
  position: absolute;
  width: 10px;
  height: 10px;
  background: #fff;
  border: 1px solid #409eff;
}

.crop-handle--nw { top: -5px; left: -5px; cursor: nwse-resize; }
.crop-handle--ne { top: -5px; right: -5px; cursor: nesw-resize; }
.crop-handle--sw { bottom: -5px; left: -5px; cursor: nesw-resize; }
.crop-handle--se { bottom: -5px; right: -5px; cursor: nwse-resize; }
</style>
