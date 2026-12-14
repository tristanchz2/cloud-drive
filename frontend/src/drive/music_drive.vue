<template>
  <div class="music-layout">
    <!-- Left playlist sidebar -->
    <aside class="sidebar">
      <div class="sidebar__header">
        <span>Playlists</span>
        <el-button link type="primary" size="small" @click="handleCreatePlaylist">
          + New
        </el-button>
      </div>

      <div
        class="sidebar__item"
        :class="{ 'sidebar__item--active': activePlaylistId === null }"
        @click="selectPlaylist(null)"
      >
        <span>🎵 All Music</span>
      </div>

      <div
        v-for="pl in playlists"
        :key="pl.id"
        class="sidebar__item"
        :class="{ 'sidebar__item--active': activePlaylistId === pl.id }"
        @click="selectPlaylist(pl.id)"
      >
        <span class="sidebar__name">🎶 {{ pl.name }} ({{ pl.track_count }})</span>
        <span class="sidebar__actions">
          <el-button
            link
            type="primary"
            size="small"
            @click.stop="handleRenamePlaylist(pl)"
          >
            ✎
          </el-button>
          <el-button
            link
            type="danger"
            size="small"
            @click.stop="handleDeletePlaylist(pl)"
          >
            ×
          </el-button>
        </span>
      </div>
    </aside>

    <!-- Main track list -->
    <main class="music-main">
      <header class="page-header">
        <h2>{{ activeTitle }}</h2>
        <div class="page-header__actions">
          <el-button
            v-if="activePlaylistId === null"
            type="primary"
            size="small"
            :disabled="uploading"
            @click="handleUploadClick"
          >
            {{ uploading ? 'Uploading...' : 'Upload Music' }}
          </el-button>
          <el-button
            :type="managementMode ? 'warning' : 'default'"
            size="small"
            @click="toggleManagement"
          >
            {{ managementMode ? 'Done' : 'Management' }}
          </el-button>

          <el-dropdown
            v-if="managementMode && activePlaylistId === null && playlists.length > 0"
            trigger="click"
            @command="handleAddToPlaylist"
          >
            <el-button
              type="success"
              size="small"
              :disabled="selectedTracks.length === 0"
            >
              Add to Playlist ({{ selectedTracks.length }})
            </el-button>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item
                  v-for="pl in playlists"
                  :key="pl.id"
                  :command="pl.id"
                >
                  {{ pl.name }}
                </el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>

          <el-button
            v-if="managementMode"
            type="danger"
            size="small"
            :disabled="selectedTracks.length === 0"
            @click="handleBatchDelete"
          >
            {{ activePlaylistId === null ? 'Delete Selected' : 'Remove Selected' }}
            ({{ selectedTracks.length }})
          </el-button>

          <el-button size="small" @click="router.push({ name: 'drive_home' })">
            Back
          </el-button>

          <input
            ref="fileInputRef"
            type="file"
            accept="audio/*"
            multiple
            style="display: none"
            @change="onFileSelected"
          />
        </div>
      </header>

      <el-table
        ref="tableRef"
        v-loading="loading"
        :data="tracks"
        style="width: 100%"
        empty-text="No music in this list"
        @selection-change="onSelectionChange"
        @row-click="onRowClick"
      >
        <el-table-column v-if="managementMode" type="selection" width="48" />

        <el-table-column label="Track" min-width="240">
          <template #default="{ row }">
            <span
              class="track-name"
              :class="{ 'track-name--active': currentTrack?.id === row.id }"
            >
              {{ currentTrack?.id === row.id ? '▶' : '🎵' }} {{ row.name }}
            </span>
          </template>
        </el-table-column>

        <el-table-column label="Size" width="120">
          <template #default="{ row }">
            {{ formatSize(row.size) }}
          </template>
        </el-table-column>

        <el-table-column label="Uploaded" width="190">
          <template #default="{ row }">
            {{ formatDate(row.updated_at) }}
          </template>
        </el-table-column>

        <el-table-column label="Actions" width="100" align="right">
          <template #default="{ row }">
            <el-button
              link
              type="primary"
              size="small"
              @click.stop="handleRenameTrack(row)"
            >
              Rename
            </el-button>
          </template>
        </el-table-column>
      </el-table>
      <PaginationBar
        v-if="activePlaylistId === null"
        :current-page="currentPage"
        :page-size="PAGE_SIZE"
        :total="total"
        @change="onPageChange"
      />
    </main>

    <!-- Bottom music player -->
    <div v-show="currentTrack" class="player-bar">
      <div class="player-bar__info">
        <span class="player-bar__title">🎵 {{ currentTrack?.name }}</span>
        <div class="player-bar__nav">
          <el-button size="small" @click="playPrev">Prev</el-button>
          <el-button size="small" @click="playNext">Next</el-button>
        </div>
      </div>
      <audio
        ref="audioRef"
        :src="currentAudioUrl"
        controls
        preload="auto"
        class="player-bar__audio"
        @loadedmetadata="onAudioReady"
        @play="onAudioPlay"
        @pause="onAudioPause"
        @timeupdate="updateMediaSessionPosition"
        @ended="playNext"
        @error="onAudioError"
      />
    </div>

    <UploadQueueCard
      :visible="uploadVisible"
      :uploading="uploading"
      :queue="uploadQueue"
      :done-count="doneCount"
      :overall-percent="overallPercent"
      @close="closeUploadPanel"
    />
  </div>
