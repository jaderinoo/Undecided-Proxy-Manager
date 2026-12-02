import '@mdi/font/css/materialdesignicons.css';
import { createPinia } from 'pinia';
import { createApp } from 'vue';
import { createRouter, createWebHistory } from 'vue-router';
import { createVuetify } from 'vuetify';
import * as components from 'vuetify/components';
import * as directives from 'vuetify/directives';
import { aliases, mdi } from 'vuetify/iconsets/mdi';
import 'vuetify/styles';
import App from './App.vue';
import CertificatesPage from './pages/CertificatesPage.vue';
import ContainersPage from './pages/ContainersPage.vue';
import Dashboard from './pages/Dashboard.vue';
import DNSPage from './pages/DNSPage.vue';
import LoginPage from './pages/LoginPage.vue';
import ProxiesPage from './pages/ProxiesPage.vue';
import SettingsPage from './pages/SettingsPage.vue';
import { apiService } from './services/api';
import { useAuthStore } from './stores/auth';
import './styles/main.scss';

// Vuetify configuration
const vuetify = createVuetify({
  components,
  directives,
  icons: {
    defaultSet: 'mdi',
    aliases,
    sets: {
      mdi,
    },
  },
  theme: {
    defaultTheme: 'light',
    themes: {
      light: {
        colors: {
          primary: '#1976D2',
          secondary: '#424242',
          accent: '#82B1FF',
          error: '#FF5252',
          info: '#2196F3',
          success: '#4CAF50',
          warning: '#FFC107',
          surface: '#FFFFFF',
          background: '#FAFAFA',
          'on-primary': '#FFFFFF',
          'on-secondary': '#FFFFFF',
          'on-surface': '#212121',
          'on-background': '#212121',
        },
      },
      dark: {
        colors: {
          primary: '#64B5F6',
          secondary: '#B0BEC5',
          accent: '#1976D2',
          error: '#EF5350',
          info: '#29B6F6',
          success: '#66BB6A',
          warning: '#FFB74D',
          surface: '#303030',
          background: '#121212',
          'on-primary': '#000000',
          'on-secondary': '#000000',
          'on-surface': '#FFFFFF',
          'on-background': '#FFFFFF',
        },
      },
    },
  },
});

// Router configuration
const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/login',
      name: 'Login',
      component: LoginPage,
      meta: { requiresGuest: true },
    },
    {
      path: '/',
      name: 'Dashboard',
      component: Dashboard,
      meta: { requiresAuth: true, title: 'Dashboard' },
    },
    {
      path: '/dashboard',
      redirect: '/',
    },
    {
      path: '/proxies',
      name: 'Proxies',
      component: ProxiesPage,
      meta: { requiresAuth: true, title: 'Proxies' },
    },
    {
      path: '/certificates',
      name: 'Certificates',
      component: CertificatesPage,
      meta: { requiresAuth: true, title: 'Certificates' },
    },
    {
      path: '/containers',
      name: 'Containers',
      component: ContainersPage,
      meta: { requiresAuth: true, title: 'Containers' },
    },
    {
      path: '/dns',
      name: 'DNS',
      component: DNSPage,
      meta: { requiresAuth: true, title: 'DNS' },
    },
    {
      path: '/settings',
      name: 'Settings',
      component: SettingsPage,
      meta: { requiresAuth: true, title: 'Settings' },
    },
  ],
});

const pinia = createPinia();

const app = createApp(App);
app.use(pinia);
app.use(vuetify);
app.use(router);

const authStore = useAuthStore();
authStore.initializeAuth();

const redirectToLoginIfNeeded = () => {
  if (router.currentRoute.value.path !== '/login') {
    router.push('/login');
  }
};

apiService.setUnauthorizedHandler(() => {
  authStore.logout();
  redirectToLoginIfNeeded();
});

// A tab left open across a token's expiry never triggers router.beforeEach
// (no navigation happens) and may never make another API call either, so
// nothing would otherwise notice the session went stale. Proactively check
// the token's local expiry on an interval and whenever the tab regains
// focus, so an expired session gets kicked back to the login page even if
// the user never clicks anything.
const checkSessionExpiry = () => {
  if (authStore.logoutIfExpired()) {
    redirectToLoginIfNeeded();
  }
};

setInterval(checkSessionExpiry, 60_000);
document.addEventListener('visibilitychange', () => {
  if (!document.hidden) {
    checkSessionExpiry();
  }
});
window.addEventListener('focus', checkSessionExpiry);

router.beforeEach(async (to, _from, next) => {
  if (to.meta.requiresAuth) {
    if (!authStore.isAuthenticated) {
      next('/login');
      return;
    }

    const valid = await authStore.validateSession();
    if (!valid) {
      next('/login');
      return;
    }
  } else if (to.meta.requiresGuest && authStore.isAuthenticated) {
    const valid = await authStore.validateSession();
    if (valid) {
      next('/');
      return;
    }
  }

  next();
});

app.mount('#app');
