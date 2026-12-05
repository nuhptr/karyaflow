<script setup lang="ts">
import type { Company } from '~/models/company.model'

/**
 * Presentational card displaying a company summary with workspace navigation and actions.
 */
defineProps<{
   company: Company
}>()

const emit = defineEmits<{
   edit: [company: Company]
   delete: [company: Company]
}>()
</script>

<template>
   <article
      class="flex flex-col justify-between rounded-2xl border border-surface-200 bg-white p-5 shadow-xs transition hover:border-brand-500/40"
   >
      <div>
         <div class="flex items-start justify-between gap-3">
            <div
               class="flex size-11 shrink-0 items-center justify-center rounded-xl bg-brand-50 text-base font-bold text-brand-700"
            >
               {{ company.name.slice(0, 2).toUpperCase() }}
            </div>
            <div class="flex items-center gap-1.5">
               <button
                  type="button"
                  class="rounded-lg px-2.5 py-1 text-xs font-medium text-ink-600 transition hover:bg-surface-100 hover:text-ink-900"
                  @click="emit('edit', company)"
               >
                  Edit
               </button>
               <button
                  type="button"
                  class="rounded-lg px-2.5 py-1 text-xs font-medium text-rose-600 transition hover:bg-rose-50"
                  @click="emit('delete', company)"
               >
                  Delete
               </button>
            </div>
         </div>
         <h3 class="mt-4 text-base font-semibold text-ink-900">{{ company.name }}</h3>
         <p v-if="company.logo" class="mt-1 truncate text-xs text-ink-600">{{ company.logo }}</p>
      </div>

      <div class="mt-5 flex items-center justify-between border-t border-surface-100 pt-4">
         <span class="text-xs text-ink-600"> {{ company.employees_count ?? 0 }} employees </span>
         <NuxtLink
            :to="`/companies/${company.id}`"
            class="rounded-lg bg-brand-600 px-3 py-1.5 text-xs font-semibold text-white transition hover:bg-brand-700"
         >
            Open workspace
         </NuxtLink>
      </div>
   </article>
</template>
