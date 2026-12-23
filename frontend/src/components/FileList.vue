<template>
  <div class="file-list">
    <div class="toolbar">
      <el-breadcrumb separator="/">
        <el-breadcrumb-item
          v-for="(crumb, index) in breadcrumbs"
          :key="crumb.id ?? 'root'"
        >
          <a
            class="crumb-link"
            @click.prevent="navigateToBreadcrumb(index)"
          >
            {{ crumb.name }}
          </a>
        </el-breadcrumb-item>
      </el-breadcrumb>

      <div class="toolbar__actions">
        <template v-if="!readonly">
          <el-button
            type="primary"
            size="small"
            :disabled="uploading"
            @click="handleNewFile"
          >
            {{ uploading ? 'Uploading...' : 'Upload Files' }}
          </el-button>
          <el-button size="small" @click="handleNewFolder">
            New Folder
          </el-button>
          <input
            ref="fileInputRef"
            type="file"
            :accept="driveType === 'gallery' ? 'image/*' : undefined"
            multiple
            style="display: none"
            @change="onFileSelected"
          />
        </template>
        <el-button size="small" @click="loadFiles">Refresh</el-button>
      </div>
    </div>

    <el-table
      v-loading="loading"
      :data="fileList"
      style="width: 100%"
      empty-text="No files or folders"
    >
      <el-table-column label="Name" min-width="220">
        <template #default="{ row }">
          <span
            v-if="row.type === 'folder'"
            class="item-name item-name--folder"
            @click="openFolder(row)"
          >
            📁 {{ row.name }}
          </span>
          <span v-else class="item-name">
            📄 {{ row.name }}
          </span>
        </template>
      </el-table-column>

      <el-table-column prop="type" label="Type" width="100" />

      <el-table-column label="Size" width="120">
        <template #default="{ row }">
          {{ row.type === 'folder' ? '-' : formatSize(row.size) }}
        </template>
      </el-table-column>

      <el-table-column label="Updated" width="190">
        <template #default="{ row }">
          {{ formatDate(row.updated_at) }}
        </template>
      </el-table-column>

      <el-table-column label="Actions" width="220" align="right">
        <template #default="{ row }">
          <el-button
            v-if="row.type === 'file'"
            link
            type="primary"
            size="small"
            @click="handleDownload(row)"
          >
            Download
          </el-button>
          <el-button
            v-if="!readonly"
            link
            type="primary"
            size="small"
            @click="handleRename(row)"
          >
            Rename
          </el-button>
          <el-button
            v-if="!readonly"
            link
            type="danger"
            size="small"
            @click="handleDelete(row)"
          >
            Delete
          </el-button>
        </template>
      </el-table-column>
    </el-table>

    <PaginationBar
      :current-page="currentPage"
      :page-size="PAGE_SIZE"
      :total="total"
      @change="onPageChange"
    />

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
import { ref, reactive, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  listFiles,
  createFolder,
  renameItem,
  deleteItem,
  downloadFile,
} from '@/api'
import { useUploadQueue } from '@/composables/useUploadQueue'
import UploadQueueCard from '@/components/UploadQueueCard.vue'
import PaginationBar from '@/components/PaginationBar.vue'

const props = defineProps({
  driveType: {
    type: String,
    required: true,
    validator: (v) => ['drive', 'gallery'].includes(v),
  },
  readonly: {
    type: Boolean,
    default: false,
  },
})

const PAGE_SIZE = 20

const route = useRoute()
const router = useRouter()
const fileList = ref([])
const total = ref(0)
const publicBaseUrl = ref('')
const loading = ref(false)
const fileInputRef = ref(null)
const folderCache = reactive(new Map())

const currentParentId = computed(() => route.params.folderId || null)
const currentPage = computed(() => {
  const parsed = Number(route.query.page)
  return Number.isInteger(parsed) && parsed > 0 ? parsed : 1
})

const rootRouteName = computed(() =>
  props.driveType === 'drive' ? 'personal_drive' : 'gallery_drive'
)
const folderRouteName = computed(() =>
  props.driveType === 'drive' ? 'personal_drive_folder' : 'gallery_drive_folder'
)

const breadcrumbs = computed(() => {
  const trail = []
  let id = currentParentId.value
  const visited = new Set()

  while (id && !visited.has(id)) {
    visited.add(id)
    const entry = folderCache.get(id)
    if (!entry) {
      trail.unshift({ id, name: 'Folder' })
      break
    }
    trail.unshift({ id: entry.id, name: entry.name })
    id = entry.parentId
  }

  return [{ id: null, name: 'Root' }, ...trail]
})

