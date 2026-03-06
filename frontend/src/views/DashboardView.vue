<template>
    <v-container class="container">
      <v-card class="glass-card pa-8 pa-sm-10" rounded="xl">
        Welcome User: {{ showName }}
      </v-card>
    </v-container>
</template>

<script setup>
import { ref } from 'vue'

const showName = ref('')

const user = JSON.parse(localStorage.getItem('user'))
showName.value = user?.user?.username || ''
</script>
<style scoped>
.container {
  display: flex;
  justify-content: center;
  align-items: center;
}
</style>
