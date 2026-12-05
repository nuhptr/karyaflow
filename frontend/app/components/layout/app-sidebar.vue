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
   const rawParam = route.params.id
   return typeof rawParam === 'string' && rawParam.length > 0 ? rawParam : null
})

/** Builds sidebar navigation links scoped to the active company workspace. */
const navItems = computed(() => {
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
   <div v-if="open" class="fixed inset-0 z-30 bg-slate-900/40 lg:hidden" @click="emit('close')" />
   <aside
      class="fixed inset-y-0 left-0 z-40 flex w-64 shrink-0 flex-col border-r border-surface-200 bg-white transition-transform lg:static lg:translate-x-0"
      :class="open ? 'translate-x-0' : '-translate-x-full'"
   >
      <div class="flex h-16 items-center gap-3 border-b border-surface-200 px-6">
         <div
            class="flex size-9 shrink-0 items-center justify-center rounded-xl bg-brand-600 text-sm font-bold text-white"
         >
            KF
         </div>
         <span class="text-lg font-bold tracking-tight text-ink-900">KaryaFlow</span>
      </div>
      <nav class="flex-1 space-y-1 p-4" aria-label="Primary navigation">
         <NuxtLink
            v-for="item in navItems"
            :key="item.to"
            :to="item.to"
            class="flex items-center rounded-xl px-3.5 py-2.5 text-sm font-medium transition"
            :class="
               route.path === item.to
                  ? 'bg-brand-50 text-brand-700'
                  : 'text-ink-600 hover:bg-surface-100 hover:text-ink-900'
            "
            @click="emit('close')"
         >
            {{ item.label }}
         </NuxtLink>
      </nav>
      <div class="border-t border-surface-200 p-4 text-xs text-ink-600">
         KaryaFlow HRIS Workspace
      </div>
   </aside>
</template>
