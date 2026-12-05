<script setup lang="ts">
import { useAuthStore } from '~/viewmodels/auth.viewmodel'

/**
 * Top application bar with mobile sidebar trigger, user identity, and sign-out action.
 */
const emit = defineEmits<{
   toggleSidebar: []
}>()

const authStore = useAuthStore()

/** Signs out the current user and redirects them to the login page. */
async function handleLogout(): Promise<void> {
   await authStore.logout()
   await navigateTo('/login')
}
</script>

<template>
   <header
      class="sticky top-0 z-20 flex h-16 items-center justify-between border-b border-surface-200 bg-white/90 px-4 backdrop-blur-xs sm:px-6"
   >
      <div class="flex items-center gap-3">
         <button
            type="button"
            aria-label="Toggle navigation menu"
            class="inline-flex size-9 items-center justify-center rounded-lg border border-surface-200 text-ink-700 hover:bg-surface-100 lg:hidden"
            @click="emit('toggleSidebar')"
         >
            &#9776;
         </button>
         <span class="text-sm font-medium text-ink-600">HRIS Management Console</span>
      </div>
      <div class="flex items-center gap-3">
         <div v-if="authStore.user" class="hidden text-right sm:block">
            <p class="text-sm font-semibold text-ink-900">{{ authStore.user.name }}</p>
            <p class="text-xs text-ink-600">{{ authStore.user.email }}</p>
         </div>
         <button
            type="button"
            class="rounded-xl border border-surface-200 px-3.5 py-2 text-xs font-semibold text-ink-700 transition hover:bg-surface-100"
            @click="handleLogout"
         >
            Sign out
         </button>
      </div>
   </header>
</template>
