<script setup lang="ts">
import type { Role } from '~/models/role.model'
import type { Team } from '~/models/team.model'

/**
 * Filter bar allowing HR admins to search employees and filter by team or role.
 */
defineProps<{
   teams: readonly Team[]
   roles: readonly Role[]
}>()

const search = defineModel<string>('search', { required: true })
const selectedTeamId = defineModel<number | undefined>('teamId')
const selectedRoleId = defineModel<number | undefined>('roleId')

const emit = defineEmits<{
   submit: []
}>()
</script>

<template>
   <form class="grid gap-3 sm:grid-cols-4" @submit.prevent="emit('submit')">
      <input
         v-model="search"
         type="search"
         placeholder="Search by name or email..."
         class="rounded-xl border border-surface-200 bg-white px-3.5 py-2.5 text-sm sm:col-span-2"
      />
      <select
         v-model="selectedTeamId"
         class="rounded-xl border border-surface-200 bg-white px-3 py-2.5 text-sm"
      >
         <option :value="undefined">All teams</option>
         <option v-for="team in teams" :key="team.id" :value="team.id">{{ team.name }}</option>
      </select>
      <select
         v-model="selectedRoleId"
         class="rounded-xl border border-surface-200 bg-white px-3 py-2.5 text-sm"
      >
         <option :value="undefined">All roles</option>
         <option v-for="role in roles" :key="role.id" :value="role.id">{{ role.name }}</option>
      </select>
   </form>
</template>
