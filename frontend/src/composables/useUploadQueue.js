import { ref, computed } from 'vue'
import { ElMessage } from 'element-plus'
import { uploadFile } from '@/api'

export function useUploadQueue({ getDriveType, getParentId, onAuthError, onComplete }) {
  const queue = ref([])
  const uploading = ref(false)
  const visible = ref(false)

  const doneCount = computed(() => queue.value.filter((item) => item.status === 'done').length)
  const overallPercent = computed(() => {
    if (queue.value.length === 0) return 0
    const total = queue.value.reduce((sum, item) => sum + item.percent, 0)
    return Math.round(total / queue.value.length)
  })

  async function startUpload(fileList) {
    const files = Array.from(fileList || [])
    if (files.length === 0 || uploading.value) return

    uploading.value = true
    visible.value = true
    queue.value = files.map((file, idx) => ({
      id: `${idx}-${file.name}`,
      name: file.name,
      size: file.size,
      percent: 0,
      status: 'pending',
    }))

    let successCount = 0
    let failCount = 0

    for (let i = 0; i < files.length; i++) {
      const item = queue.value[i]
      item.status = 'uploading'

      try {
        await uploadFile(getDriveType(), files[i], getParentId?.() ?? null, (pct) => {
          item.percent = pct
        })
        item.percent = 100
        item.status = 'done'
        successCount++
      } catch (err) {
        item.status = 'error'
        failCount++
        if (onAuthError?.(err)) {
          uploading.value = false
          return
        }
      }
    }

    uploading.value = false
    await onComplete?.()

    if (failCount === 0) {
      ElMessage.success(`Uploaded ${successCount} file(s)`)
    } else {
      ElMessage.warning(`Uploaded ${successCount} file(s), ${failCount} failed`)
    }
  }

  function closePanel() {
    if (uploading.value) return
    visible.value = false
    queue.value = []
  }

  return {
    queue,
    uploading,
    visible,
    doneCount,
    overallPercent,
    startUpload,
    closePanel,
  }
}
