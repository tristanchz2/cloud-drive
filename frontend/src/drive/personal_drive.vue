<template>
  <div class="drive-page">
    <header class="page-header">
      <h2>Personal Drive</h2>
      <div class="page-header__actions">
        <el-button size="small" @click="router.push({ name: 'drive_home' })">
          Back
        </el-button>
      </div>
    </header>

    <FileList drive-type="drive" />
  </div>
</template>

<script setup>
import { useRouter } from 'vue-router'
import FileList from '@/components/FileList.vue'

const router = useRouter()
</script>

<style scoped>
.drive-page {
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

.page-header h2 {
  color: #5ba8c4;
}
</style>
