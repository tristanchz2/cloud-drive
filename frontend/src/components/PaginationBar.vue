<template>
  <div v-if="total > pageSize" class="pagination-bar">
    <el-pagination
      background
      layout="prev, pager, next, total"
      :current-page="currentPage"
      :page-size="pageSize"
      :total="total"
      @current-change="(page) => $emit('change', page)"
    />
  </div>
</template>

<script setup>
defineProps({
  currentPage: {
    type: Number,
    required: true,
  },
  pageSize: {
    type: Number,
    default: 20,
  },
  total: {
    type: Number,
    default: 0,
  },
})

defineEmits(['change'])
</script>

<style scoped>
.pagination-bar {
  display: flex;
  justify-content: center;
  margin-top: 16px;
}
</style>
