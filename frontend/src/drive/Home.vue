<template>
  <div>
    <el-dropdown @command="handleCommand">
      <el-avatar
        :size="32"
        :src="avatar"
        style="cursor: pointer"
        @error="onAvatarError"
      />
      <template #dropdown>
        <el-dropdown-menu>
          <!-- logged in -->
          <template v-if="isLoggedIn">
            <el-dropdown-item disabled>Signed in</el-dropdown-item>
            <el-dropdown-item divided command="logout">Logout</el-dropdown-item>
          </template>
          <!-- not logged in -->
          <template v-else>
            <el-dropdown-item command="login">Login</el-dropdown-item>
          </template>
        </el-dropdown-menu>
      </template>
    </el-dropdown>

    <button class="drive_btn" @click="goToPersonal">personal drive</button>
    <button class="drive_btn" @click="goToGallery">gallery drive</button>
    <button class="drive_btn" @click="goToMusic">music drive</button>
    <button class="drive_btn" @click="goToReview">review gallery</button>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { request } from '@api'
import defaultAvatar from '@/assets/default-avatar.svg'

const BASE = import.meta.env.VITE_API_BASE || ''
const router = useRouter()

const userInfo = ref(null)
const avatarLoadFailed = ref(false)

onMounted(async () => {
  const token = localStorage.getItem('token')
  if (!token) return
  try {
    const res = await request('/api/me')
    userInfo.value = res.data
    avatarLoadFailed.value = false
  } catch {
    localStorage.removeItem('token')
    userInfo.value = null
  }
})

const isLoggedIn = computed(() => !!userInfo.value)

const avatar = computed(() => {
  if (avatarLoadFailed.value || !userInfo.value?.avatar) return defaultAvatar
  return `${BASE}${userInfo.value.avatar}`
})

function onAvatarError() {
  avatarLoadFailed.value = true
  return true
}

function handleCommand(cmd) {
  if (cmd === 'login') {
    router.push({ name: 'login' })
  }
  if (cmd === 'logout') {
    localStorage.removeItem('token')
    userInfo.value = null
    avatarLoadFailed.value = false
  }
}

function goToPersonal() {
  router.push({ name: 'personal_drive' })
}

function goToGallery() {
  router.push({ name: 'gallery_drive' })
}

function goToMusic() {
  router.push({ name: 'music_drive' })
}

function goToReview() {
  router.push({ name: 'gallery_review' })
}
</script>
