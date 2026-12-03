<script setup lang="ts">
export type AlertType = 'success' | 'error' | 'warning' | 'info';

withDefaults(defineProps<{ type: AlertType; message: string; dismissible?: boolean }>(), {
  dismissible: false,
});
defineEmits<{ dismiss: [] }>();

const alertClasses: Record<AlertType, string> = {
  success: 'bg-green-50 border-green-200',
  error: 'bg-red-50 border-red-200',
  warning: 'bg-yellow-50 border-yellow-200',
  info: 'bg-blue-50 border-blue-200',
};

const iconClasses: Record<AlertType, string> = {
  success: 'fa-check-circle text-green-500',
  error: 'fa-exclamation-circle text-red-500',
  warning: 'fa-exclamation-triangle text-yellow-500',
  info: 'fa-info-circle text-blue-500',
};

const textClasses: Record<AlertType, string> = {
  success: 'text-green-800',
  error: 'text-red-800',
  warning: 'text-yellow-800',
  info: 'text-blue-800',
};
</script>

<template>
  <div :class="['block border-2 rounded-lg p-4', alertClasses[type]]" role="alert">
    <div class="flex items-center justify-between">
      <div class="flex items-center flex-1">
        <i :class="['fas', iconClasses[type]]" aria-hidden="true"></i>
        <p :class="['text-sm m-0 ml-3', textClasses[type]]">{{ message }}</p>
      </div>
      <button
        v-if="dismissible"
        type="button"
        class="ml-4 text-gray-400 hover:text-gray-600 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-gray-500 rounded"
        aria-label="Dismiss alert"
        @click="$emit('dismiss')"
      >
        <i class="fas fa-times" aria-hidden="true"></i>
      </button>
    </div>
  </div>
</template>
