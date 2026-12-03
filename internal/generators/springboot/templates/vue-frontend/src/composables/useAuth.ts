import { computed, shallowRef } from 'vue';
import { authStore } from '../services/authStore';
import { authService } from '../services/authService';

// A single reactive mirror of the framework-agnostic auth store, shared by all components.
const state = shallowRef(authStore.getState());
authStore.subscribe(() => {
  state.value = authStore.getState();
});

const user = computed(() => state.value.user);
const isAuthenticated = computed(
  () => state.value.user !== null && state.value.accessToken !== null,
);

/**
 * Exposes the current authentication state and auth actions to components.
 */
export function useAuth() {
  return {
    user,
    isAuthenticated,
    login: authService.login,
    register: authService.register,
    logout: authService.logout,
  };
}
