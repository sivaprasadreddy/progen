<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue';
import { userService } from '../../services/userService';
import { useForm } from '../../composables/useForm';
import { Validators } from '../../utils/validators';
import { HttpError } from '../../api/httpClient';
import type { UpdateUserRequest, UserProfile } from '../../models/user';
import UserAvatar from '../../components/UserAvatar.vue';

function formatDate(dateStr: string): string {
  return new Date(dateStr).toLocaleDateString('en-US', {
    year: 'numeric',
    month: 'long',
    day: 'numeric',
  });
}

const userProfile = ref<UserProfile | null>(null);
const isLoading = ref(true);
const isSaving = ref(false);
const isEditMode = ref(false);
const errorMessage = ref<string | null>(null);
const successMessage = ref<string | null>(null);
let successTimer: ReturnType<typeof setTimeout> | undefined;

const { values, isValid, touch, markAllAsTouched, reset, getFieldError } = useForm({
  initialValues: { name: '' },
  validators: { name: [Validators.required, Validators.minLength(2)] },
});

const nameError = computed(() => getFieldError('name'));

const loadProfile = async () => {
  isLoading.value = true;
  errorMessage.value = null;
  try {
    const profile = await userService.getUserProfile();
    userProfile.value = profile;
    reset({ name: profile.name });
  } catch (error) {
    errorMessage.value = 'Failed to load profile. Please try again.';
    console.error('Profile load error:', error);
  } finally {
    isLoading.value = false;
  }
};

onMounted(() => {
  void loadProfile();
});
onBeforeUnmount(() => clearTimeout(successTimer));

const enableEditMode = () => {
  isEditMode.value = true;
  successMessage.value = null;
  errorMessage.value = null;
};

const cancelEdit = () => {
  isEditMode.value = false;
  if (userProfile.value) {
    reset({ name: userProfile.value.name });
  }
  errorMessage.value = null;
};

const handleSubmit = async () => {
  if (!isValid.value) {
    markAllAsTouched();
    return;
  }
  if (!userProfile.value) return;

  isSaving.value = true;
  errorMessage.value = null;
  successMessage.value = null;

  const updateData: UpdateUserRequest = { name: values.value.name };
  try {
    await userService.updateUserProfile(updateData);
    isEditMode.value = false;
    successMessage.value = 'Profile updated successfully!';
    await loadProfile();
    clearTimeout(successTimer);
    successTimer = setTimeout(() => {
      successMessage.value = null;
    }, 3000);
  } catch (error) {
    const status = error instanceof HttpError ? error.status : -1;
    if (status === 403) {
      errorMessage.value = 'You do not have permission to update this profile.';
    } else if (status === 400) {
      errorMessage.value = 'Invalid profile data. Please check your inputs.';
    } else {
      errorMessage.value = 'Failed to update profile. Please try again.';
    }
    console.error('Profile update error:', error);
  } finally {
    isSaving.value = false;
  }
};
</script>

