<script setup lang="ts">
import type { ForgotPasswordResult } from '~/models/auth.model'
import { useAuthStore } from '~/viewmodels/auth.viewmodel'

/**
 * Password recovery request page allowing users to request a reset link by email.
 */
definePageMeta({ layout: 'auth' })

const authStore = useAuthStore()

const email = ref('')
const validationError = ref('')
const resetResult = ref<ForgotPasswordResult | null>(null)

onMounted(() => {
   authStore.clearError()

   if (authStore.isAuthenticated) navigateTo('/')
})

/** Validates the email address and submits a password reset request. */
async function handleSubmit(): Promise<void> {
   validationError.value = ''
   authStore.clearError()

   const trimmedEmail = email.value.trim()

   if (!trimmedEmail) {
      validationError.value = 'Please enter your email address.'

      return
   }

   const result = await authStore.requestPasswordReset({ email: trimmedEmail })

   if (result) {
      resetResult.value = result
   }
}
</script>

<template>
   <div>
      <h2 class="auth-title">Reset your password</h2>
      <p class="auth-description">Enter your account email to receive reset instructions.</p>

      <div
         v-if="validationError || authStore.error"
         role="alert"
         class="auth-error"
      >
         {{ validationError || authStore.error }}
      </div>

      <div v-if="resetResult" class="auth-success">
         <p class="auth-success-title">Check your inbox</p>
         <p class="auth-success-copy">{{ resetResult.message }}</p>

         <NuxtLink
            v-if="resetResult.reset_token"
            :to="{ path: '/reset-password', query: { token: resetResult.reset_token } }"
            class="btn-primary-block mt-4 inline-block text-center"
         >
            Continue to reset password
         </NuxtLink>
      </div>

      <form v-else class="auth-form" novalidate @submit.prevent="handleSubmit">
         <FormInput
            v-model="email"
            label="Email address"
            type="email"
            placeholder="you@company.com"
            autocomplete="email"
            required
         />
         <button
            type="submit"
            :disabled="authStore.loading"
            class="btn-primary-block"
         >
            {{ authStore.loading ? 'Sending instructions...' : 'Send reset instructions' }}
         </button>
      </form>

      <p class="auth-footer">
         Remembered your password?
         <NuxtLink to="/login" class="auth-link">
            Back to sign in
         </NuxtLink>
      </p>
   </div>
</template>
