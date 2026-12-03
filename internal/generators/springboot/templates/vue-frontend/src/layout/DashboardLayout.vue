<script setup lang="ts">
import { ref } from 'vue';
import { useRouter } from 'vue-router';
import { useAuth } from '../composables/useAuth';
import { APP_TITLE } from '../config/app';
import UserAvatar from '../components/UserAvatar.vue';

interface NavItem {
  label: string;
  icon: string;
  path: string;
}

const navItems: NavItem[] = [
  { label: 'Dashboard', icon: 'fa-home', path: '/dashboard' },
  { label: 'My Profile', icon: 'fa-user', path: '/dashboard/profile' },
];

const navItemClass =
  'flex items-center gap-3 px-3 py-2 rounded-lg transition-colors duration-200 no-underline focus-visible:outline-2 focus-visible:outline-purple-600 focus-visible:outline-offset-2';

const { user, logout } = useAuth();
const router = useRouter();
const isUserMenuOpen = ref(false);

const closeUserMenu = () => {
  isUserMenuOpen.value = false;
};

const handleLogout = () => {
  closeUserMenu();
  logout();
  void router.push('/');
};
</script>

<template>
  <div class="flex flex-col h-screen overflow-hidden">
    <header
      class="shrink-0 h-16 bg-white border-b border-gray-200 flex items-center justify-between px-6 z-50"
      role="banner"
    >
      <RouterLink to="/dashboard" class="flex items-center gap-3 no-underline">
        <i class="fas fa-cube text-purple-600 text-xl" aria-hidden="true"></i>
        <span class="text-xl font-semibold text-gray-900">{{ APP_TITLE }}</span>
      </RouterLink>

      <div class="relative">
        <button
          type="button"
          :aria-expanded="isUserMenuOpen"
          aria-haspopup="true"
          aria-label="User menu"
          class="flex items-center gap-2 px-3 py-2 rounded-lg text-gray-700 hover:bg-gray-50 transition-colors duration-200 focus-visible:outline-2 focus-visible:outline-purple-600 focus-visible:outline-offset-2"
          @click="isUserMenuOpen = !isUserMenuOpen"
        >
          <UserAvatar :full-name="user?.name" size="sm" aria-label="User avatar" />
          <span class="text-sm font-medium hidden sm:block">{{ user?.name }}</span>
          <i
            :class="[
              'fas fa-chevron-down text-xs text-gray-400 transition-transform duration-200',
              { 'rotate-180': isUserMenuOpen },
            ]"
            aria-hidden="true"
          ></i>
        </button>

        <template v-if="isUserMenuOpen">
          <div class="fixed inset-0 z-10" aria-hidden="true" @click="closeUserMenu"></div>
          <div
            role="menu"
            class="absolute right-0 top-full mt-1 w-52 bg-white border border-gray-200 rounded-lg shadow-lg z-20 py-1"
          >
            <div class="px-4 py-2 border-b border-gray-100">
              <p class="text-sm font-semibold text-gray-900 m-0 truncate">{{ user?.name }}</p>
              <p class="text-xs text-gray-500 m-0 truncate">{{ user?.email }}</p>
            </div>
            <RouterLink
              to="/dashboard/profile"
              role="menuitem"
              class="flex items-center gap-3 px-4 py-2 text-sm text-gray-700 hover:bg-gray-50 transition-colors duration-200 no-underline focus-visible:outline-2 focus-visible:outline-purple-600 focus-visible:outline-offset-2"
              @click="closeUserMenu"
            >
              <i class="fas fa-user w-4 text-center text-gray-400" aria-hidden="true"></i>
              <span>My Profile</span>
            </RouterLink>
            <button
              type="button"
              role="menuitem"
              class="w-full flex items-center gap-3 px-4 py-2 text-sm text-red-600 hover:bg-red-50 transition-colors duration-200 border-0 bg-transparent cursor-pointer focus-visible:outline-2 focus-visible:outline-red-500 focus-visible:outline-offset-2"
              @click="handleLogout"
            >
              <i class="fas fa-sign-out-alt w-4 text-center" aria-hidden="true"></i>
              <span>Logout</span>
            </button>
          </div>
        </template>
      </div>
    </header>

    <div class="flex flex-1 overflow-hidden">
      <aside
        class="w-64 shrink-0 bg-white border-r border-gray-200 overflow-y-auto"
        role="navigation"
        aria-label="Dashboard navigation"
      >
        <nav class="py-4" aria-label="Main menu">
          <ul class="space-y-1 px-3 list-none m-0">
            <li v-for="item in navItems" :key="item.path">
              <RouterLink v-slot="{ href, navigate, isExactActive }" :to="item.path" custom>
                <a
                  :href="href"
                  :class="[
                    navItemClass,
                    isExactActive
                      ? 'bg-purple-50 text-purple-600'
                      : 'text-gray-700 hover:bg-gray-50',
                  ]"
                  :aria-current="isExactActive ? 'page' : undefined"
                  @click="navigate"
                >
                  <i :class="['fas', item.icon, 'w-5 text-center']" aria-hidden="true"></i>
                  <span class="font-medium">{{ item.label }}</span>
                </a>
              </RouterLink>
            </li>
          </ul>
        </nav>
      </aside>

      <main class="flex-1 overflow-y-auto bg-gray-50">
        <RouterView />
      </main>
    </div>
  </div>
</template>
