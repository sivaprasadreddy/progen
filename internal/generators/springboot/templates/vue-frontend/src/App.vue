<script setup lang="ts">
import { useAuthNavigation } from './composables/useAuthNavigation';

useAuthNavigation();
</script>

<template>
  <RouterView />
</template>
