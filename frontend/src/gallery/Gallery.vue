<template>
  <div class="gallery-app">
    <!-- Decorative pastel circles matching Home.vue -->
    <div class="deco-circle deco-circle--blue"></div>
    <div class="deco-circle deco-circle--pink"></div>

    <!-- Header -->
    <header class="gallery-header animate__animated animate__fadeIn">
      <div class="gallery-header__inner">
        <div class="brand" @click="goHome">
          <span class="brand__main">Nana</span>
          <span class="brand__sub">Gallery</span>
          <span class="brand__badge">✦ Nanna ✦</span>
        </div>

        <div class="gallery-header__right">
          <span v-if="!loading" class="photo-count">
            {{ images.length }} {{ images.length === 1 ? 'photo' : 'photos' }}
          </span>
          <el-button round size="small" class="home-btn" @click="goHome">
            Home
          </el-button>
        </div>
      </div>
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

      <!-- Baidu / Google Images justified flex-row layout -->
      <div v-else class="justified-grid animate__animated animate__fadeIn">
        <div
          v-for="(img, index) in images"
          :key="img.id"
          class="gallery-card"
          :style="getCardStyle(img.id)"
          @click="openPreview(index)"
        >
          <i class="gallery-card__spacer" :style="getSpacerStyle(img.id)"></i>
          <img
            class="gallery-card__img"
            :class="{ 'gallery-card__img--loaded': loadedMap[img.id] }"
            :src="getImageUrl(img.id)"
            :alt="img.name"
            loading="lazy"
            @load="onImageLoad($event, img.id)"
            @error="onImageError(img.id)"
          />
          <div class="gallery-card__overlay">
            <span class="gallery-card__title" :title="img.name">{{ formatTitle(img.name) }}</span>
          </div>
        </div>
        <div class="justified-grid__spacer"></div>
      </div>
    </main>

    <!-- Footer matching Home.vue -->
    <footer class="disclaimer">
      <p>
        Disclaimer: All images are sourced from the internet for non-commercial, personal use only.
      </p>
      <p>
        For removal requests, please contact
        <a href="mailto:tristanchen22@outlook.com">tristanchen22@outlook.com</a>
        <span class="disclaimer__sep">·</span>
        QQ: <span class="disclaimer__qq">1604528011</span>
      </p>
    </footer>

    <!-- Fullscreen Lightbox Preview -->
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
            :href="getDownloadUrl(activeImage.id)"
            :download="activeImage.name"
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
          :src="getImageUrl(activeImage.id)"
          :alt="activeImage.name"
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
import { ref, reactive, computed, onMounted, onBeforeUnmount } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { listAllGalleryFiles, getGalleryImageUrl } from '@/api'

const IMAGE_EXT_RE = /\.(jpe?g|png|gif|webp|avif|svg|bmp)$/i
const MIN_RATIO = 0.55
const MAX_RATIO = 2.5
const DEFAULT_RATIO = 1.35

const router = useRouter()
const rawFiles = ref([])
const loading = ref(true)
const ratios = reactive({})
const loadedMap = reactive({})
const failedMap = reactive({})
const baseRowHeight = ref(getResponsiveRowHeight())
const previewIndex = ref(-1)

const images = computed(() =>
  rawFiles.value.filter(
    (item) =>
      item.type === 'file' &&
      IMAGE_EXT_RE.test(item.name || '') &&
      !failedMap[item.id]
  )
)

const activeImage = computed(() => {
  if (previewIndex.value < 0 || previewIndex.value >= images.value.length) {
    return null
  }
  return images.value[previewIndex.value]
})

function getResponsiveRowHeight() {
  if (typeof window === 'undefined') return 210
  if (window.innerWidth <= 600) return 145
  if (window.innerWidth <= 960) return 180
  return 215
}

function handleResize() {
  baseRowHeight.value = getResponsiveRowHeight()
}

function getClampedRatio(id) {
  const r = ratios[id] || DEFAULT_RATIO
  return Math.min(MAX_RATIO, Math.max(MIN_RATIO, r))
}

function getCardStyle(id) {
  const r = getClampedRatio(id)
  const width = Math.round(r * baseRowHeight.value)
  const grow = Math.round(r * 100)
  return {
    width: `${width}px`,
    flexGrow: String(grow),
  }
}

function getSpacerStyle(id) {
  const r = getClampedRatio(id)
  return {
    paddingBottom: `${((1 / r) * 100).toFixed(2)}%`,
  }
}

