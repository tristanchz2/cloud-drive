

<template>
    <el-dropdown @command="handleCommand">
        <el-avatar :size="32" :src="avatar" style="cursor: pointer" />
        <template #dropdown>
            <el-dropdown-menu>
            <!-- has login -->
            <template v-if="isLoggedIn">
                <el-dropdown-item disabled>{{ userInfo.username }}</el-dropdown-item>
                <el-dropdown-item divided command="logout">Logout</el-dropdown-item>
            </template>
            <!-- not login -->
            <template v-else>
                <el-dropdown-item command="login">Login</el-dropdown-item>
            </template>
            </el-dropdown-menu>
        </template>
    </el-dropdown>



    <button class="drive_btn" @click="goToPersonal"> personal drive </button>
    <button class="drive_btn" @click="goToGallery"> gallery drive </button>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { request } from '@api'
import defaultAvatar from '@/assets/default-avatar.svg'

const router = useRouter()

const userInfo = ref(null)

onMounted(async () => {
  const token = localStorage.getItem('token')
  if (!token) return
  try {
    const res = await request('/api/me')
    userInfo.value = res.data
  } catch {
    userInfo.value = null
  }
})

const isLoggedIn = computed(() => !!userInfo.value)

const avatar = computed(() => userInfo.value?.avatar || defaultAvatar)

function handleCommand(cmd) {
  if (cmd === 'login') {
    router.push('/login')
  }
  if (cmd === 'logout') {
    localStorage.removeItem('token')
    userInfo.value = null
  }
}
</script>
