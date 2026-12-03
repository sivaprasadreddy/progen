<script setup lang="ts">
import { computed } from 'vue';
import { getPageNumbers } from '../utils/pagination';

/**
 * Display variant for the pagination component.
 * - 'default': Simple pagination without background wrapper
 * - 'card': Pagination wrapped in a white card with shadow
 */
export type PaginationVariant = 'default' | 'card';

/**
 * Reusable pagination component for navigating through pages.
 * Supports previous/next buttons, page number buttons with ellipsis, and page info display.
 */
const props = withDefaults(
  defineProps<{
    /** Current page number (1-indexed). */
    currentPage: number;
    /** Total number of pages. */
    totalPages: number;
    /** Whether to show the page info text (e.g., "Page 1 of 10"). Default: true */
    showPageInfo?: boolean;
    /** Visual variant of the pagination component. Default: 'default' */
    variant?: PaginationVariant;
  }>(),
  { showPageInfo: true, variant: 'default' },
);

/** Emitted with the new page number (1-indexed) when the user navigates. */
const emit = defineEmits<{ pageChange: [page: number] }>();

const pageNumbers = computed(() => getPageNumbers(props.currentPage, props.totalPages));

function goToPage(page: number) {
  if (page >= 1 && page <= props.totalPages && page !== props.currentPage) {
    emit('pageChange', page);
  }
}
</script>

<template>
  <div v-if="totalPages > 1" :class="{ 'bg-white rounded-lg shadow-md p-4': variant === 'card' }">
    <div class="flex justify-center items-center gap-2">
      <button
        type="button"
        :disabled="currentPage === 1"
        class="px-4 py-2 border border-gray-300 rounded-lg hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
        aria-label="Previous page"
        @click="goToPage(currentPage - 1)"
      >
        Previous
      </button>

      <div class="flex gap-1">
        <template
          v-for="(pageNum, index) in pageNumbers"
          :key="pageNum === -1 ? `ellipsis-${index}` : pageNum"
        >
          <span v-if="pageNum === -1" class="px-3 py-2 text-gray-500">...</span>
          <button
            v-else
            type="button"
            :class="[
              'px-4 py-2 border border-gray-300 rounded-lg transition-colors',
              pageNum === currentPage ? 'bg-blue-600 text-white' : 'hover:bg-gray-50',
            ]"
            :aria-label="`Go to page ${pageNum}`"
            :aria-current="pageNum === currentPage ? 'page' : undefined"
            @click="goToPage(pageNum)"
          >
            {{ pageNum }}
          </button>
        </template>
      </div>

      <button
        type="button"
        :disabled="currentPage === totalPages"
        class="px-4 py-2 border border-gray-300 rounded-lg hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
        aria-label="Next page"
        @click="goToPage(currentPage + 1)"
      >
        Next
      </button>
    </div>

    <div v-if="showPageInfo" class="text-center mt-4 text-sm text-gray-600">
      Page {{ currentPage }} of {{ totalPages }}
    </div>
  </div>
</template>
