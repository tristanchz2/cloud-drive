<template>
  <div class="toolbar">
    <button class="toolbar_btn" @click="handleNewFile" >New File</button>
    <button class="toolbar_btn" @click="handleNewFolder">New Folder</button>
    <input
      ref="fileInputRef"
      type="file"
      style="display: none"
      @change="onFileSelected"
    />
  </div>

  <div>
    <el-table :data="fileList" style="width: 100%">
      <el-table-column prop="name" label="file name" />
      <el-table-column prop="size" label="size" width="120" />
      <el-table-column prop="modified_at" label="modified" width="180" />
    </el-table>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { request } from '../api'

const fileList = ref([])
const fileInputRef = ref(null)

async function loadFiles() {
  try {
    const res = await request('/api/drive/files')
    fileList.value = res.data ?? []
  } catch (err) {
    ElMessage.error(`Failed to load files: ${err.message}`)
  }
}

function handleNewFile() {
  fileInputRef.value?.click()
}

async function onFileSelected(event) {
  const file = event.target.files?.[0]
  if (!file) return

  const formData = new FormData()
  formData.append('file', file)

  try {
    await request('/api/drive/files', {
      method: 'POST',
      body: formData,
    })
    ElMessage.success('Uploaded')
    await loadFiles()
  } catch (err) {
    ElMessage.error(`Upload failed: ${err.message}`)
  } finally {
    event.target.value = ''
  }
}

function handleNewFolder() {
  ElMessage.info('Folders are not supported yet')
}

onMounted(loadFiles)
</script>

<style scoped>
.toolbar {
    display: flex;
    gap: 8px;
    margin-top: 20px;
    margin-bottom: 16px;
    margin-left: 10px;
}

h1 {
  color: #5ba8c4;
}

.toolbar_btn {
    padding: 8px 16px;
    border-radius: 6px;
    border: none;
    background-color: antiquewhite;
    color: black;
    cursor: pointer;
    font-size: 14px;
}

.toolbar_btn:hover{
    background-color: #f5d0a9;
    color: #333;
}
</style>
