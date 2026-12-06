<script setup lang="ts">
import { useAuthStore } from '~/viewmodels/auth.viewmodel'

/**
 * Password reset confirmation page accepting a one-time reset token and new password.
 */
definePageMeta({ layout: 'auth' })

const authStore = useAuthStore()
const route = useRoute()

const initialToken = typeof route.query.token === 'string' ? route.query.token.trim() : ''
const hasQueryToken = Boolean(initialToken)

const resetToken = ref(initialToken)
const newPassword = ref('')
const confirmPassword = ref('')
const validationError = ref('')
const resetCompleted = ref(false)

onMounted(() => {
   authStore.clearError()

   if (authStore.isAuthenticated) navigateTo('/')
})

/** Validates the reset token and password fields, then submits the password reset. */
async function handleSubmit(): Promise<void> {
   validationError.value = ''
   authStore.clearError()

   const trimmedToken = resetToken.value.trim()

   if (!trimmedToken) {
      validationError.value = 'A password reset token is required.'

      return
   }

   if (newPassword.value.length < 8) {
      validationError.value = 'New password must be at least 8 characters.'

      return
   }

   if (newPassword.value !== confirmPassword.value) {
      validationError.value = 'Passwords do not match.'

      return
   }

   const succeeded = await authStore.resetPassword({
      token: trimmedToken,
      password: newPassword.value,
   })

   if (succeeded) {
      resetCompleted.value = true
   }
}
</script>

<template>
   <div>
      <h2 class="auth-title">Set a new password</h2>
      <p class="auth-description">Choose a strong password of at least 8 characters.</p>

      <div v-if="validationError || authStore.error" role="alert" class="auth-error">
         {{ validationError || authStore.error }}
      </div>

      <div v-if="resetCompleted" class="auth-success">
         <p class="auth-success-title">Password updated</p>
         <p class="auth-success-copy">Your password has been reset successfully.</p>

         <NuxtLink to="/login" class="btn-primary-block mt-4 inline-block text-center">
            Sign in with new password
         </NuxtLink>
      </div>

      <form v-else class="auth-form" novalidate @submit.prevent="handleSubmit">
         <FormInput
            v-if="!hasQueryToken"
            v-model="resetToken"
            label="Reset token"
            placeholder="Paste your reset token"
            required
         />
         <FormInput
            v-model="newPassword"
            label="New password"
            type="password"
            placeholder="Minimum 8 characters"
            autocomplete="new-password"
            minlength="8"
            required
         />
         <FormInput
            v-model="confirmPassword"
            label="Confirm new password"
            type="password"
            placeholder="Re-enter your new password"
            autocomplete="new-password"
            required
         />
         <button type="submit" :disabled="authStore.loading" class="btn-primary-block">
            {{ authStore.loading ? 'Updating password...' : 'Update password' }}
         </button>
      </form>

      <p class="auth-footer">
         Need a new link?
         <NuxtLink to="/forgot-password" class="auth-link">Request another reset</NuxtLink>
      </p>
   </div>
</template>
