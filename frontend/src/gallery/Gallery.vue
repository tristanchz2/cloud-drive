<template>
  <div class="gallery-app">
    <!-- Decorative pastel circles matching Home.vue -->
    <div class="deco-circle deco-circle--blue"></div>
    <div class="deco-circle deco-circle--pink"></div>

    <!-- Header -->
    <header class="gallery-header animate__animated animate__fadeIn">
      <div class="gallery-header__inner">
        <div class="brand" @click="goHome">
          <span class="brand__mark" aria-hidden="true">✦</span>
          <div class="brand__text">
            <div class="brand__title-row">
              <span class="brand__main">Nana</span>
              <span class="brand__divider">/</span>
              <span class="brand__sub">Gallery</span>
            </div>
          </div>
          <span class="brand__badge">NANNA ARCHIVE</span>
        </div>

        <div class="gallery-header__right">
          <span v-if="!loading" class="photo-count">
            <span class="photo-count__dot"></span>
            {{ displayCount }} {{ displayCount === 1 ? 'photo' : 'photos' }}
          </span>
          <el-button round size="small" class="home-btn" @click="goHome">
            ← Home
          </el-button>
        </div>
      </div>
      <div class="gallery-header__accent-line"></div>
    </header>

    <!-- Main Gallery -->
    <main class="gallery-main">
      <div v-if="loading" class="gallery-state">
        <div class="gallery-state__spinner"></div>
        <p>Loading gallery...</p>
      </div>

      <div v-else-if="images.length === 0" class="gallery-state">
        <div class="gallery-state__icon">🌸</div>
        <h3>No images yet</h3>
        <p>Photos uploaded to the gallery drive will appear here.</p>
      </div>

      <!-- Area-balanced proportional flow: starts top-left, never crops, independent heights -->
      <template v-else>
        <div class="gallery-flow animate__animated animate__fadeIn">
          <div
            v-for="(img, index) in images"
            :key="img.id"
            class="gallery-card"
            :style="getCardStyle(img.id)"
            @click="openPreview(index)"
          >
            <img
              class="gallery-card__img"
              :class="{ 'gallery-card__img--loaded': loadedMap[img.id] }"
              :src="getThumbUrl(img)"
              :alt="img.name"
              loading="lazy"
              @load="onImageLoad($event, img.id)"
              @error="onThumbError(img)"
            />
            <div class="gallery-card__overlay">
              <span class="gallery-card__title" :title="img.name">
                {{ formatTitle(img.name) }}
              </span>
            </div>
          </div>
        </div>

        <div v-if="hasMore" ref="loadMoreSentinel" class="gallery-load-more">
          <div v-if="loadingMore" class="gallery-load-more__loading">
            <span class="gallery-load-more__spinner"></span>
            <span>Loading more photos...</span>
          </div>
          <el-button v-else round size="small" class="home-btn" @click="loadMore">
            Load more ({{ images.length }} / {{ totalCount }})
          </el-button>
        </div>
      </template>
    </main>

    <!-- Footer matching Home.vue -->
    <footer class="disclaimer">
      <p>
        All images are sourced from the internet for non-commercial, personal use only.
      </p>
      <p>
        For removal requests, please contact
        <a href="mailto:tristanchen22@outlook.com">tristanchen22@outlook.com</a>
        <span class="disclaimer__sep">·</span>
        QQ: <span class="disclaimer__qq">1604528011</span>
      </p>
    </footer>

    <!-- Fullscreen Lightbox Preview (full uncropped image) -->
    <div
      v-if="activeImage"
      class="lightbox"
      @click.self="closePreview"
    >
      <div class="lightbox__topbar">
        <span class="lightbox__name">{{ activeImage.name }}</span>
        <div class="lightbox__actions">
          <a
            class="lightbox__btn"
            :href="getOriginalUrl(activeImage)"
            :download="activeImage.name"
            target="_blank"
            rel="noopener"
          >
            Download
          </a>
          <button class="lightbox__btn" type="button" @click="closePreview">
            Close ✕
          </button>
        </div>
      </div>

      <button
        v-if="images.length > 1"
        class="lightbox__nav lightbox__nav--prev"
        type="button"
        aria-label="Previous image"
        @click.stop="prevPreview"
      >
        ‹
      </button>

      <div class="lightbox__stage" @click.self="closePreview">
        <img
          class="lightbox__img"
          :src="getLightboxUrl(activeImage)"
          :alt="activeImage.name"
          @error="onLightboxError(activeImage)"
        />
      </div>

      <button
        v-if="images.length > 1"
        class="lightbox__nav lightbox__nav--next"
        type="button"
        aria-label="Next image"
        @click.stop="nextPreview"
      >
        ›
      </button>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, computed, nextTick, onMounted, onBeforeUnmount } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { listFiles, buildR2ImageUrl } from '@/api'

