<script setup lang="ts">
import type { Employee } from '~/models/employee.model'
import type { Role } from '~/models/role.model'
import type { Team } from '~/models/team.model'

/**
 * Responsive data table displaying employee records with team/role resolution.
 */
const props = defineProps<{
   employees: readonly Employee[]
   teams: readonly Team[]
   roles: readonly Role[]
}>()

const emit = defineEmits<{
   edit: [employee: Employee]
   delete: [employee: Employee]
}>()

/** Resolves a display team name for an employee row using API metadata or the teams list. */
function teamLabel(employee: Employee): string {
   return (
      employee.team_name || props.teams.find((team) => team.id === employee.team_id)?.name || '—'
   )
}

/** Resolves a display role title for an employee row using API metadata or the roles list. */
function roleLabel(employee: Employee): string {
   return (
      employee.role_name || props.roles.find((role) => role.id === employee.role_id)?.name || '—'
   )
}
</script>

<template>
   <div class="overflow-x-auto rounded-2xl border border-surface-200 bg-white shadow-xs">
      <table class="min-w-full divide-y divide-surface-200 text-left text-sm">
         <thead class="bg-surface-50 text-xs font-semibold uppercase tracking-wide text-ink-600">
            <tr>
               <th class="px-5 py-3.5">Employee</th>
               <th class="px-5 py-3.5">Team</th>
               <th class="px-5 py-3.5">Role</th>
               <th class="px-5 py-3.5">Contact</th>
               <th class="px-5 py-3.5">Status</th>
               <th class="px-5 py-3.5 text-right">Actions</th>
            </tr>
         </thead>
         <tbody class="divide-y divide-surface-100">
            <tr v-for="employee in employees" :key="employee.id" class="hover:bg-surface-50/70">
               <td class="px-5 py-4">
                  <p class="font-semibold text-ink-900">{{ employee.name }}</p>
                  <p class="text-xs text-ink-600">{{ employee.email }}</p>
               </td>
               <td class="px-5 py-4 text-ink-700">{{ teamLabel(employee) }}</td>
               <td class="px-5 py-4 text-ink-700">{{ roleLabel(employee) }}</td>
               <td class="px-5 py-4 text-xs text-ink-600">
                  <p>{{ employee.phone }}</p>
                  <p class="capitalize">{{ employee.gender }}, {{ employee.age }} yrs</p>
               </td>
               <td class="px-5 py-4">
                  <span
                     class="inline-flex rounded-full px-2.5 py-1 text-xs font-semibold"
                     :class="
                        employee.is_verified
                           ? 'bg-emerald-50 text-emerald-700'
                           : 'bg-amber-50 text-amber-700'
                     "
                  >
                     {{ employee.is_verified ? 'Verified' : 'Pending' }}
                  </span>
               </td>
               <td class="px-5 py-4 text-right">
                  <button
                     type="button"
                     class="rounded-lg px-2.5 py-1 text-xs font-medium text-ink-700 hover:bg-surface-100"
                     @click="emit('edit', employee)"
                  >
                     Edit
                  </button>
                  <button
                     type="button"
                     class="ml-1 rounded-lg px-2.5 py-1 text-xs font-medium text-rose-600 hover:bg-rose-50"
                     @click="emit('delete', employee)"
                  >
                     Delete
                  </button>
               </td>
            </tr>
            <tr v-if="!employees.length">
               <td colspan="6" class="px-5 py-10 text-center text-sm text-ink-600">
                  No employees match the current filters.
               </td>
            </tr>
         </tbody>
      </table>
   </div>
</template>
