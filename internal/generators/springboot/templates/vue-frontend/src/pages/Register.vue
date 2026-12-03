<script setup lang="ts">
import { computed, ref } from 'vue';
import { useRouter } from 'vue-router';
import { useAuth } from '../composables/useAuth';
import { useForm } from '../composables/useForm';
import { Validators } from '../utils/validators';
import { HttpError } from '../api/httpClient';
import type { RegisterRequest } from '../models/auth';
import IconInput from '../components/IconInput.vue';
import PasswordInput from '../components/PasswordInput.vue';
import FieldError from '../components/FieldError.vue';

type RegisterFormValues = {
  name: string;
  email: string;
  password: string;
  confirmPassword: string;
};

const passwordMatchValidator = (values: RegisterFormValues) =>
  values.password === values.confirmPassword ? null : { passwordMismatch: true };

const { register, login } = useAuth();
const router = useRouter();
const isLoading = ref(false);
const errorMessage = ref<string | null>(null);

const { values, isValid, touch, markAllAsTouched, getFieldError, getFormError } =
  useForm<RegisterFormValues>({
    initialValues: { name: '', email: '', password: '', confirmPassword: '' },
    validators: {
      name: [Validators.required, Validators.minLength(2)],
      email: [Validators.required, Validators.email],
      password: [Validators.required, Validators.minLength(4)],
      confirmPassword: [Validators.required],
    },
    formValidator: passwordMatchValidator,
  });

const nameError = computed(() => getFieldError('name'));
const emailError = computed(() => getFieldError('email'));
const passwordError = computed(() => getFieldError('password'));
const confirmPasswordError = computed(
  () => getFieldError('confirmPassword') ?? getFormError('passwordMismatch'),
);

const handleSubmit = async () => {
  if (!isValid.value) {
    markAllAsTouched();
    return;
  }

  isLoading.value = true;
  errorMessage.value = null;

  const { name, email, password } = values.value;
  const registerData: RegisterRequest = { name, email, password };

  try {
    await register(registerData);
  } catch (error) {
    isLoading.value = false;
    const status = error instanceof HttpError ? error.status : -1;
    if (status === 400) {
      errorMessage.value = 'Invalid registration data. Please check your inputs.';
    } else if (status === 409) {
      errorMessage.value = 'Email already exists. Please try another.';
    } else if (status === 0) {
      errorMessage.value = 'Unable to connect to the server. Please check your connection.';
    } else {
      errorMessage.value = 'An error occurred during registration. Please try again later.';
    }
    console.error('Registration error:', error);
    return;
  }

  // Auto-login after registration; fall back to the login page if it fails.
  try {
    await login(email, password);
    await router.replace('/');
  } catch {
    await router.push('/login');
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
          <h1 class="text-3xl font-bold text-gray-900 mb-2">Create Account</h1>
        </div>

        <div
          v-if="errorMessage"
          class="bg-red-50 border-2 border-red-200 rounded-lg p-4 mb-6"
          role="alert"
          aria-live="polite"
        >
          <div class="flex items-start">
            <i class="fas fa-exclamation-circle text-red-500 mt-0.5 mr-3" aria-hidden="true"></i>
            <p class="text-sm text-red-800 m-0">{{ errorMessage }}</p>
          </div>
        </div>

        <form novalidate @submit.prevent="handleSubmit">
          <div class="mb-5">
            <label for="name" class="block text-sm font-semibold text-gray-700 mb-2">
              Full Name
            </label>
            <IconInput
              id="name"
              v-model="values.name"
              type="text"
              name="name"
              icon="fa-user"
              placeholder="John Doe"
              :error="nameError"
              @blur="touch('name')"
            />
            <FieldError id="name-error" :message="nameError" />
          </div>

          <div class="mb-5">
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

          <div class="mb-5">
            <label for="password" class="block text-sm font-semibold text-gray-700 mb-2">
              Password
            </label>
            <PasswordInput
              id="password"
              v-model="values.password"
              name="password"
              placeholder="Create a password"
              :error="passwordError"
              @blur="touch('password')"
            />
            <FieldError id="password-error" :message="passwordError" />
          </div>

          <div class="mb-6">
            <label for="confirmPassword" class="block text-sm font-semibold text-gray-700 mb-2">
              Confirm Password
            </label>
            <PasswordInput
              id="confirmPassword"
              v-model="values.confirmPassword"
              name="confirmPassword"
              placeholder="Confirm your password"
              :error="confirmPasswordError"
              @blur="touch('confirmPassword')"
            />
            <FieldError id="confirmPassword-error" :message="confirmPasswordError" />
          </div>

          <button
            type="submit"
            :disabled="isLoading"
            :aria-busy="isLoading"
            class="w-full bg-gradient-to-r from-indigo-600 to-purple-600 text-white font-semibold py-3 px-4 rounded-lg transition-all duration-300 hover:from-indigo-700 hover:to-purple-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500 disabled:opacity-50 disabled:cursor-not-allowed shadow-lg hover:shadow-xl transform hover:-translate-y-0.5"
          >
            <span v-if="isLoading" class="flex items-center justify-center">
              <i class="fas fa-spinner fa-spin mr-2" aria-hidden="true"></i>
              Creating account...
            </span>
            <span v-else>Create Account</span>
          </button>
        </form>

        <div class="mt-8 text-center">
          <p class="text-sm text-gray-600">
            Already have an account?
            <RouterLink
              to="/login"
              class="font-semibold text-indigo-600 hover:text-indigo-500 transition-colors no-underline ml-1"
            >
              Sign in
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
