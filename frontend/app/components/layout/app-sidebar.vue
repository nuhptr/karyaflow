<script setup lang="ts">
import { useAuthStore } from '~/viewmodels/auth.viewmodel'

/**
 * Minimalist grouped navigation sidebar with pinned user profile card and sign-out action.
 */
defineProps<{
   open: boolean
}>()

const emit = defineEmits<{
   close: []
}>()

const route = useRoute()
const authStore = useAuthStore()

/** Extracts the active company identifier from the current route parameters. */
const companyId = computed(() => {
   const rawRouteParameter = route.params.id
   return typeof rawRouteParameter === 'string' && rawRouteParameter.length > 0
      ? rawRouteParameter
      : null
})

/** Builds workspace navigation links when a company is selected. */
const workspaceItems = computed(() => {
   if (!companyId.value) return []
   const basePath = `/companies/${companyId.value}`
   return [
      { label: 'Overview', to: basePath, icon: 'grid' },
      { label: 'Employees', to: `${basePath}/employees`, icon: 'users' },
      { label: 'Teams', to: `${basePath}/teams`, icon: 'layers' },
      { label: 'Roles', to: `${basePath}/roles`, icon: 'shield' },
   ]
})

/** Derives two-letter initials from the authenticated user's display name. */
const userInitials = computed(() => {
   const displayName = authStore.user?.name?.trim() || 'KF'
   return displayName
      .split(/\s+/)
      .slice(0, 2)
      .map((segment) => segment[0]?.toUpperCase() || '')
      .join('')
})

/** Signs out the current user and navigates back to the login screen. */
async function handleSignOut(): Promise<void> {
   await authStore.logout()
   await navigateTo('/login')
}
</script>

<template>
   <div v-if="open" class="sidebar-scrim" @click="emit('close')" />
   <aside class="sidebar-panel" :class="open ? 'sidebar-open' : 'sidebar-closed'">
      <div class="sidebar-brand">
         <div class="sidebar-brand-group">
            <div class="sidebar-logo">KF</div>
            <span class="sidebar-wordmark">KaryaFlow</span>
         </div>
      </div>

      <nav class="sidebar-nav" aria-label="Primary navigation">
         <div>
            <p class="sidebar-section-label">Main menu</p>
            <NuxtLink
               to="/"
               class="sidebar-link"
               :class="route.path === '/' ? 'sidebar-link-active' : 'sidebar-link-idle'"
               @click="emit('close')"
            >
               <svg class="size-4 shrink-0" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75">
                  <path d="M3 21h18M5 21V7l8-4v18M19 21V11l-6-4" stroke-linecap="round" stroke-linejoin="round" />
               </svg>
               <span>Companies</span>
            </NuxtLink>
         </div>

         <div v-if="workspaceItems.length">
            <p class="sidebar-section-label">Workspace</p>
            <div class="space-y-1">
               <NuxtLink
                  v-for="item in workspaceItems"
                  :key="item.to"
                  :to="item.to"
                  class="sidebar-link"
                  :class="route.path === item.to ? 'sidebar-link-active' : 'sidebar-link-idle'"
                  @click="emit('close')"
               >
                  <svg class="size-4 shrink-0" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75">
                     <path v-if="item.icon === 'grid'" d="M4 4h6v6H4zM14 4h6v6h-6zM4 14h6v6H4zM14 14h6v6h-6z" stroke-linejoin="round" />
                     <path v-else-if="item.icon === 'users'" d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2M9 11a4 4 0 1 0 0-8 4 4 0 0 0 0 8ZM22 21v-2a4 4 0 0 0-3-3.87M16 3.13a4 4 0 0 1 0 7.75" stroke-linecap="round" stroke-linejoin="round" />
                     <path v-else-if="item.icon === 'layers'" d="m12 2 10 5-10 5L2 7l10-5ZM2 12l10 5 10-5M2 17l10 5 10-5" stroke-linecap="round" stroke-linejoin="round" />
                     <path v-else d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10Z" stroke-linecap="round" stroke-linejoin="round" />
                  </svg>
                  <span>{{ item.label }}</span>
               </NuxtLink>
            </div>
         </div>
      </nav>

      <div v-if="authStore.user" class="sidebar-profile">
         <div class="sidebar-profile-identity">
            <div class="sidebar-profile-avatar">{{ userInitials }}</div>
            <div class="min-w-0">
               <p class="sidebar-profile-name">{{ authStore.user.name }}</p>
               <p class="sidebar-profile-email">{{ authStore.user.email }}</p>
            </div>
         </div>
         <button type="button" class="sidebar-signout" @click="handleSignOut">Sign out</button>
      </div>
   </aside>
</template>
