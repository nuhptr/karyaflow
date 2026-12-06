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
    brand: 'stat-accent-brand',
    emerald: 'stat-accent-emerald',
    amber: 'stat-accent-amber',
    sky: 'stat-accent-sky',
}
</script>

<template>
    <div class="card-surface card-stat">
       <div class="stat-header">
          <p class="stat-label">{{ label }}</p>
          <span
             class="stat-badge"
             :class="accentClasses[accent || 'brand']"
          >
             #
          </span>
       </div>
       <p class="stat-value">{{ value }}</p>
       <p v-if="hint" class="mt-1 card-meta">{{ hint }}</p>
    </div>
</template>
