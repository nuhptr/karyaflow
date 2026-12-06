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
    <header class="topbar">
       <div class="topbar-group">
          <button
             type="button"
             aria-label="Toggle navigation menu"
             class="topbar-menu"
             @click="emit('toggleSidebar')"
          >
             &#9776;
          </button>
          <span class="topbar-label">HRIS Management Console</span>
       </div>
       <div class="topbar-group">
          <div v-if="authStore.user" class="topbar-user">
             <p class="topbar-user-name">{{ authStore.user.name }}</p>
             <p class="topbar-user-email">{{ authStore.user.email }}</p>
          </div>
          <button
             type="button"
             class="topbar-action"
             @click="handleLogout"
          >
             Sign out
          </button>
       </div>
    </header>
</template>