function handleAuthError(err) {
  if (err?.status === 401) {
    ElMessage.warning('Please sign in first')
    router.push({ name: 'login' })
    return true
  }
  return false
}

async function loadFiles() {
  loading.value = true
  try {
    const res = await listFiles(props.driveType, {
      parentId: currentParentId.value,
      limit: PAGE_SIZE,
      offset: (currentPage.value - 1) * PAGE_SIZE,
    })
    const items = res.data?.files ?? []
    total.value = res.data?.total ?? 0
    if (res.data?.public_base_url) {
      publicBaseUrl.value = res.data.public_base_url
    }
    for (const item of items) {
      if (item.type === 'folder') {
        folderCache.set(item.id, {
          id: item.id,
          name: item.name,
          parentId: currentParentId.value,
        })
      }
    }
    fileList.value = items
  } catch (err) {
    if (!handleAuthError(err)) {
      ElMessage.error(`Failed to load files: ${err.message}`)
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

function openFolder(folder) {
  folderCache.set(folder.id, {
    id: folder.id,
    name: folder.name,
    parentId: currentParentId.value,
  })
  router.push({
    name: folderRouteName.value,
    params: { folderId: folder.id },
  })
}

function navigateToBreadcrumb(index) {
  const target = breadcrumbs.value[index]
  if (!target || !target.id) {
    router.push({ name: rootRouteName.value })
    return
  }
  router.push({
    name: folderRouteName.value,
    params: { folderId: target.id },
  })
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
  getDriveType: () => props.driveType,
  getParentId: () => currentParentId.value,
  onAuthError: handleAuthError,
  onComplete: loadFiles,
})

function handleNewFile() {
  if (uploading.value) return
  fileInputRef.value?.click()
}

async function onFileSelected(event) {
  const files = event.target.files
  if (!files?.length) return
  await startUpload(files)
  event.target.value = ''
}

async function handleNewFolder() {
  try {
    const { value } = await ElMessageBox.prompt('Enter folder name', 'New Folder', {
      confirmButtonText: 'Create',
      cancelButtonText: 'Cancel',
      inputPattern: /\S+/,
      inputErrorMessage: 'Folder name cannot be empty',
    })
    await createFolder(props.driveType, value.trim(), currentParentId.value)
    ElMessage.success('Folder created')
    await loadFiles()
  } catch (err) {
    if (err === 'cancel' || err === 'close') return
    if (!handleAuthError(err)) {
      ElMessage.error(`Create folder failed: ${err.message}`)
    }
  }
}

async function handleDownload(row) {
  try {
    await downloadFile(props.driveType, row, publicBaseUrl.value)
  } catch (err) {
    if (!handleAuthError(err)) {
      ElMessage.error(`Download failed: ${err.message}`)
    }
  }
}

async function handleRename(row) {
  try {
    const { value } = await ElMessageBox.prompt('Enter new name', 'Rename', {
      confirmButtonText: 'Save',
      cancelButtonText: 'Cancel',
      inputValue: row.name,
      inputPattern: /\S+/,
      inputErrorMessage: 'Name cannot be empty',
    })
    const trimmed = value.trim()
    if (trimmed === row.name) return
    await renameItem(props.driveType, row.id, trimmed)
    ElMessage.success('Renamed')
    await loadFiles()
  } catch (err) {
    if (err === 'cancel' || err === 'close') return
    if (!handleAuthError(err)) {
      ElMessage.error(`Rename failed: ${err.message}`)
    }
  }
}

async function handleDelete(row) {
  try {
    await ElMessageBox.confirm(`Delete "${row.name}"?`, 'Confirm Delete', {
      type: 'warning',
    })
    await deleteItem(props.driveType, row.id)
    ElMessage.success('Deleted')
    await loadFiles()
  } catch (err) {
    if (err === 'cancel' || err === 'close') return
    if (!handleAuthError(err)) {
      ElMessage.error(`Delete failed: ${err.message}`)
    }
  }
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
  () => [props.driveType, route.params.folderId, route.query.page],
  () => {
    loadFiles()
  }
)

onMounted(loadFiles)
</script>

<style scoped>
.file-list {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.toolbar__actions {
  display: flex;
  gap: 8px;
}

.crumb-link {
  cursor: pointer;
  color: #5ba8c4;
}

.item-name--folder {
  cursor: pointer;
  color: #5ba8c4;
  font-weight: 500;
}

.item-name--folder:hover {
  text-decoration: underline;
}
</style>
