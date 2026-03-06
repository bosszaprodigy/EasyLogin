<template>
  <div class="auth-page noise-bg" :style="bgStyle">
    <div class="auth-bg-orb auth-bg-orb-1"></div>
    <div class="auth-bg-orb auth-bg-orb-2"></div>

    <v-container class="auth-card px-4">
      <v-card class="glass-card pa-8 pa-sm-10" rounded="xl">
        <!-- Logo -->
        <div class="text-center mb-6">
          <div class="logo-icon float-anim">
            <v-icon color="white" size="28">mdi-shield-lock</v-icon>
          </div>
          <h1 class="text-h4 font-weight-bold syne gradient-text mb-1">Welcome EasyLogin</h1>
        </div>

        <!-- Error Alert -->
        <v-alert
          v-if="errorMsg"
          type="error"
          variant="tonal"
          rounded="lg"
          class="mb-5"
          closable
          @click:close="errorMsg = ''"
        >
          {{ errorMsg }}
        </v-alert>

        <!-- Form -->
        <v-form @submit.prevent="handleLogin" ref="formRef">
          <div class="mb-4">
            <label class="text-caption text-medium-emphasis font-weight-medium syne mb-1 d-block" style="letter-spacing:0.08em;text-transform:uppercase">username</label>
            <v-text-field
              v-model="form.username"
              required
              color="primary"
            />
          </div>

          <div class="mb-6">
            <label class="text-caption text-medium-emphasis font-weight-medium syne mb-1 d-block" style="letter-spacing:0.08em;text-transform:uppercase">Password</label>
            <v-text-field
              v-model="form.password"
              :type="showPass ? 'text' : 'password'"
              placeholder="Enter your password"
              prepend-inner-icon="mdi-lock-outline"
              :append-inner-icon="showPass ? 'mdi-eye-off' : 'mdi-eye'"
              @click:append-inner="showPass = !showPass"
              :rules="passRules"
              required
              color="primary"
            />
          </div>

          <v-btn
            type="submit"
            block
            size="large"
            color="primary"
            :loading="authStore.loading"
            class="mb-5 syne font-weight-bold"
            style="letter-spacing:0.05em"
          >
            <v-icon start>mdi-login</v-icon>
            Sign In
          </v-btn>
        </v-form>

        <v-divider class="mb-5 opacity-20" />

        <p class="text-center text-body-2 text-medium-emphasis">
          Don't have an account?
          <RouterLink to="/register" class="font-weight-bold" style="color:#7c6af7;text-decoration:none">
            Create New User
          </RouterLink>
        </p>
      </v-card>
    </v-container>
  </div>
</template>

<script setup>
import { ref, reactive } from 'vue'
import { useRouter, RouterLink } from 'vue-router'
import { useAuthStore } from '../stores/auth'

const router = useRouter()
const authStore = useAuthStore()
const formRef = ref(null)
const showPass = ref(false)
const errorMsg = ref('')

const form = reactive({ username: '', password: '' })

const bgStyle = {
  background: 'radial-gradient(ellipse at 20% 50%, rgba(124,106,247,0.08) 0%, transparent 60%), radial-gradient(ellipse at 80% 50%, rgba(247,106,138,0.06) 0%, transparent 60%)'
}

const passRules = [v => !!v || 'Password is required']

async function handleLogin() {
  const { valid } = await formRef.value.validate()
  if (!valid) return
  const result = await authStore.login(form)
  if (result.success) {
    router.push('/dashboard')
  } else {
    errorMsg.value = result.message
  }
}
</script>
