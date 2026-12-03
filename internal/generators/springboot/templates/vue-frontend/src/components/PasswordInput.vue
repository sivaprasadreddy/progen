<script setup lang="ts">
import { ref } from 'vue';

/**
 * Password field with a lock icon and a show/hide toggle button.
 * Other attributes and listeners (placeholder, @blur, ...) are passed to the input.
 */
defineOptions({ inheritAttrs: false });
defineProps<{ id: string; error?: string | null }>();
const model = defineModel<string>({ default: '' });
const showPassword = ref(false);
</script>

<template>
  <div class="relative">
    <div class="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none">
      <i class="fas fa-lock text-gray-400" aria-hidden="true"></i>
    </div>
    <input
      :id="id"
      v-model="model"
      :type="showPassword ? 'text' : 'password'"
      :class="[
        'block w-full pl-10 pr-12 py-3 border-2 rounded-lg text-gray-900 placeholder-gray-400 focus:outline-none focus:ring-2 focus:ring-indigo-500 focus:border-transparent transition-all',
        error ? 'border-red-300' : 'border-gray-300',
      ]"
      aria-required="true"
      :aria-invalid="error ? 'true' : 'false'"
      :aria-describedby="error ? `${id}-error` : undefined"
      v-bind="$attrs"
    />
    <button
      type="button"
      class="absolute inset-y-0 right-0 pr-3 flex items-center text-gray-400 hover:text-gray-600 focus:outline-none focus:text-gray-600"
      :aria-label="showPassword ? 'Hide password' : 'Show password'"
      @click="showPassword = !showPassword"
    >
      <i :class="showPassword ? 'fas fa-eye-slash' : 'fas fa-eye'" aria-hidden="true"></i>
    </button>
  </div>
</template>
