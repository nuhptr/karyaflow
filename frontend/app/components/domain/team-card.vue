<script setup lang="ts">
import type { Team } from '~/models/team.model'

/**
 * Presentational card displaying a team and its edit/delete actions.
 */
defineProps<{
   team: Team
}>()

const emit = defineEmits<{
   edit: [team: Team]
   delete: [team: Team]
}>()
</script>

<template>
   <article
      class="flex items-center justify-between gap-4 rounded-2xl border border-surface-200 bg-white p-5 shadow-xs"
   >
      <div class="flex min-w-0 items-center gap-3.5">
         <div
            class="flex size-11 shrink-0 items-center justify-center rounded-xl bg-sky-50 text-sm font-bold text-sky-700"
         >
            {{ team.icon || team.name.slice(0, 2).toUpperCase() }}
         </div>
         <div class="min-w-0">
            <h3 class="truncate text-base font-semibold text-ink-900">{{ team.name }}</h3>
            <p class="text-xs text-ink-600">{{ team.employees_count ?? 0 }} members</p>
         </div>
      </div>
      <div class="flex shrink-0 items-center gap-1.5">
         <button
            type="button"
            class="rounded-lg px-2.5 py-1.5 text-xs font-medium text-ink-600 transition hover:bg-surface-100 hover:text-ink-900"
            @click="emit('edit', team)"
         >
            Edit
         </button>
         <button
            type="button"
            class="rounded-lg px-2.5 py-1.5 text-xs font-medium text-rose-600 transition hover:bg-rose-50"
            @click="emit('delete', team)"
         >
            Delete
         </button>
      </div>
   </article>
</template>
