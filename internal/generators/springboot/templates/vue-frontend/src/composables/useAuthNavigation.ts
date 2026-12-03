import { onBeforeUnmount, onMounted } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { authStore } from '../services/authStore';

/**
 * Redirects to the login page (preserving the current URL as `returnUrl`)
 * when the session expires and the access token cannot be refreshed.
 */
export function useAuthNavigation(): void {
  const router = useRouter();
  const route = useRoute();
  let unsubscribe: (() => void) | undefined;

  onMounted(() => {
    unsubscribe = authStore.onSessionExpired(() => {
      void router.replace({ path: '/login', query: { returnUrl: route.fullPath } });
    });
  });
  onBeforeUnmount(() => unsubscribe?.());
}
