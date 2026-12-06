<script setup lang="ts">
/**
 * Responsive dashboard navigation sidebar scoped to the active company.
 */
defineProps<{
   open: boolean
}>()

const emit = defineEmits<{
   close: []
}>()

const route = useRoute()

/** Extracts the active company identifier from the current route parameters. */
const companyId = computed(() => {
   const rawRouteParameter = route.params.id
   return typeof rawRouteParameter === 'string' && rawRouteParameter.length > 0
      ? rawRouteParameter
      : null
})

/** Builds sidebar navigation links scoped to the active company workspace. */
const navigationItems = computed(() => {
   const items = [{ label: 'Companies', to: '/' }]
   if (companyId.value) {
      const base = `/companies/${companyId.value}`
      items.push(
         { label: 'Overview', to: base },
         { label: 'Employees', to: `${base}/employees` },
         { label: 'Teams', to: `${base}/teams` },
         { label: 'Roles', to: `${base}/roles` }
      )
   }
   return items
})
</script>

<template>
   <div v-if="open" class="sidebar-scrim" @click="emit('close')" />
   <aside class="sidebar-panel" :class="open ? 'sidebar-open' : 'sidebar-closed'">
      <div class="sidebar-brand">
         <div class="sidebar-logo">KF</div>
         <span class="sidebar-wordmark">KaryaFlow</span>
      </div>
      <nav class="sidebar-nav" aria-label="Primary navigation">
         <NuxtLink
            v-for="item in navigationItems"
            :key="item.to"
            :to="item.to"
            class="sidebar-link"
            :class="route.path === item.to ? 'sidebar-link-active' : 'sidebar-link-idle'"
            @click="emit('close')"
         >
            {{ item.label }}
         </NuxtLink>
      </nav>
      <div class="sidebar-footer">KaryaFlow HRIS Workspace</div>
   </aside>
</template>
