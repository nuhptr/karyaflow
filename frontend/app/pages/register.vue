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
      <h2 class="text-xl font-semibold text-ink-900">Create your KaryaFlow account</h2>
      <p class="mt-1 text-sm text-ink-600">Start organizing your HR operations in minutes.</p>

      <div
         v-if="validationError || authStore.error"
         role="alert"
         class="mt-4 rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 text-sm text-rose-700"
      >
         {{ validationError || authStore.error }}
      </div>

      <form class="mt-6 space-y-4" @submit.prevent="handleSubmit">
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
            class="w-full rounded-xl bg-brand-600 px-4 py-2.5 text-sm font-semibold text-white transition hover:bg-brand-700 disabled:opacity-60"
         >
            {{ authStore.loading ? 'Creating account...' : 'Create account' }}
         </button>
      </form>

      <p class="mt-6 text-center text-sm text-ink-600">
         Already have an account?
         <NuxtLink to="/login" class="font-semibold text-brand-600 hover:underline">
            Sign in
         </NuxtLink>
      </p>
   </div>
</template>
