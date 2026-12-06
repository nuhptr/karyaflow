<script setup lang="ts">
import { useAuthStore } from '~/viewmodels/auth.viewmodel'

definePageMeta({ layout: 'auth' })

const authStore = useAuthStore()
const route = useRoute()

const email = ref('')
const password = ref('')

onMounted(() => {
   authStore.clearError()
   if (authStore.isAuthenticated) navigateTo('/')
})

/** Submits login credentials and redirects authenticated users to their intended destination. */
async function handleSubmit(): Promise<void> {
   const authenticated = await authStore.login({
      email: email.value.trim(),
      password: password.value,
   })

   if (authenticated) {
      const redirect = typeof route.query.redirect === 'string' ? route.query.redirect : '/'
      await navigateTo(redirect)
   }
}
</script>

<template>
   <div>
      <h2 class="auth-title">Sign in to your account</h2>
      <p class="auth-description">Manage companies, teams, roles, and employees.</p>

      <div
         v-if="authStore.error"
         role="alert"
         class="auth-error"
      >
         {{ authStore.error }}
      </div>

      <form class="auth-form" @submit.prevent="handleSubmit">
         <FormInput
            v-model="email"
            label="Email address"
            type="email"
            placeholder="you@company.com"
            autocomplete="email"
            required
         />
         <FormInput
            v-model="password"
            label="Password"
            type="password"
            placeholder="Enter your password"
            autocomplete="current-password"
            required
         />
         <div class="auth-meta-row">
            <NuxtLink to="/forgot-password" class="auth-link">
               Forgot password?
            </NuxtLink>
         </div>
         <button
            type="submit"
            :disabled="authStore.loading"
            class="btn-primary-block"
         >
            {{ authStore.loading ? 'Signing in...' : 'Sign in' }}
         </button>
      </form>

      <p class="auth-footer">
         New to Karyaflow?
         <NuxtLink to="/register" class="auth-link">
            Create an account
         </NuxtLink>
      </p>
   </div>
</template>