</template>

<script setup>
import { ref, computed, nextTick, onMounted, onBeforeUnmount, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  listFiles,
  renameItem,
  batchDeleteItems,
  getStreamUrl,
  listPlaylists,
  createPlaylist,
  renamePlaylist,
  deletePlaylist,
  listPlaylistTracks,
  addTracksToPlaylist,
  removeTracksFromPlaylist,
} from '@/api'
import { useUploadQueue } from '@/composables/useUploadQueue'
import UploadQueueCard from '@/components/UploadQueueCard.vue'
import PaginationBar from '@/components/PaginationBar.vue'

const PAGE_SIZE = 20

const route = useRoute()
const router = useRouter()
const tracks = ref([])
const total = ref(0)
const playlists = ref([])
const activePlaylistId = ref(null)

const currentPage = computed(() => {
  const parsed = Number(route.query.page)
  return Number.isInteger(parsed) && parsed > 0 ? parsed : 1
})
const loading = ref(false)
const managementMode = ref(false)
const selectedTracks = ref([])
const fileInputRef = ref(null)
const tableRef = ref(null)

const currentTrack = ref(null)
const currentAudioUrl = ref('')
const audioRef = ref(null)

const activeTitle = computed(() => {
  if (activePlaylistId.value === null) return 'All Music'
  const found = playlists.value.find((p) => p.id === activePlaylistId.value)
  return found ? found.name : 'Playlist'
})

function handleAuthError(err) {
  if (err?.status === 401) {
    ElMessage.warning('Please sign in first')
    router.push({ name: 'login' })
    return true
  }
  return false
}

function clearCurrentAudio() {
  currentAudioUrl.value = ''
}

async function loadPlaylists() {
  try {
    const res = await listPlaylists()
    playlists.value = res.data ?? []
  } catch (err) {
    if (!handleAuthError(err)) {
      ElMessage.error(`Failed to load playlists: ${err.message}`)
    }
  }
}

async function loadTracks() {
  loading.value = true
  try {
    const res =
      activePlaylistId.value === null
        ? await listFiles('music', {
            limit: PAGE_SIZE,
            offset: (currentPage.value - 1) * PAGE_SIZE,
          })
        : await listPlaylistTracks(activePlaylistId.value)
    tracks.value = res.data?.files ?? []
    total.value = res.data?.total ?? tracks.value.length
  } catch (err) {
    if (!handleAuthError(err)) {
      ElMessage.error(`Failed to load music: ${err.message}`)
    }
  } finally {
    loading.value = false
  }
}

function onPageChange(page) {
  router.push({
    query: { ...route.query, page: String(page) },
  })
}

function selectPlaylist(id) {
  activePlaylistId.value = id
  selectedTracks.value = []
  tableRef.value?.clearSelection()
  if (route.query.page) {
    const query = { ...route.query }
    delete query.page
    router.replace({ query })
  }
  loadTracks()
}

async function handleCreatePlaylist() {
  try {
    const { value } = await ElMessageBox.prompt('Enter playlist name', 'New Playlist', {
      confirmButtonText: 'Create',
      cancelButtonText: 'Cancel',
      inputPattern: /\S+/,
      inputErrorMessage: 'Playlist name cannot be empty',
    })
    await createPlaylist(value.trim())
    ElMessage.success('Playlist created')
    await loadPlaylists()
  } catch (err) {
    if (err === 'cancel' || err === 'close') return
    if (!handleAuthError(err)) {
      ElMessage.error(`Failed to create playlist: ${err.message}`)
    }
  }
}

