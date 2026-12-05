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
      <h2 class="text-xl font-semibold text-ink-900">Sign in to your account</h2>
      <p class="mt-1 text-sm text-ink-600">Manage companies, teams, roles, and employees.</p>

      <div
         v-if="authStore.error"
         role="alert"
         class="mt-4 rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 text-sm text-rose-700"
      >
         {{ authStore.error }}
      </div>

      <form class="mt-6 space-y-4" @submit.prevent="handleSubmit">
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
         <button
            type="submit"
            :disabled="authStore.loading"
            class="w-full rounded-xl bg-brand-600 px-4 py-2.5 text-sm font-semibold text-white transition hover:bg-brand-700 disabled:opacity-60"
         >
            {{ authStore.loading ? 'Signing in...' : 'Sign in' }}
         </button>
      </form>

      <p class="mt-6 text-center text-sm text-ink-600">
         New to KaryaFlow?
         <NuxtLink to="/register" class="font-semibold text-brand-600 hover:underline">
            Create an account
         </NuxtLink>
      </p>
   </div>
</template>
