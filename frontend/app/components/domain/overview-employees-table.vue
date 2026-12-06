<script setup lang="ts">
import type { Employee } from '~/models/employee.model'
import type { Role } from '~/models/role.model'
import type { Team } from '~/models/team.model'

/**
 * Compact employees summary table rendered on the company overview page.
 */
const props = defineProps<{
   companyId: number
   employees: readonly Employee[]
   teams: readonly Team[]
   roles: readonly Role[]
}>()

/** Resolves a display team name for an employee row. */
function teamLabel(employee: Employee): string {
   return (
      employee.team_name || props.teams.find((team) => team.id === employee.team_id)?.name || '—'
   )
}

/** Resolves a display role title for an employee row. */
function roleLabel(employee: Employee): string {
   return (
      employee.role_name || props.roles.find((role) => role.id === employee.role_id)?.name || '—'
   )
}
</script>

<template>
   <div>
      <div class="overview-section-header">
         <div class="overview-section-group">
            <h2 class="overview-section-title">Employees</h2>
            <span class="overview-count-pill">{{ employees.length }}</span>
         </div>
         <NuxtLink :to="`/companies/${companyId}/employees`" class="overview-manage-link">
            Manage all
         </NuxtLink>
      </div>
      <div class="table-shell">
         <table class="data-table">
            <thead class="table-head">
               <tr>
                  <th class="table-head-cell">Employee</th>
                  <th class="table-head-cell">Team</th>
                  <th class="table-head-cell">Role</th>
                  <th class="table-head-cell-right">Status</th>
               </tr>
            </thead>
            <tbody class="table-body">
               <tr v-for="employee in employees" :key="employee.id" class="data-table-row">
                  <td class="data-table-cell">
                     <p class="table-primary">{{ employee.name }}</p>
                     <p class="card-meta">{{ employee.email }}</p>
                  </td>
                  <td class="table-cell-emphasis">{{ teamLabel(employee) }}</td>
                  <td class="table-cell-emphasis">{{ roleLabel(employee) }}</td>
                  <td class="table-cell-right">
                     <span
                        class="status-badge"
                        :class="employee.verified ? 'status-verified' : 'status-pending'"
                     >
                        {{ employee.verified ? 'Verified' : 'Pending' }}
                     </span>
                  </td>
               </tr>
               <tr v-if="!employees.length">
                  <td colspan="4" class="table-empty">No employees onboarded yet.</td>
               </tr>
            </tbody>
         </table>
      </div>
   </div>
</template>
