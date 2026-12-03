<script setup lang="ts">
import { computed, ref } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { useAuth } from '../composables/useAuth';
import { useForm } from '../composables/useForm';
import { Validators } from '../utils/validators';
import { HttpError } from '../api/httpClient';
import { safeReturnUrl } from '../utils/navigation';
import Alert from '../components/Alert.vue';
import IconInput from '../components/IconInput.vue';
import PasswordInput from '../components/PasswordInput.vue';
import FieldError from '../components/FieldError.vue';

const { login } = useAuth();
const router = useRouter();
const route = useRoute();
const isLoading = ref(false);
const errorMessage = ref<string | null>(null);

const { values, isValid, touch, markAllAsTouched, getFieldError } = useForm({
  initialValues: { email: '', password: '' },
  validators: {
    email: [Validators.required, Validators.email],
    password: [Validators.required, Validators.minLength(4)],
  },
});

const emailError = computed(() => getFieldError('email'));
const passwordError = computed(() => getFieldError('password'));

const handleSubmit = async () => {
  if (!isValid.value) {
    markAllAsTouched();
    return;
  }

  isLoading.value = true;
  errorMessage.value = null;
  try {
    await login(values.value.email, values.value.password);
    const returnUrl = route.query.returnUrl;
    await router.replace(safeReturnUrl(typeof returnUrl === 'string' ? returnUrl : null));
  } catch (error) {
    const status = error instanceof HttpError ? error.status : -1;
    if (status === 401) {
      errorMessage.value = 'Invalid email or password. Please try again.';
    } else if (status === 0) {
      errorMessage.value = 'Unable to connect to the server. Please check your connection.';
    } else {
      errorMessage.value = 'An error occurred during login. Please try again later.';
    }
    console.error('Login error:', error);
  } finally {
    isLoading.value = false;
  }
};
</script>

<template>
  <div
    class="min-h-screen bg-gradient-to-br from-indigo-500 via-purple-500 to-pink-500 flex items-center justify-center py-12 px-4 sm:px-6 lg:px-8"
  >
    <div class="max-w-md w-full">
      <div class="bg-white rounded-2xl shadow-2xl p-8 md:p-10">
        <div class="text-center mb-8">
          <h1 class="text-3xl font-bold text-gray-900 mb-2">Welcome Back</h1>
          <p class="text-gray-600">Sign in to your account</p>
        </div>

        <div v-if="errorMessage" class="mb-6">
          <Alert type="error" :message="errorMessage" />
        </div>

        <form novalidate @submit.prevent="handleSubmit">
          <div class="mb-6">
            <label for="email" class="block text-sm font-semibold text-gray-700 mb-2">
              Email Address
            </label>
            <IconInput
              id="email"
              v-model="values.email"
              type="email"
              name="email"
              icon="fa-envelope"
              placeholder="you@example.com"
              :error="emailError"
              @blur="touch('email')"
            />
            <FieldError id="email-error" :message="emailError" />
          </div>

          <div class="mb-6">
            <label for="password" class="block text-sm font-semibold text-gray-700 mb-2">
              Password
            </label>
            <PasswordInput
              id="password"
              v-model="values.password"
              name="password"
              placeholder="Enter your password"
              :error="passwordError"
              @blur="touch('password')"
            />
            <FieldError id="password-error" :message="passwordError" />
          </div>

          <button
            type="submit"
            :disabled="isLoading"
            :aria-busy="isLoading"
            class="w-full bg-gradient-to-r from-indigo-600 to-purple-600 text-white font-semibold py-3 px-4 rounded-lg transition-all duration-300 hover:from-indigo-700 hover:to-purple-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500 disabled:opacity-50 disabled:cursor-not-allowed shadow-lg hover:shadow-xl transform hover:-translate-y-0.5"
          >
            <span v-if="isLoading" class="flex items-center justify-center">
              <i class="fas fa-spinner fa-spin mr-2" aria-hidden="true"></i>
              Signing in...
            </span>
            <span v-else>Sign In</span>
          </button>
        </form>

        <div class="mt-8 text-center">
          <p class="text-sm text-gray-600">
            Don't have an account?
            <RouterLink
              to="/register"
              class="font-semibold text-indigo-600 hover:text-indigo-500 transition-colors no-underline ml-1"
            >
              Sign up now
            </RouterLink>
          </p>
        </div>
      </div>

      <div class="mt-6 text-center">
        <RouterLink
          to="/"
          class="text-white hover:text-gray-200 transition-colors no-underline flex items-center justify-center gap-2"
        >
          <i class="fas fa-arrow-left" aria-hidden="true"></i>
          Back to Home
        </RouterLink>
      </div>
    </div>
  </div>
</template>
