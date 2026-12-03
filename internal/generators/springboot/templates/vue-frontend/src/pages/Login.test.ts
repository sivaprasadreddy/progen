import { fireEvent, render, screen } from '@testing-library/vue';
import { createMemoryHistory } from 'vue-router';
import { createAppRouter } from '../router';
import Login from './Login.vue';

async function renderLogin() {
  const router = createAppRouter(createMemoryHistory());
  await router.push('/login');
  await router.isReady();
  return render(Login, { global: { plugins: [router] } });
}

describe('Login', () => {
  it('shows validation errors when submitting an empty form', async () => {
    await renderLogin();

    await fireEvent.click(screen.getByRole('button', { name: /sign in/i }));

    expect(await screen.findByText('Email is required.')).toBeInTheDocument();
    expect(screen.getByText('Password is required.')).toBeInTheDocument();
  });

  it('shows an email format error', async () => {
    await renderLogin();

    const email = screen.getByLabelText('Email Address');
    await fireEvent.update(email, 'not-an-email');
    await fireEvent.blur(email);

    expect(await screen.findByText('Please enter a valid email address.')).toBeInTheDocument();
  });
});
