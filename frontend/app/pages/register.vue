<script setup lang="ts">
import { useAuthStore } from '~/viewmodels/auth.viewmodel'

definePageMeta({ layout: 'auth' })

const authStore = useAuthStore()

const name = ref('')
const email = ref('')
const password = ref('')
const validationError = ref('')

onMounted(() => {
   authStore.clearError()
   if (authStore.isAuthenticated) navigateTo('/')
})

/** Validates registration inputs, creates the account, and navigates to the dashboard. */
async function handleSubmit(): Promise<void> {
   validationError.value = ''
   if (password.value.length < 8) {
      validationError.value = 'Password must be at least 8 characters.'
      return
   }
   const registered = await authStore.register({
      name: name.value.trim(),
      email: email.value.trim(),
      password: password.value,
   })
   if (registered) await navigateTo('/')
}
</script>

<template>
   <div>
      <h2 class="auth-title">Create your KaryaFlow account</h2>
      <p class="auth-description">Start organizing your HR operations in minutes.</p>

      <div
         v-if="validationError || authStore.error"
         role="alert"
         class="auth-error"
      >
         {{ validationError || authStore.error }}
      </div>

      <form class="auth-form" @submit.prevent="handleSubmit">
         <FormInput
            v-model="name"
            label="Full name"
            placeholder="Alex Morgan"
            autocomplete="name"
            required
         />
         <FormInput
            v-model="email"
            label="Work email"
            type="email"
            placeholder="alex@company.com"
            autocomplete="email"
            required
         />
         <FormInput
            v-model="password"
            label="Password"
            type="password"
            placeholder="Minimum 8 characters"
            autocomplete="new-password"
            required
         />
         <button
            type="submit"
            :disabled="authStore.loading"
            class="btn-primary-block"
         >
            {{ authStore.loading ? 'Creating account...' : 'Create account' }}
         </button>
      </form>

      <p class="auth-footer">
         Already have an account?
         <NuxtLink to="/login" class="auth-link">
            Sign in
         </NuxtLink>
      </p>
   </div>
</template>
