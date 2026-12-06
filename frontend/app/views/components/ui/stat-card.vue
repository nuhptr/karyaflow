<script setup lang="ts">
/**
 * Minimal KPI metric cell designed to sit inside the unified overview metric strip.
 */
defineProps<{
   label: string
   value: number | string
   hint?: string
   accent?: 'brand' | 'emerald' | 'amber' | 'sky'
}>()

const valueAccentClasses: Record<string, string> = {
   brand: 'stat-value-brand',
   emerald: 'stat-value-emerald',
   amber: 'stat-value-amber',
   sky: 'stat-value-sky',
}
</script>

<template>
   <div class="card-stat">
      <p class="stat-label">{{ label }}</p>
      <p class="stat-value" :class="valueAccentClasses[accent || 'brand']">{{ value }}</p>
      <p v-if="hint" class="stat-hint">{{ hint }}</p>
   </div>
</template>
