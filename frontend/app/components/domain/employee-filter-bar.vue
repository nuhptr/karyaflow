<script setup lang="ts">
import type { Employee } from '~/models/employee.model'
import type { Role } from '~/models/role.model'
import type { Team } from '~/models/team.model'

/**
 * Filter bar allowing HR admins to search employees and filter by team or role.
 */
const props = defineProps<{
    employees: readonly Employee[]
    teams: readonly Team[]
    roles: readonly Role[]
}>()

const search = defineModel<string>('search', { required: true })
const selectedTeamId = defineModel<number | undefined>('teamId')
const selectedRoleId = defineModel<number | undefined>('roleId')

const emit = defineEmits<{
    submit: []
}>()

const teamSelectId = useId()
const roleSelectId = useId()

/** Builds unique name and email suggestions from the currently available employees. */
const employeeSuggestions = computed(() => {
    const suggestions = props.employees.flatMap((employee) => [employee.name, employee.email])
    return [...new Set(suggestions)]
})
</script>

<template>
    <form class="grid-filters" @submit.prevent="emit('submit')">
       <BaseAutocomplete
          v-model="search"
          label="Search employees"
          placeholder="Search by name or email..."
          :suggestions="employeeSuggestions"
          class="filter-search"
       />
       <div class="field-group">
          <label :for="teamSelectId" class="field-label">Team</label>
          <select :id="teamSelectId" v-model="selectedTeamId" class="field-control">
             <option :value="undefined">All teams</option>
             <option v-for="team in teams" :key="team.id" :value="team.id">{{ team.name }}</option>
          </select>
       </div>
       <div class="field-group">
          <label :for="roleSelectId" class="field-label">Role</label>
          <select :id="roleSelectId" v-model="selectedRoleId" class="field-control">
             <option :value="undefined">All roles</option>
             <option v-for="role in roles" :key="role.id" :value="role.id">{{ role.name }}</option>
          </select>
       </div>
    </form>
</template>
