<script setup lang="ts">
import { ref } from 'vue';
import { useRouter } from 'vue-router';
import { useAuth } from '../composables/useAuth';
import { useClickOutside } from '../composables/useClickOutside';
import { APP_TITLE } from '../config/app';
import UserAvatar from './UserAvatar.vue';

const navLinkClass =
  'text-gray-300 no-underline font-medium px-4 py-2 rounded-md transition-all duration-300 hover:text-white hover:bg-white/10 focus-visible:outline-2 focus-visible:outline-blue-400 focus-visible:outline-offset-2';
const activeNavLinkClass = 'bg-blue-400/20 text-white';

const { user, isAuthenticated, logout } = useAuth();
const router = useRouter();
const isDropdownOpen = ref(false);
const navRef = ref<HTMLElement | null>(null);

const closeDropdown = () => {
  isDropdownOpen.value = false;
};
useClickOutside(navRef, closeDropdown, isDropdownOpen);

const handleLogout = () => {
  logout();
  closeDropdown();
  void router.push('/');
};
</script>

<template>
  <nav
    ref="navRef"
    class="bg-gray-900 text-white shadow-md sticky top-0 z-50"
    role="navigation"
    aria-label="Main navigation"
  >
    <div
      class="max-w-7xl mx-auto px-4 flex flex-col md:flex-row justify-between items-center h-auto md:h-16 py-4 md:py-0 gap-4 md:gap-0"
    >
      <div class="flex items-center">
        <RouterLink
          to="/"
          class="text-2xl font-bold text-white hover:text-blue-400 transition-colors duration-300 focus-visible:outline-2 focus-visible:outline-blue-400 focus-visible:outline-offset-4 rounded no-underline"
          aria-label="Home"
        >
          <span class="bg-linear-to-r from-blue-400 to-purple-400 bg-clip-text text-transparent">
            {{ APP_TITLE }}
          </span>
        </RouterLink>
      </div>

      <ul
        class="flex flex-wrap justify-center items-center gap-4 md:gap-8 list-none m-0 p-0"
        role="menubar"
      >
        <li role="none">
          <RouterLink
            to="/"
            :class="navLinkClass"
            :exact-active-class="activeNavLinkClass"
            role="menuitem"
          >
            Home
          </RouterLink>
        </li>

        <template v-if="isAuthenticated">
          <li role="none">
            <RouterLink
              to="/dashboard"
              :class="navLinkClass"
              :active-class="activeNavLinkClass"
              role="menuitem"
            >
              Dashboard
            </RouterLink>
          </li>
          <li role="none" class="relative">
            <button
              type="button"
              class="flex items-center gap-2 text-gray-300 font-medium px-2 py-2 rounded-md transition-all duration-300 hover:text-white hover:bg-white/10 focus-visible:outline-2 focus-visible:outline-blue-400 focus-visible:outline-offset-2"
              :aria-expanded="isDropdownOpen"
              aria-haspopup="true"
              aria-label="User menu"
              @click="isDropdownOpen = !isDropdownOpen"
            >
              <UserAvatar :full-name="user?.name" size="sm" aria-label="User menu avatar" />
              <span class="text-sm">{{ user?.name }}</span>
              <i class="fas fa-chevron-down text-xs" aria-hidden="true"></i>
            </button>

            <div
              v-if="isDropdownOpen"
              class="absolute right-0 mt-2 w-48 bg-white rounded-lg shadow-lg py-2 z-50"
            >
              <div class="px-4 py-2 border-b border-gray-200">
                <p class="text-sm font-semibold text-gray-900 m-0">{{ user?.name }}</p>
                <p class="text-xs text-gray-500 m-0">{{ user?.email }}</p>
              </div>
              <RouterLink
                to="/dashboard/profile"
                class="block px-4 py-2 text-sm text-gray-700 hover:bg-gray-100 no-underline transition-colors duration-200"
                @click="closeDropdown"
              >
                <i class="fas fa-user mr-2" aria-hidden="true"></i>
                My Profile
              </RouterLink>
              <button
                type="button"
                class="w-full text-left px-4 py-2 text-sm text-red-600 hover:bg-gray-100 transition-colors duration-200 border-0 bg-transparent cursor-pointer"
                @click="handleLogout"
              >
                <i class="fas fa-sign-out-alt mr-2" aria-hidden="true"></i>
                Logout
              </button>
            </div>
          </li>
        </template>

        <template v-else>
          <li role="none">
            <RouterLink
              to="/login"
              :class="navLinkClass"
              :active-class="activeNavLinkClass"
              role="menuitem"
            >
              Login
            </RouterLink>
          </li>
          <li role="none">
            <RouterLink
              to="/register"
              :class="navLinkClass"
              :active-class="activeNavLinkClass"
              role="menuitem"
            >
              Register
            </RouterLink>
          </li>
        </template>
      </ul>
    </div>
  </nav>
</template>