async function handleRenamePlaylist(pl) {
  try {
    const { value } = await ElMessageBox.prompt('Enter new playlist name', 'Rename Playlist', {
      confirmButtonText: 'Save',
      cancelButtonText: 'Cancel',
      inputValue: pl.name,
      inputPattern: /\S+/,
      inputErrorMessage: 'Playlist name cannot be empty',
    })
    const trimmed = value.trim()
    if (trimmed === pl.name) return
    await renamePlaylist(pl.id, trimmed)
    ElMessage.success('Playlist renamed')
    await loadPlaylists()
  } catch (err) {
    if (err === 'cancel' || err === 'close') return
    if (!handleAuthError(err)) {
      ElMessage.error(`Failed to rename playlist: ${err.message}`)
    }
  }
}

async function handleDeletePlaylist(pl) {
  try {
    await ElMessageBox.confirm(`Delete playlist "${pl.name}"?`, 'Delete Playlist', {
      type: 'warning',
    })
    await deletePlaylist(pl.id)
    if (activePlaylistId.value === pl.id) {
      activePlaylistId.value = null
      await loadTracks()
    }
    ElMessage.success('Playlist deleted')
    await loadPlaylists()
  } catch (err) {
    if (err === 'cancel' || err === 'close') return
    if (!handleAuthError(err)) {
      ElMessage.error(`Failed to delete playlist: ${err.message}`)
    }
  }
}

const {
  queue: uploadQueue,
  uploading,
  visible: uploadVisible,
  doneCount,
  overallPercent,
  startUpload,
  closePanel: closeUploadPanel,
} = useUploadQueue({
  getDriveType: () => 'music',
  onAuthError: handleAuthError,
  onComplete: loadTracks,
})

function handleUploadClick() {
  if (uploading.value) return
  fileInputRef.value?.click()
}

async function onFileSelected(event) {
  const files = event.target.files
  if (!files?.length) return
  await startUpload(files)
  event.target.value = ''
}

function toggleManagement() {
  managementMode.value = !managementMode.value
  if (!managementMode.value) {
    selectedTracks.value = []
    tableRef.value?.clearSelection()
  }
}

function onSelectionChange(rows) {
  selectedTracks.value = rows
}

async function handleAddToPlaylist(playlistId) {
  const ids = selectedTracks.value.map((t) => t.id)
  if (ids.length === 0) return

  try {
    await addTracksToPlaylist(playlistId, ids)
    ElMessage.success(`Added ${ids.length} track(s) to playlist`)
    selectedTracks.value = []
    tableRef.value?.clearSelection()
    managementMode.value = false
    await loadPlaylists()
  } catch (err) {
    if (!handleAuthError(err)) {
      ElMessage.error(`Failed to add to playlist: ${err.message}`)
    }
  }
}

async function handleBatchDelete() {
  const ids = selectedTracks.value.map((t) => t.id)
  if (ids.length === 0) return

  const isPlaylist = activePlaylistId.value !== null
  const promptText = isPlaylist
    ? `Remove ${ids.length} selected track(s) from this playlist?`
    : `Delete ${ids.length} selected track(s)?`

  try {
    await ElMessageBox.confirm(promptText, isPlaylist ? 'Remove Tracks' : 'Batch Delete', {
      type: 'warning',
    })
    if (isPlaylist) {
      await removeTracksFromPlaylist(activePlaylistId.value, ids)
      ElMessage.success('Removed from playlist')
    } else {
      await batchDeleteItems('music', ids)
      if (currentTrack.value && ids.includes(currentTrack.value.id)) {
        currentTrack.value = null
        clearCurrentAudio()
      }
      ElMessage.success('Deleted selected tracks')
    }
    selectedTracks.value = []
    managementMode.value = false
    await Promise.all([loadTracks(), loadPlaylists()])
  } catch (err) {
    if (err === 'cancel' || err === 'close') return
    if (!handleAuthError(err)) {
      ElMessage.error(`Operation failed: ${err.message}`)
    }
  }
}

