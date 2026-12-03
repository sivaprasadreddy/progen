<script setup lang="ts">
defineProps<{ id: string; message: string | null }>();
</script>

<template>
  <p v-if="message" :id="id" class="mt-2 text-sm text-red-600" role="alert">{{ message }}</p>
</template>