const IMAGE_EXT_RE = /\.(jpe?g|png|gif|webp|avif|svg|bmp)$/i
const DEFAULT_RATIO = 1.35
const PAGE_SIZE = 24

const router = useRouter()
const rawFiles = ref([])
const totalCount = ref(0)
const publicBaseUrl = ref('')
const loading = ref(true)
const loadingMore = ref(false)
const loadMoreSentinel = ref(null)
let observer = null
const ratios = reactive({})
const loadedMap = reactive({})
const failedMap = reactive({})
const rawUrlFallbackMap = reactive({})
const lightboxRawFallbackMap = reactive({})
const viewportWidth = ref(typeof window !== 'undefined' ? window.innerWidth : 1280)
const previewIndex = ref(-1)

const images = computed(() =>
  rawFiles.value.filter(
    (item) =>
      item.type === 'file' &&
      Boolean(item.file_path) &&
      IMAGE_EXT_RE.test(item.file_path || item.name || '') &&
      !failedMap[item.id]
  )
)

const hasMore = computed(() => rawFiles.value.length < totalCount.value)
const displayCount = computed(() => totalCount.value || images.value.length)

const activeImage = computed(() => {
  if (previewIndex.value < 0 || previewIndex.value >= images.value.length) {
    return null
  }
  return images.value[previewIndex.value]
})

function getSizeLimits() {
  const vw = viewportWidth.value
  if (vw <= 600) {
    return {
      targetArea: 42000,
      maxW: Math.max(220, vw - 32),
      maxH: 270,
    }
  }
  if (vw <= 960) {
    return {
      targetArea: 68000,
      maxW: 375,
      maxH: 310,
    }
  }
  return {
    targetArea: 92000,
    maxW: 430,
    maxH: 350,
  }
}

/**
 * Scales ("zooms") every image proportionally—without ever cropping—so that:
 * 1. Vertical and horizontal images share roughly equal visual pixel area (~68,000 px² on desktop)
 * 2. Neither width nor height exceeds maxW / maxH
 */
function getCardStyle(id) {
  const r = ratios[id] || DEFAULT_RATIO
  const { targetArea, maxW, maxH } = getSizeLimits()

  let w = Math.sqrt(targetArea * r)
  let h = Math.sqrt(targetArea / r)

  if (h > maxH) {
    h = maxH
    w = h * r
  }
  if (w > maxW) {
    w = maxW
    h = w / r
  }

  return {
    width: `${Math.round(w)}px`,
    height: `${Math.round(h)}px`,
  }
}

function handleResize() {
  if (typeof window !== 'undefined') {
    viewportWidth.value = window.innerWidth
  }
}

function getThumbUrl(img) {
  if (rawUrlFallbackMap[img.id]) {
    return buildR2ImageUrl(publicBaseUrl.value, img.file_path, { original: true })
  }
  // If pre-generated thumbnail exists in R2 (thumbnail=1), load it directly without CF transform
  if (img.thumbnail) {
    return buildR2ImageUrl(publicBaseUrl.value, img.file_path, { thumbnail: true })
  }
  // Otherwise use Cloudflare edge real-time thumbnail transformation
  return buildR2ImageUrl(publicBaseUrl.value, img.file_path, {
    width: 560,
    quality: 78,
  })
}

function getLightboxUrl(img) {
  if (!img) return ''
  if (lightboxRawFallbackMap[img.id] || rawUrlFallbackMap[img.id]) {
    return buildR2ImageUrl(publicBaseUrl.value, img.file_path, { original: true })
  }
  // Cloudflare edge 1920px preview transformation
  return buildR2ImageUrl(publicBaseUrl.value, img.file_path, {
    width: 1920,
    quality: 85,
  })
}

function getOriginalUrl(img) {
  if (!img) return ''
  return buildR2ImageUrl(publicBaseUrl.value, img.file_path, { original: true })
}

function onImageLoad(event, id) {
  const el = event.target
  if (el && el.naturalWidth > 0 && el.naturalHeight > 0) {
    ratios[id] = el.naturalWidth / el.naturalHeight
  }
  loadedMap[id] = true
}

function onThumbError(img) {
  // If Cloudflare Image Transformations (/cdn-cgi/image/) isn't enabled on the domain yet,
  // fall back once to the direct R2 object URL before marking the image failed.
  if (!rawUrlFallbackMap[img.id]) {
    rawUrlFallbackMap[img.id] = true
    return
  }
  failedMap[img.id] = true
}

