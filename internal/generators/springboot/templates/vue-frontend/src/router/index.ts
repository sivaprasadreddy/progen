import {
  createRouter,
  createWebHistory,
  type RouteRecordRaw,
  type RouterHistory,
} from 'vue-router';
import { authStore } from '../services/authStore';

declare module 'vue-router' {
  interface RouteMeta {
    /** Redirects unauthenticated users to the login page, passing the requested URL as `returnUrl`. */
    requiresAuth?: boolean;
  }
}

export const routes: RouteRecordRaw[] = [
  {
    path: '/',
    component: () => import('../layout/Layout.vue'),
    children: [
      {
        path: '',
        component: () => import('../pages/Home.vue'),
        beforeEnter: () =>
          authStore.isAuthenticated() ? { path: '/dashboard', replace: true } : true,
      },
      { path: 'login', component: () => import('../pages/Login.vue') },
      { path: 'register', component: () => import('../pages/Register.vue') },
    ],
  },
  {
    path: '/dashboard',
    component: () => import('../layout/DashboardLayout.vue'),
    meta: { requiresAuth: true },
    children: [
      { path: '', component: () => import('../pages/dashboard/DashboardHome.vue') },
      { path: 'profile', component: () => import('../pages/dashboard/Profile.vue') },
    ],
  },
  { path: '/:pathMatch(.*)*', redirect: '/' },
];

export function createAppRouter(history: RouterHistory = createWebHistory()) {
  const router = createRouter({ history, routes });
  router.beforeEach((to) => {
    if (to.matched.some((record) => record.meta.requiresAuth) && !authStore.isAuthenticated()) {
      return { path: '/login', query: { returnUrl: to.fullPath }, replace: true };
    }
    return true;
  });
  return router;
}