<template>
  <div class="min-h-screen bg-gray-50 py-12 px-4 sm:px-6 lg:px-8">
    <div class="max-w-4xl mx-auto">
      <div
        v-if="isLoading && !userProfile"
        class="flex justify-center items-center py-20"
        role="status"
      >
        <div
          class="animate-spin rounded-full h-16 w-16 border-b-4 border-indigo-500"
          aria-label="Loading profile"
        ></div>
        <span class="sr-only">Loading profile...</span>
      </div>

      <div
        v-if="!isLoading && errorMessage && !userProfile"
        class="bg-red-50 border-2 border-red-200 rounded-lg p-6 text-center max-w-2xl mx-auto"
        role="alert"
      >
        <i class="fas fa-exclamation-circle text-red-500 text-3xl mb-4" aria-hidden="true"></i>
        <p class="text-red-800 text-lg font-medium m-0">{{ errorMessage }}</p>
      </div>

      <div v-if="userProfile" class="bg-white rounded-2xl shadow-lg overflow-hidden">
        <div class="bg-gradient-to-r from-indigo-600 to-purple-600 px-8 py-12 text-center relative">
          <div class="relative inline-block">
            <UserAvatar
              :full-name="userProfile.name"
              size="2xl"
              color-variant="white"
              aria-label="Profile avatar"
            />
          </div>
          <h1 class="text-3xl font-bold text-white mt-4 mb-2">{{ userProfile.name }}</h1>
          <p class="text-indigo-100 text-lg">{{ userProfile.email }}</p>
          <div class="mt-4">
            <span
              class="inline-flex items-center px-3 py-1 rounded-full text-sm font-medium bg-white/20 text-white backdrop-blur-sm"
            >
              <i class="fas fa-shield-alt mr-2" aria-hidden="true"></i>
              {{ userProfile.role }}
            </span>
          </div>
        </div>

        <div
          v-if="successMessage"
          class="mx-8 mt-6 bg-green-50 border-2 border-green-200 rounded-lg p-4"
          role="alert"
          aria-live="polite"
        >
          <div class="flex items-center">
            <i class="fas fa-check-circle text-green-500 mr-3" aria-hidden="true"></i>
            <p class="text-sm text-green-800 m-0">{{ successMessage }}</p>
          </div>
        </div>

        <div
          v-if="errorMessage"
          class="mx-8 mt-6 bg-red-50 border-2 border-red-200 rounded-lg p-4"
          role="alert"
          aria-live="polite"
        >
          <div class="flex items-center">
            <i class="fas fa-exclamation-circle text-red-500 mr-3" aria-hidden="true"></i>
            <p class="text-sm text-red-800 m-0">{{ errorMessage }}</p>
          </div>
        </div>

        <div class="px-8 py-6 border-b border-gray-200">
          <button
            v-if="!isEditMode"
            type="button"
            class="bg-indigo-600 text-white font-semibold px-6 py-2.5 rounded-lg transition-all duration-300 hover:bg-indigo-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500 shadow-md hover:shadow-lg"
            @click="enableEditMode"
          >
            <i class="fas fa-edit mr-2" aria-hidden="true"></i>
            Edit Profile
          </button>
          <div v-else class="flex gap-3">
            <button
              type="button"
              :disabled="isSaving"
              class="bg-indigo-600 text-white font-semibold px-6 py-2.5 rounded-lg transition-all duration-300 hover:bg-indigo-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500 disabled:opacity-50 disabled:cursor-not-allowed shadow-md hover:shadow-lg"
              @click="handleSubmit"
            >
              <span v-if="isSaving" class="flex items-center">
                <i class="fas fa-spinner fa-spin mr-2" aria-hidden="true"></i>
                Saving...
              </span>
              <span v-else>
                <i class="fas fa-save mr-2" aria-hidden="true"></i>
                Save Changes
              </span>
            </button>
            <button
              type="button"
              :disabled="isSaving"
              class="bg-gray-200 text-gray-700 font-semibold px-6 py-2.5 rounded-lg transition-all duration-300 hover:bg-gray-300 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-gray-400 disabled:opacity-50 disabled:cursor-not-allowed"
              @click="cancelEdit"
            >
              Cancel
            </button>
          </div>
        </div>

        <form class="px-8 py-6" novalidate @submit.prevent="handleSubmit">
          <div class="space-y-6">
            <div>
              <h2 class="text-xl font-semibold text-gray-900 mb-4">Basic Information</h2>
              <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
                <div>
                  <label for="name" class="block text-sm font-medium text-gray-700 mb-2">
                    Full Name
                  </label>
                  <template v-if="isEditMode">
                    <input
                      id="name"
                      v-model="values.name"
                      name="name"
                      type="text"
                      :disabled="isSaving"
                      :class="[
                        'block w-full px-4 py-2.5 border-2 rounded-lg text-gray-900 focus:outline-none focus:ring-2 focus:ring-indigo-500 focus:border-transparent transition-all',
                        nameError ? 'border-red-300' : 'border-gray-300',
                      ]"
                      :aria-invalid="nameError ? 'true' : 'false'"
                      @blur="touch('name')"
                    />
                    <p v-if="nameError" class="mt-1 text-sm text-red-600">{{ nameError }}</p>
                  </template>
                  <p v-else class="text-gray-900 py-2.5">{{ userProfile.name }}</p>
                </div>

                <div>
                  <span class="block text-sm font-medium text-gray-700 mb-2">Email Address</span>
                  <p class="text-gray-900 py-2.5">{{ userProfile.email }}</p>
                  <p class="text-xs text-gray-500 mt-1">Email cannot be changed</p>
                </div>
              </div>
            </div>

            <div class="pt-6 border-t border-gray-200">
              <h2 class="text-xl font-semibold text-gray-900 mb-4">Account Information</h2>
              <div class="grid grid-cols-1 md:grid-cols-2 gap-4 text-sm">
                <div>
                  <span class="text-gray-600">Member Since:</span>
                  <span class="ml-2 font-medium text-gray-900">
                    {{ formatDate(userProfile.createdAt) }}
                  </span>
                </div>
              </div>
            </div>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>