async function handleRenameTrack(row) {
  try {
    const { value } = await ElMessageBox.prompt('Enter new track name', 'Rename Track', {
      confirmButtonText: 'Save',
      cancelButtonText: 'Cancel',
      inputValue: row.name,
      inputPattern: /\S+/,
      inputErrorMessage: 'Track name cannot be empty',
    })
    const trimmed = value.trim()
    if (trimmed === row.name) return
    const res = await renameItem('music', row.id, trimmed)
    if (currentTrack.value?.id === row.id) {
      currentTrack.value = { ...currentTrack.value, name: res.data?.name ?? trimmed }
    }
    ElMessage.success('Track renamed')
    await loadTracks()
  } catch (err) {
    if (err === 'cancel' || err === 'close') return
    if (!handleAuthError(err)) {
      ElMessage.error(`Failed to rename track: ${err.message}`)
    }
  }
}

const SILENT_WAV =
  'data:audio/wav;base64,UklGRigAAABXQVZFZm10IBIAAAABAAEARKwAAIhYAQACABAAAABkYXRhAgAAAAEA'
let audioUnlocked = false

function unlockAudio() {
  if (audioUnlocked || !audioRef.value) return
  const el = audioRef.value
  el.src = SILENT_WAV
  const p = el.play()
  if (p && typeof p.then === 'function') {
    p.then(() => {
      if (el.src.startsWith('data:audio/wav')) {
        el.pause()
      }
      audioUnlocked = true
    }).catch((err) => {
      console.warn('Audio unlock failed:', err.name, err.message)
    })
  }
}

function onAudioReady() {
  const el = audioRef.value
  if (!el || !currentAudioUrl.value) return
  const p = el.play()
  if (p && typeof p.catch === 'function') {
    p.catch((err) => {
      console.error('Playback failed:', err.name, err.message)
      if (err.name === 'NotAllowedError') {
        ElMessage.warning('Autoplay blocked — tap Play on the audio bar')
      } else {
        ElMessage.error(`Playback failed (${err.name}): ${err.message}`)
      }
    })
  }
}

function onAudioError() {
  const mediaErr = audioRef.value?.error
  if (!mediaErr || !currentAudioUrl.value) return
  console.error('Audio element error:', mediaErr.code, mediaErr.message)
  ElMessage.error(`Audio load error (code ${mediaErr.code})`)
}

function updateMediaSessionMetadata(track) {
  if (!('mediaSession' in navigator) || typeof MediaMetadata === 'undefined' || !track) return
  const title = track.name.replace(/\.[^.]+$/, '') || track.name
  navigator.mediaSession.metadata = new MediaMetadata({
    title,
    artist: 'Cloud Drive',
    album: activeTitle.value,
    artwork: [
      {
        src: `${window.location.origin}/favicon.png`,
        sizes: '191x191',
        type: 'image/png',
      },
    ],
  })
}

function updateMediaSessionPosition() {
  if (!('mediaSession' in navigator) || typeof navigator.mediaSession.setPositionState !== 'function') {
    return
  }
  const el = audioRef.value
  if (!el || !currentAudioUrl.value || !Number.isFinite(el.duration) || el.duration <= 0) return
  try {
    navigator.mediaSession.setPositionState({
      duration: el.duration,
      playbackRate: el.playbackRate || 1,
      position: Math.min(el.currentTime || 0, el.duration),
    })
  } catch {
    // Ignore unsupported position state errors on older WebViews
  }
}

function onAudioPlay() {
  if ('mediaSession' in navigator && currentAudioUrl.value) {
    navigator.mediaSession.playbackState = 'playing'
    updateMediaSessionPosition()
  }
}

function onAudioPause() {
  if ('mediaSession' in navigator && currentAudioUrl.value) {
    navigator.mediaSession.playbackState = 'paused'
    updateMediaSessionPosition()
  }
}

function registerMediaSessionHandlers() {
  if (!('mediaSession' in navigator)) return
  const handlers = {
    play: () => {
      const el = audioRef.value
      if (el && currentAudioUrl.value) {
        el.play().catch(() => {})
      }
    },
    pause: () => {
      audioRef.value?.pause()
    },
    previoustrack: () => playPrev(),
    nexttrack: () => playNext(),
    seekto: (details) => {
      if (audioRef.value && Number.isFinite(details?.seekTime)) {
        audioRef.value.currentTime = details.seekTime
        updateMediaSessionPosition()
      }
    },
  }

  for (const [action, handler] of Object.entries(handlers)) {
    try {
      navigator.mediaSession.setActionHandler(action, handler)
    } catch {
      // Unsupported action in older browsers
    }
  }
}