function onLightboxError(img) {
  if (img && !lightboxRawFallbackMap[img.id]) {
    lightboxRawFallbackMap[img.id] = true
  }
}

function formatTitle(name) {
  if (!name) return ''
  return name.replace(/\.[^.]+$/, '')
}

function appendFiles(items) {
  const seen = new Set(rawFiles.value.map((f) => f.id))
  const next = items.filter((f) => f && !seen.has(f.id))
  if (next.length > 0) {
    rawFiles.value = [...rawFiles.value, ...next]
  }
}

function setupObserver() {
  if (observer) {
    observer.disconnect()
    observer = null
  }
  if (typeof IntersectionObserver === 'undefined' || !loadMoreSentinel.value || !hasMore.value) {
    return
  }
  observer = new IntersectionObserver(
    (entries) => {
      if (entries.some((entry) => entry.isIntersecting)) {
        loadMore()
      }
    },
    { rootMargin: '400px 0px' }
  )
  observer.observe(loadMoreSentinel.value)
}

async function loadGallery() {
  loading.value = true
  try {
    const res = await listFiles('gallery', { limit: PAGE_SIZE, offset: 0 })
    if (res.data && res.data.public_base_url) {
      publicBaseUrl.value = res.data.public_base_url
    }
    const files = (res.data && res.data.files) || []
    rawFiles.value = files
    totalCount.value = (res.data && typeof res.data.total === 'number') ? res.data.total : files.length
  } catch (err) {
    ElMessage.error(`Failed to load gallery: ${err.message}`)
  } finally {
    loading.value = false
    await nextTick()
    setupObserver()
  }
}

async function loadMore() {
  if (loading.value || loadingMore.value || !hasMore.value) return
  loadingMore.value = true
  try {
    const res = await listFiles('gallery', {
      limit: PAGE_SIZE,
      offset: rawFiles.value.length,
    })
    if (res.data && res.data.public_base_url) {
      publicBaseUrl.value = res.data.public_base_url
    }
    const files = (res.data && res.data.files) || []
    if (res.data && typeof res.data.total === 'number') {
      totalCount.value = res.data.total
    }
    if (files.length === 0) {
      totalCount.value = rawFiles.value.length
      return
    }
    appendFiles(files)
  } catch (err) {
    ElMessage.error(`Failed to load more photos: ${err.message}`)
  } finally {
    loadingMore.value = false
    await nextTick()
    setupObserver()
  }
}

function goHome() {
  router.push({ name: 'home' })
}

function openPreview(index) {
  previewIndex.value = index
}

function closePreview() {
  previewIndex.value = -1
}

function prevPreview() {
  if (images.value.length === 0) return
  previewIndex.value =
    previewIndex.value <= 0 ? images.value.length - 1 : previewIndex.value - 1
}

function nextPreview() {
  if (images.value.length === 0) return
  previewIndex.value = (previewIndex.value + 1) % images.value.length
}

function handleKeydown(event) {
  if (!activeImage.value) return
  if (event.key === 'Escape') {
    closePreview()
  } else if (event.key === 'ArrowLeft') {
    prevPreview()
  } else if (event.key === 'ArrowRight') {
    nextPreview()
  }
}

onMounted(() => {
  loadGallery()
  window.addEventListener('resize', handleResize)
  window.addEventListener('keydown', handleKeydown)
})

onBeforeUnmount(() => {
  if (observer) {
    observer.disconnect()
    observer = null
  }
  window.removeEventListener('resize', handleResize)
  window.removeEventListener('keydown', handleKeydown)
})
</script>

<style lang="scss" scoped>
$blue: #7ec8e3;
$blue-dark: #52a7c9;
$lavender: #b39ddb;
$pink: #ffb6d9;
$pink-dark: #ff7eb9;
$text: #4a3f5c;
$muted: #8b7a9e;

.gallery-app {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  position: relative;
  overflow-x: hidden;
  font-family: 'Plus Jakarta Sans', 'Segoe UI', 'PingFang SC', 'Microsoft YaHei', sans-serif;
}

// Decorative circles matching Home.vue
.deco-circle {
  position: fixed;
  border-radius: 50%;
  filter: blur(80px);
  opacity: 0.35;
  z-index: 0;
  pointer-events: none;

  &--blue {
    width: 420px;
    height: 420px;
    background: $blue;
    top: -120px;
    left: -120px;
  }

  &--pink {
    width: 380px;
    height: 380px;
    background: $pink;
    bottom: -100px;
    right: -100px;
  }
}

