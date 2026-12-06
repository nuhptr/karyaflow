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
    <article class="card-surface card-company">
       <div>
          <div class="card-header-row">
             <div class="card-avatar card-avatar-brand">
                {{ company.name.slice(0, 2).toUpperCase() }}
             </div>
             <div class="card-actions">
                <button
                   type="button"
                   class="btn-quiet"
                   @click="emit('edit', company)"
                >
                   Edit
                </button>
                <button
                   type="button"
                   class="btn-danger"
                   @click="emit('delete', company)"
                >
                   Delete
                </button>
             </div>
          </div>
          <h3 class="mt-4 card-title">{{ company.name }}</h3>
          <p v-if="company.logo" class="mt-1 card-meta truncate">{{ company.logo }}</p>
       </div>

       <div class="card-footer">
          <span class="card-meta"> {{ company.employees_count ?? 0 }} employees </span>
          <NuxtLink
             :to="`/companies/${company.id}`"
             class="btn-cta"
          >
             Open workspace
          </NuxtLink>
       </div>
    </article>
</template>
