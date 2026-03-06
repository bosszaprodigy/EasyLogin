import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import axios from 'axios'

const API_BASE = 'http://localhost:3000/api'

export const useAuthStore = defineStore('auth', () => {
  const token = ref(localStorage.getItem('token') || null)
  const user = ref(JSON.parse(localStorage.getItem('user') || 'null'))
  const loading = ref(false)
  const error = ref(null)

  const isAuthenticated = computed(() => !!token.value)

  function setAuth(authData) {
    token.value = authData.user.token
    user.value = authData.user
    localStorage.setItem('token', authData.user.token)
    localStorage.setItem('user', JSON.stringify(authData.user))
    axios.defaults.headers.common['Authorization'] = `Bearer ${authData.user.token}`
  }

  function clearAuth() {
    token.value = null
    user.value = null
    // localStorage.removeItem('token')
    localStorage.removeItem('user')
    delete axios.defaults.headers.common['Authorization']
  }

  if (token.value) {
    axios.defaults.headers.common['Authorization'] = `Bearer ${token.value}`
  }

  async function register(payload) {
    loading.value = true
    error.value = null
    try {
      const res = await axios.post(`${API_BASE}/register`, payload)
      setAuth(res.data)
      return { success: true, response: res.data }
    } catch (err) {
      error.value = err.response?.data?.error || 'Registration failed'
      return { success: false, message: error.value }
    } finally {
      loading.value = false
    }
  }

  async function login(payload) {
    loading.value = true
    error.value = null
    try {
      const res = await axios.post(`${API_BASE}/login`, payload)
      setAuth(res.data)
      return { success: true }
    } catch (err) {
      error.value = err.response?.data?.error || 'Login failed'
      return { success: false, message: error.value }
    } finally {
      loading.value = false
    }
  }

  function logout() {
    clearAuth()
  }

  return {
    token, user, loading, error, isAuthenticated,
    register, login, logout,
  }
})