// Sticky glassmorphic header
.gallery-header {
  position: sticky;
  top: 0;
  z-index: 10;
  background: rgba(254, 246, 251, 0.84);
  backdrop-filter: blur(16px);

  &__inner {
    max-width: 1400px;
    margin: 0 auto;
    padding: 13px 24px;
    display: flex;
    align-items: center;
    justify-content: space-between;
  }

  &__right {
    display: flex;
    align-items: center;
  }

  &__accent-line {
    height: 1.5px;
    width: 100%;
    background: linear-gradient(
      90deg,
      rgba(82, 167, 201, 0.15) 0%,
      rgba(82, 167, 201, 0.55) 30%,
      rgba(255, 126, 185, 0.55) 70%,
      rgba(255, 126, 185, 0.15) 100%
    );
  }
}

.brand {
  display: inline-flex;
  align-items: center;
  cursor: pointer;
  user-select: none;
  transition: opacity 0.2s ease;

  &:hover {
    opacity: 0.88;
  }

  &__mark {
    width: 32px;
    height: 32px;
    margin-right: 11px;
    border-radius: 10px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    font-size: 14px;
    color: #fff;
    background: linear-gradient(135deg, $blue-dark 0%, $lavender 50%, $pink-dark 100%);
    box-shadow: 0 4px 12px rgba(255, 126, 185, 0.28);
  }

  &__title-row {
    display: flex;
    align-items: baseline;
  }

  &__main {
    font-size: 26px;
    font-weight: 800;
    letter-spacing: -0.4px;
    background: linear-gradient(125deg, $blue-dark 0%, $lavender 48%, $pink-dark 100%);
    -webkit-background-clip: text;
    -webkit-text-fill-color: transparent;
    background-clip: text;
  }

  &__divider {
    margin: 0 7px;
    font-size: 16px;
    font-weight: 400;
    color: rgba(139, 122, 158, 0.45);
  }

  &__sub {
    font-family: 'Playfair Display', Georgia, 'Times New Roman', serif;
    font-style: italic;
    font-size: 21px;
    font-weight: 600;
    letter-spacing: 0.8px;
    background: linear-gradient(90deg, $blue-dark 0%, $pink-dark 100%);
    -webkit-background-clip: text;
    -webkit-text-fill-color: transparent;
    background-clip: text;
  }

  &__badge {
    margin-left: 14px;
    padding: 4px 10px;
    font-size: 10px;
    font-weight: 700;
    letter-spacing: 1.8px;
    color: #6a5a82;
    background: rgba(255, 255, 255, 0.82);
    border: 1px solid rgba(196, 178, 226, 0.45);
    border-radius: 999px;
  }
}

.photo-count {
  display: inline-flex;
  align-items: center;
  margin-right: 12px;
  padding: 5px 13px;
  font-size: 12px;
  font-weight: 600;
  color: $text;
  background: rgba(255, 255, 255, 0.8);
  border: 1px solid rgba(179, 157, 219, 0.38);
  border-radius: 999px;

  &__dot {
    width: 6px;
    height: 6px;
    border-radius: 50%;
    margin-right: 7px;
    background: linear-gradient(135deg, $blue-dark, $pink-dark);
  }
}

.home-btn {
  font-weight: 600 !important;
  border-color: rgba(179, 157, 219, 0.45) !important;
  color: $text !important;
  background: rgba(255, 255, 255, 0.88) !important;
  transition: all 0.2s ease !important;

  &:hover {
    border-color: $pink-dark !important;
    color: $pink-dark !important;
    transform: translateY(-1px);
  }
}

// Main content
.gallery-main {
  flex: 1;
  position: relative;
  z-index: 1;
  width: 100%;
  max-width: 1400px;
  margin: 0 auto;
  padding: 24px 20px 40px;
}

.gallery-state {
  min-height: 48vh;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  text-align: center;
  color: $muted;

  &__spinner {
    width: 36px;
    height: 36px;
    margin-bottom: 14px;
    border-radius: 50%;
    border: 3px solid rgba(255, 182, 217, 0.35);
    border-top-color: $pink-dark;
    animation: spin 0.8s linear infinite;
  }

  &__icon {
    font-size: 44px;
    margin-bottom: 12px;
  }

  h3 {
    font-size: 20px;
    color: $text;
    margin-bottom: 6px;
  }

  p {
    font-size: 14px;
  }
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}

// Left-aligned wrapping flow where each card keeps its own exact w × h (no flex-grow, no row stretching)
.gallery-flow {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-start;
  margin: -7px;
}

