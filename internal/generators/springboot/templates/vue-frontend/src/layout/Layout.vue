<script setup lang="ts">
import Navbar from '../components/Navbar.vue';
</script>

<template>
  <div class="flex flex-col min-h-screen">
    <Navbar />
    <main class="flex-1 w-full">
      <RouterView />
    </main>
  </div>
</template>
