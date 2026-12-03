<script setup lang="ts">
/**
 * Text input with a leading Font Awesome icon and error-aware styling.
 * Other attributes and listeners (type, placeholder, @blur, ...) are passed to the input.
 */
defineOptions({ inheritAttrs: false });
defineProps<{ id: string; icon: string; error?: string | null }>();
const model = defineModel<string>({ default: '' });
</script>

<template>
  <div class="relative">
    <div class="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none">
      <i :class="['fas', icon, 'text-gray-400']" aria-hidden="true"></i>
    </div>
    <input
      :id="id"
      v-model="model"
      :class="[
        'block w-full pl-10 pr-3 py-3 border-2 rounded-lg text-gray-900 placeholder-gray-400 focus:outline-none focus:ring-2 focus:ring-indigo-500 focus:border-transparent transition-all',
        error ? 'border-red-300' : 'border-gray-300',
      ]"
      aria-required="true"
      :aria-invalid="error ? 'true' : 'false'"
      :aria-describedby="error ? `${id}-error` : undefined"
      v-bind="$attrs"
    />
  </div>
</template>
