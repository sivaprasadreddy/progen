import { render, screen } from '@testing-library/vue';
import { createMemoryHistory } from 'vue-router';
import App from './App.vue';
import { createAppRouter } from './router';
import { authStore } from './services/authStore';

async function renderAt(path: string) {
  const router = createAppRouter(createMemoryHistory());
  await router.push(path);
  await router.isReady();
  return render(App, { global: { plugins: [router] } });
}

describe('App', () => {
  beforeEach(() => {
    authStore.clear();
  });

  it('renders the home page for guests', async () => {
    await renderAt('/');
    expect(await screen.findByRole('heading', { name: /welcome guest/i })).toBeInTheDocument();
    expect(screen.getByRole('menuitem', { name: 'Login' })).toBeInTheDocument();
    expect(screen.getByRole('menuitem', { name: 'Register' })).toBeInTheDocument();
  });

  it('redirects unauthenticated users from the dashboard to login', async () => {
    await renderAt('/dashboard');
    expect(await screen.findByRole('heading', { name: /welcome back/i })).toBeInTheDocument();
  });

  it('shows the dashboard for authenticated users', async () => {
    authStore.setAuthData(
      { name: 'John Doe', email: 'john@example.com', role: 'ROLE_USER' },
      'token',
    );
    await renderAt('/');
    expect(await screen.findByRole('heading', { name: 'Dashboard' })).toBeInTheDocument();
    expect(screen.getAllByText('John Doe').length).toBeGreaterThan(0);
  });
});
