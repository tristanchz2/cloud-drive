<template>
  <el-card v-if="visible" class="upload-card" shadow="always">
    <template #header>
      <div class="upload-card__header">
        <span>
          {{ uploading ? `Uploading (${doneCount}/${queue.length})` : `Upload Complete (${doneCount}/${queue.length})` }}
        </span>
        <el-button
          v-if="!uploading"
          link
          size="small"
          @click="$emit('close')"
        >
          Close
        </el-button>
      </div>
    </template>

    <el-progress
      :percentage="overallPercent"
      :status="uploading ? undefined : allDone ? 'success' : 'warning'"
      :stroke-width="8"
      style="margin-bottom: 12px"
    />

    <div class="upload-card__list">
      <div v-for="item in queue" :key="item.id" class="upload-item">
        <div class="upload-item__top">
          <span class="upload-item__name" :title="item.name">{{ item.name }}</span>
          <span class="upload-item__status">
            <template v-if="item.status === 'pending'">Queued</template>
            <template v-else-if="item.status === 'uploading'">{{ item.percent }}%</template>
            <template v-else-if="item.status === 'done'">Done</template>
            <template v-else>Failed</template>
          </span>
        </div>
        <el-progress
          :percentage="item.percent"
          :show-text="false"
          :stroke-width="4"
          :status="item.status === 'done' ? 'success' : item.status === 'error' ? 'exception' : undefined"
        />
      </div>
    </div>
  </el-card>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  visible: Boolean,
  uploading: Boolean,
  queue: {
    type: Array,
    default: () => [],
  },
  doneCount: {
    type: Number,
    default: 0,
  },
  overallPercent: {
    type: Number,
    default: 0,
  },
})

defineEmits(['close'])

const allDone = computed(
  () => props.queue.length > 0 && props.doneCount === props.queue.length
)
</script>

<style scoped>
.upload-card {
  position: fixed;
  right: 20px;
  bottom: 20px;
  width: min(360px, calc(100% - 40px));
  z-index: 30;
  border-radius: 12px;
}

.upload-card__header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 14px;
  font-weight: 600;
}

.upload-card__list {
  max-height: 200px;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.upload-item__top {
  display: flex;
  justify-content: space-between;
  gap: 8px;
  font-size: 12px;
  margin-bottom: 4px;
}

.upload-item__name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: #4a3f5c;
}

.upload-item__status {
  flex-shrink: 0;
  color: #8b7a9e;
}
</style>
