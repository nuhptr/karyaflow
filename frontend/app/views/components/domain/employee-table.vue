<script setup lang="ts">
import {
   resolveEmployeeRoleName,
   resolveEmployeeTeamName,
   type Employee,
} from '~/models/employee.model'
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
</script>

<template>
    <div class="table-shell">
       <table class="data-table">
          <thead class="table-head">
             <tr>
                <th class="table-head-cell">Employee</th>
                <th class="table-head-cell">Team</th>
                <th class="table-head-cell">Role</th>
                <th class="table-head-cell">Contact</th>
                <th class="table-head-cell">Status</th>
                <th class="table-head-cell-right">Actions</th>
             </tr>
          </thead>
          <tbody class="table-body">
             <tr
                v-for="employee in employees"
                :key="employee.id"
                class="data-table-row"
             >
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
                <td class="table-cell-muted">
                   <p>{{ employee.phone }}</p>
                   <p class="capitalize">{{ employee.gender }}, {{ employee.age }} yrs</p>
                </td>
                <td class="data-table-cell">
                   <span
                      class="status-badge"
                      :class="employee.verified ? 'status-verified' : 'status-pending'"
                   >
                      {{ employee.verified ? 'Verified' : 'Pending' }}
                   </span>
                </td>
                <td class="table-cell-right">
                   <div class="inline-flex items-center justify-end gap-1">
                      <button
                         type="button"
                         class="btn-quiet"
                         @click="emit('edit', employee)"
                      >
                         Edit
                      </button>
                      <button
                         type="button"
                         class="btn-danger"
                         @click="emit('delete', employee)"
                      >
                         Delete
                      </button>
                   </div>
                </td>
             </tr>
             <tr v-if="!employees.length">
                <td colspan="6" class="table-empty">
                   No employees match the current filters.
                </td>
             </tr>
          </tbody>
       </table>
    </div>
</template>
