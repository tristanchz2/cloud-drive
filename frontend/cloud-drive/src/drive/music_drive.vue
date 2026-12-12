<template>
  <div class="music-page">
    <header class="page-header">
      <h2>Music Drive</h2>
      <div class="page-header__actions">
        <el-button type="primary" size="small" @click="handleUploadClick">
          Upload Music
        </el-button>
        <el-button
          :type="managementMode ? 'warning' : 'default'"
          size="small"
          @click="toggleManagement"
        >
          {{ managementMode ? 'Done' : 'Management' }}
        </el-button>
        <el-button
          v-if="managementMode"
          type="danger"
          size="small"
          :disabled="selectedTracks.length === 0"
          @click="handleBatchDelete"
        >
          Delete Selected ({{ selectedTracks.length }})
        </el-button>
        <el-button size="small" @click="router.push({ name: 'drive_home' })">
          Back
        </el-button>
        <input
          ref="fileInputRef"
          type="file"
          accept="audio/*"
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
      empty-text="No music uploaded yet"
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
    </el-table>

    <div v-if="currentTrack" class="player-bar">
      <div class="player-bar__info">
        <span class="player-bar__title">🎵 {{ currentTrack.name }}</span>
        <div class="player-bar__nav">
          <el-button size="small" @click="playPrev">Prev</el-button>
          <el-button size="small" @click="playNext">Next</el-button>
        </div>
      </div>
      <audio
        ref="audioRef"
        :src="currentAudioUrl"
        controls
        autoplay
        class="player-bar__audio"
        @ended="playNext"
      />
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onBeforeUnmount } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  listFiles,
  uploadFile,
  batchDeleteItems,
  fetchFileBlobUrl,
} from '@/api'

const router = useRouter()
const tracks = ref([])
const loading = ref(false)
const managementMode = ref(false)
const selectedTracks = ref([])
const fileInputRef = ref(null)
const tableRef = ref(null)

const currentTrack = ref(null)
const currentAudioUrl = ref('')
const audioRef = ref(null)

function handleAuthError(err) {
  if (err?.status === 401) {
    ElMessage.warning('Please sign in first')
    router.push({ name: 'login' })
    return true
  }
  return false
}

function revokeCurrentAudio() {
  if (currentAudioUrl.value) {
    URL.revokeObjectURL(currentAudioUrl.value)
    currentAudioUrl.value = ''
  }
}

async function loadTracks() {
  loading.value = true
  try {
    const res = await listFiles('music', { limit: 200 })
    tracks.value = res.data?.files ?? []
  } catch (err) {
    if (!handleAuthError(err)) {
      ElMessage.error(`Failed to load music: ${err.message}`)
    }
  } finally {
    loading.value = false
  }
}

function handleUploadClick() {
  fileInputRef.value?.click()
}

async function onFileSelected(event) {
  const file = event.target.files?.[0]
  if (!file) return

  try {
    await uploadFile('music', file)
    ElMessage.success('Music uploaded')
    await loadTracks()
  } catch (err) {
    if (!handleAuthError(err)) {
      ElMessage.error(`Upload failed: ${err.message}`)
    }
  } finally {
    event.target.value = ''
  }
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

async function handleBatchDelete() {
  const ids = selectedTracks.value.map((t) => t.id)
  if (ids.length === 0) return

  try {
    await ElMessageBox.confirm(
      `Delete ${ids.length} selected track(s)?`,
      'Batch Delete',
      { type: 'warning' }
    )
    await batchDeleteItems('music', ids)
    if (currentTrack.value && ids.includes(currentTrack.value.id)) {
      currentTrack.value = null
      revokeCurrentAudio()
    }
    selectedTracks.value = []
    managementMode.value = false
    ElMessage.success('Deleted selected tracks')
    await loadTracks()
  } catch (err) {
    if (err === 'cancel' || err === 'close') return
    if (!handleAuthError(err)) {
      ElMessage.error(`Batch delete failed: ${err.message}`)
    }
  }
}

async function playTrack(track) {
  try {
    const url = await fetchFileBlobUrl('music', track.id)
    revokeCurrentAudio()
    currentTrack.value = track
    currentAudioUrl.value = url
  } catch (err) {
    if (!handleAuthError(err)) {
      ElMessage.error(`Failed to play track: ${err.message}`)
    }
  }
}

function onRowClick(row) {
  if (managementMode.value) {
    tableRef.value?.toggleRowSelection(row)
    return
  }
  playTrack(row)
}

function playPrev() {
  if (!currentTrack.value || tracks.value.length === 0) return
  const idx = tracks.value.findIndex((t) => t.id === currentTrack.value.id)
  const prevIdx = idx <= 0 ? tracks.value.length - 1 : idx - 1
  playTrack(tracks.value[prevIdx])
}

function playNext() {
  if (!currentTrack.value || tracks.value.length === 0) return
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

onMounted(loadTracks)
onBeforeUnmount(revokeCurrentAudio)
</script>

<style scoped>
.music-page {
  max-width: 1000px;
  margin: 0 auto;
  padding: 24px 24px 120px;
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
</style>
