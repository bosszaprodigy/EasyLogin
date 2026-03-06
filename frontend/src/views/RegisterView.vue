<template>
  <div class="auth-page noise-bg">

    <v-container class="auth-card px-4" style="max-width:520px">
      <v-card class="glass-card pa-8 pa-sm-10" rounded="xl">
        <div class="text-center mb-6">
          <h1 class="text-h4 font-weight-bold syne mb-1" style="background:linear-gradient(135deg,#f76a8a,#7c6af7);-webkit-background-clip:text;-webkit-text-fill-color:transparent;background-clip:text">
            Create account
          </h1>
          <!-- <p class="text-medium-emphasis text-body-2">Join us today</p> -->
        </div>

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

        <v-alert
          v-if="successMsg"
          type="success"
          variant="tonal"
          rounded="lg"
          class="mb-5"
        >
          {{ successMsg }}
        </v-alert>

        <v-form @submit.prevent="handleRegister" ref="formRef">

          <div class="mb-3">
            <label class="text-caption text-medium-emphasis font-weight-medium syne mb-1 d-block" style="letter-spacing:0.08em;text-transform:uppercase">Username</label>
            <v-text-field
              v-model="form.username"
              prepend-inner-icon="mdi-at"
              :rules="usernameRules"
              required
              color="primary"
            />
          </div>

          <div class="mb-6">
            <label class="text-caption text-medium-emphasis font-weight-medium syne mb-1 d-block" style="letter-spacing:0.08em;text-transform:uppercase">Password</label>
            <v-text-field
              v-model="form.password"
              type="password"
              :rules="passRules"
              required
              color="primary"
            />

            <label class="text-caption text-medium-emphasis font-weight-medium syne mb-1 d-block" style="letter-spacing:0.08em;text-transform:uppercase">Confirm Password</label>
            <v-text-field
              v-model="form.confirmPassword"
              type="password"
              :rules="confirmPassRules"
              required
              color="primary"
            />
          </div>

          <v-btn
            type="submit"
            block
            size="large"
            :loading="authStore.loading"
            class="mb-5 syne font-weight-bold text-white"
            color="white"
            style="letter-spacing:0.05em;background:linear-gradient(135deg,#f76a8a,#7c6af7)"
          >
            Create Account
          </v-btn>
        </v-form>

        <v-divider class="mb-5 opacity-20" />

        <p class="text-center text-body-2 text-medium-emphasis">
          Already have an account?
          <RouterLink to="/login" class="font-weight-bold" style="color:#7c6af7;text-decoration:none">
            Sign in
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
import Swal from 'sweetalert2'

const router = useRouter()
const authStore = useAuthStore()
const formRef = ref(null)
const errorMsg = ref('')
const successMsg = ref('')

const form = reactive({
  username: '', password: '', confirmPassword: ''
})


const usernameRules = [
  v => !!v || 'Username is required',
  v => v.length >= 3 || 'At least 3 characters'
]
const passRules = [
  v => !!v || 'Password is required',
  v => v.length >= 8 || 'At least 8 characters'
]

const confirmPassRules = [
  v => !!v || 'Confirm Password is required',
  v => v.length >= 8 || 'At least 8 characters',
  v => v === form.password || 'Passwords do not match.'
]



async function handleRegister() {
  const { valid } = await formRef.value.validate()
  if (!valid) return
  delete form.confirmPassword
  const result = await authStore.register(form)
  if (result.success) {
    Swal.fire({
      title: result.response.message,
      icon: "success"
    }).then((result) => {
      if (result.isConfirmed) {
        router.push('/login')
      }
    });
  } else {
    errorMsg.value = result.message
  }
}
</script>