async function playTrack(track) {
  currentTrack.value = track
  currentAudioUrl.value = getStreamUrl('music', track.id)
  updateMediaSessionMetadata(track)
  await nextTick()
  if (audioRef.value) {
    audioRef.value.load()
  }
}

function onRowClick(row) {
  if (managementMode.value) {
    tableRef.value?.toggleRowSelection(row)
    return
  }
  unlockAudio()
  playTrack(row)
}

function playPrev() {
  if (!currentTrack.value || tracks.value.length === 0) return
  unlockAudio()
  const idx = tracks.value.findIndex((t) => t.id === currentTrack.value.id)
  const prevIdx = idx <= 0 ? tracks.value.length - 1 : idx - 1
  playTrack(tracks.value[prevIdx])
}

function playNext() {
  if (!currentTrack.value || tracks.value.length === 0) return
  unlockAudio()
  const idx = tracks.value.findIndex((t) => t.id === currentTrack.value.id)
  const nextIdx = (idx + 1) % tracks.value.length
  playTrack(tracks.value[nextIdx])
}

function formatSize(bytes) {
  if (!bytes) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB']
  const i = Math.min(Math.floor(Math.log(bytes) / Math.log(1024)), units.length - 1)
  return `${(bytes / 1024 ** i).toFixed(i === 0 ? 0 : 1)} ${units[i]}`
}

function formatDate(iso) {
  if (!iso) return ''
  return new Date(iso).toLocaleString()
}

watch(
  () => route.query.page,
  () => {
    if (activePlaylistId.value === null) {
      loadTracks()
    }
  }
)

onMounted(() => {
  registerMediaSessionHandlers()
  loadPlaylists()
  loadTracks()
})

onBeforeUnmount(() => {
  clearCurrentAudio()
  if ('mediaSession' in navigator) {
    navigator.mediaSession.playbackState = 'none'
  }
})
</script>

<style scoped>
.music-layout {
  display: flex;
  max-width: 1200px;
  margin: 0 auto;
  padding: 24px 24px 120px;
  gap: 24px;
}

.sidebar {
  width: 240px;
  flex-shrink: 0;
  background: rgba(255, 255, 255, 0.8);
  border: 1px solid rgba(126, 200, 227, 0.3);
  border-radius: 14px;
  padding: 14px;
  align-self: flex-start;
}

.sidebar__header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-weight: 600;
  color: #4a3f5c;
  margin-bottom: 10px;
  padding: 0 6px;
}

.sidebar__item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  padding: 8px 10px;
  border-radius: 8px;
  cursor: pointer;
  font-size: 14px;
  color: #4a3f5c;
  transition: background 0.15s ease;
}

.sidebar__item:hover {
  background: rgba(126, 200, 227, 0.12);
}

.sidebar__item--active {
  background: rgba(126, 200, 227, 0.22);
  color: #5ba8c4;
  font-weight: 600;
}

.sidebar__name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.sidebar__actions {
  display: flex;
  align-items: center;
  flex-shrink: 0;
}

.music-main {
  flex: 1;
  min-width: 0;
}

.page-header {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 20px;
}

.page-header h2 {
  color: #5ba8c4;
}

.page-header__actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.track-name {
  cursor: pointer;
}

.track-name--active {
  color: #5ba8c4;
  font-weight: 600;
}

.player-bar {
  position: fixed;
  left: 50%;
  bottom: 16px;
  transform: translateX(-50%);
  width: min(960px, calc(100% - 32px));
  background: rgba(255, 255, 255, 0.92);
  backdrop-filter: blur(12px);
  border: 1px solid rgba(126, 200, 227, 0.4);
  border-radius: 16px;
  padding: 12px 16px;
  box-shadow: 0 10px 30px rgba(74, 63, 92, 0.12);
  z-index: 20;
}

.player-bar__info {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 8px;
}

.player-bar__title {
  font-size: 14px;
  font-weight: 600;
  color: #4a3f5c;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.player-bar__nav {
  display: flex;
  gap: 8px;
}

.player-bar__audio {
  width: 100%;
  height: 36px;
}

@media (max-width: 768px) {
  .music-layout {
    flex-direction: column;
  }

  .sidebar {
    width: 100%;
  }
}
</style>
