<template>
  <div>
    <input
      class="loginBox"
      type="password"
      v-model="passwd"
      @keyup.enter="handleLogin"
    />
    <button class="login_button" :disabled="loading" @click="handleLogin">
      {{ loading ? 'Logging in...' : 'Login' }}
    </button>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import request from '@/api'

const router = useRouter()
const passwd = ref('')
const loading = ref(false)

async function handleLogin() {
  if (loading.value) return
  loading.value = true
  try {
    const res = await request('/api/login', {
      method: 'POST',
      body: JSON.stringify({ password: passwd.value }),
    })

    const { token } = res
    localStorage.setItem('token', token)
    router.back()
  } catch (err) {
    alert('Login failed')
    console.error(err)
  } finally {
    loading.value = false
  }
}
</script>
