<script setup lang="ts">
/**
 * Compact metric summary card for HRIS dashboard overview stats.
 */
defineProps<{
   label: string
   value: number | string
   hint?: string
   accent?: 'brand' | 'emerald' | 'amber' | 'sky'
}>()

const accentClasses: Record<string, string> = {
   brand: 'bg-brand-50 text-brand-700',
   emerald: 'bg-emerald-50 text-emerald-700',
   amber: 'bg-amber-50 text-amber-700',
   sky: 'bg-sky-50 text-sky-700',
}
</script>

<template>
   <div class="rounded-2xl border border-surface-200 bg-white p-5 shadow-xs">
      <div class="flex items-center justify-between gap-3">
         <p class="text-sm font-medium text-ink-600">{{ label }}</p>
         <span
            class="inline-flex size-8 shrink-0 items-center justify-center rounded-lg text-xs font-bold"
            :class="accentClasses[accent || 'brand']"
         >
            #
         </span>
      </div>
      <p class="mt-3 text-3xl font-bold tracking-tight text-ink-900">{{ value }}</p>
      <p v-if="hint" class="mt-1 text-xs text-ink-600">{{ hint }}</p>
   </div>
</template>
