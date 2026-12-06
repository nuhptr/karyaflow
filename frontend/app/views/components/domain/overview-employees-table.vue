<script setup lang="ts">
import {
   resolveEmployeeRoleName,
   resolveEmployeeTeamName,
   type Employee,
} from '~/models/employee.model'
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
                  <td class="table-cell-emphasis">
                     {{ resolveEmployeeTeamName(employee, props.teams) }}
                  </td>
                  <td class="table-cell-emphasis">
                     {{ resolveEmployeeRoleName(employee, props.roles) }}
                  </td>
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