.gallery-card {
  position: relative;
  flex: 0 0 auto;
  margin: 7px;
  border-radius: 12px;
  overflow: hidden;
  background: rgba(255, 255, 255, 0.72);
  box-shadow: 0 4px 14px rgba(74, 63, 92, 0.06);
  cursor: pointer;
  transition: transform 0.25s ease, box-shadow 0.25s ease;

  &:hover {
    transform: translateY(-3px);
    box-shadow: 0 12px 26px rgba(255, 142, 199, 0.22);

    .gallery-card__img {
      transform: scale(1.025);
    }

    .gallery-card__overlay {
      opacity: 1;
    }
  }

  &__img {
    display: block;
    width: 100%;
    height: 100%;
    opacity: 0;
    transition: opacity 0.3s ease, transform 0.35s ease;

    &--loaded {
      opacity: 1;
    }
  }

  &__overlay {
    position: absolute;
    left: 0;
    right: 0;
    bottom: 0;
    padding: 22px 12px 10px;
    background: linear-gradient(to top, rgba(42, 33, 56, 0.62), rgba(42, 33, 56, 0));
    opacity: 0;
    transition: opacity 0.22s ease;
    pointer-events: none;
  }

  &__title {
    display: block;
    font-size: 12px;
    color: #fff;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
}

// Bottom disclaimer matching Home.vue
.disclaimer {
  position: relative;
  z-index: 1;
  text-align: center;
  padding: 20px 24px 28px;
  font-size: 12px;
  line-height: 1.8;
  color: $muted;

  a {
    color: $blue-dark;
    text-decoration: none;
    font-weight: 600;

    &:hover {
      text-decoration: underline;
    }
  }

  &__sep {
    margin: 0 8px;
    opacity: 0.6;
  }

  &__qq {
    color: $text;
    font-weight: 600;
  }
}

// Fullscreen lightbox preview
.lightbox {
  position: fixed;
  top: 0;
  right: 0;
  bottom: 0;
  left: 0;
  z-index: 100;
  background: rgba(24, 18, 34, 0.88);
  backdrop-filter: blur(8px);
  display: flex;
  flex-direction: column;

  &__topbar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 14px 20px;
    color: #fff;
  }

  &__name {
    font-size: 14px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    margin-right: 16px;
  }

  &__actions {
    display: flex;
    align-items: center;
    flex-shrink: 0;
  }

  &__btn {
    margin-left: 10px;
    padding: 6px 14px;
    font-size: 13px;
    color: #fff;
    background: rgba(255, 255, 255, 0.14);
    border: 1px solid rgba(255, 255, 255, 0.25);
    border-radius: 999px;
    text-decoration: none;
    cursor: pointer;
    transition: background 0.2s ease;

    &:hover {
      background: rgba(255, 255, 255, 0.26);
    }
  }

  &__stage {
    flex: 1;
    min-height: 0;
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 12px 56px 28px;
  }

  &__img {
    max-width: 100%;
    max-height: 100%;
    object-fit: contain;
    border-radius: 8px;
    box-shadow: 0 16px 48px rgba(0, 0, 0, 0.45);
  }

  &__nav {
    position: fixed;
    top: 50%;
    transform: translateY(-50%);
    width: 44px;
    height: 44px;
    border-radius: 50%;
    border: 1px solid rgba(255, 255, 255, 0.25);
    background: rgba(255, 255, 255, 0.14);
    color: #fff;
    font-size: 28px;
    line-height: 1;
    cursor: pointer;
    display: flex;
    align-items: center;
    justify-content: center;
    transition: background 0.2s ease;

    &:hover {
      background: rgba(255, 255, 255, 0.28);
    }

    &--prev {
      left: 14px;
    }

    &--next {
      right: 14px;
    }
  }
}

@media (max-width: 600px) {
  .brand__badge {
    display: none;
  }

  .gallery-header__inner {
    padding: 12px 16px;
  }

  .gallery-main {
    padding: 16px 12px 28px;
  }

  .lightbox__stage {
    padding: 8px 16px 24px;
  }
}

.gallery-load-more {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 28px 0 8px;

  &__loading {
    display: inline-flex;
    align-items: center;
    gap: 10px;
    font-size: 13px;
    color: $muted;
  }

  &__spinner {
    width: 18px;
    height: 18px;
    border-radius: 50%;
    border: 2.5px solid rgba(255, 182, 217, 0.35);
    border-top-color: $pink-dark;
    animation: spin 0.8s linear infinite;
  }
}
</style>