function getImageUrl(id) {
  return getGalleryImageUrl(id)
}

function getDownloadUrl(id) {
  return getGalleryImageUrl(id, { download: true })
}

function onImageLoad(event, id) {
  const el = event.target
  if (el && el.naturalWidth > 0 && el.naturalHeight > 0) {
    ratios[id] = el.naturalWidth / el.naturalHeight
  }
  loadedMap[id] = true
}

function onImageError(id) {
  failedMap[id] = true
}

function formatTitle(name) {
  if (!name) return ''
  return name.replace(/\.[^.]+$/, '')
}

async function loadGallery() {
  loading.value = true
  try {
    const res = await listAllGalleryFiles()
    rawFiles.value = (res.data && res.data.files) || []
  } catch (err) {
    ElMessage.error(`Failed to load gallery: ${err.message}`)
  } finally {
    loading.value = false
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
  window.removeEventListener('resize', handleResize)
  window.removeEventListener('keydown', handleKeydown)
})
</script>

<style lang="scss" scoped>
$blue: #7ec8e3;
$blue-dark: #5ba8c4;
$pink: #ffb6d9;
$pink-dark: #ff8ec7;
$text: #4a3f5c;
$muted: #8b7a9e;

.gallery-app {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  position: relative;
  overflow-x: hidden;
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
  background: rgba(254, 246, 251, 0.82);
  backdrop-filter: blur(14px);
  border-bottom: 1px solid rgba(255, 182, 217, 0.35);

  &__inner {
    max-width: 1400px;
    margin: 0 auto;
    padding: 14px 24px;
    display: flex;
    align-items: center;
    justify-content: space-between;
  }

  &__right {
    display: flex;
    align-items: center;
  }
}

.brand {
  display: inline-flex;
  align-items: center;
  cursor: pointer;
  user-select: none;

  &__main {
    font-size: 28px;
    font-weight: 800;
    letter-spacing: 2px;
    background: linear-gradient(135deg, $blue, $pink-dark);
    -webkit-background-clip: text;
    -webkit-text-fill-color: transparent;
    background-clip: text;
  }

  &__sub {
    margin-left: 8px;
    font-size: 18px;
    font-weight: 500;
    letter-spacing: 1.5px;
    color: $pink-dark;
  }

  &__badge {
    margin-left: 12px;
    padding: 3px 10px;
    font-size: 11px;
    letter-spacing: 1.5px;
    color: $pink-dark;
    background: rgba(255, 255, 255, 0.8);
    border: 1px solid rgba(255, 182, 217, 0.45);
    border-radius: 999px;
  }
}

.photo-count {
  margin-right: 12px;
  padding: 4px 12px;
  font-size: 12px;
  color: $muted;
  background: rgba(255, 255, 255, 0.75);
  border: 1px solid rgba(255, 182, 217, 0.35);
  border-radius: 999px;
}

.home-btn {
  border-color: rgba(255, 142, 199, 0.45) !important;
  color: $text !important;
  background: rgba(255, 255, 255, 0.85) !important;

  &:hover {
    border-color: $pink-dark !important;
    color: $pink-dark !important;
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

// Justified row layout (Baidu / Google Images style)
// Uses margin instead of flex gap and padding-bottom instead of aspect-ratio for Chrome 78 support
.justified-grid {
  display: flex;
  flex-wrap: wrap;
  margin: -6px;

  &__spacer {
    flex-grow: 999999;
    height: 0;
  }
}

.gallery-card {
  position: relative;
  margin: 6px;
  border-radius: 12px;
  overflow: hidden;
  background: rgba(255, 255, 255, 0.72);
  border: 1px solid rgba(255, 182, 217, 0.28);
  box-shadow: 0 4px 14px rgba(74, 63, 92, 0.06);
  cursor: pointer;
  transition: transform 0.25s ease, box-shadow 0.25s ease;

  &:hover {
    transform: translateY(-3px);
    box-shadow: 0 12px 26px rgba(255, 142, 199, 0.22);

    .gallery-card__img {
      transform: scale(1.03);
    }

    .gallery-card__overlay {
      opacity: 1;
    }
  }

  &__spacer {
    display: block;
  }

  &__img {
    position: absolute;
    top: 0;
    left: 0;
    width: 100%;
    height: 100%;
    object-fit: cover;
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
    font-weight: 500;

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
    font-weight: 500;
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
</style>
