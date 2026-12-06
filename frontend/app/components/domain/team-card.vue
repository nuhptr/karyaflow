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
    <article class="card-surface card-team">
       <div class="card-identity">
          <div class="card-avatar card-avatar-sky">
             {{ team.icon || team.name.slice(0, 2).toUpperCase() }}
          </div>
          <div class="min-w-0">
             <h3 class="card-title truncate">{{ team.name }}</h3>
             <p class="card-meta">{{ team.employees_count ?? 0 }} members</p>
          </div>
       </div>
       <div class="card-actions">
          <button
             type="button"
             class="btn-quiet"
             @click="emit('edit', team)"
          >
             Edit
          </button>
          <button
             type="button"
             class="btn-danger"
             @click="emit('delete', team)"
          >
             Delete
          </button>
       </div>
    </article>
</template>
