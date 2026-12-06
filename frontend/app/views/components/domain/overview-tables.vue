<script setup lang="ts">
import type { Employee } from '~/models/employee.model'
import type { Responsibility, Role } from '~/models/role.model'
import type { Team } from '~/models/team.model'

/**
 * Composes overview summary tables for company employees, teams, and roles.
 */
defineProps<{
   companyId: number
   employees: readonly Employee[]
   teams: readonly Team[]
   roles: readonly Role[]
   responsibilitiesByRole: Readonly<Record<number, readonly Responsibility[]>>
}>()
</script>

<template>
   <div class="overview-tables-stack">
      <OverviewEmployeesTable
         :company-id="companyId"
         :employees="employees"
         :teams="teams"
         :roles="roles"
      />

      <div class="overview-tables-split">
         <div>
            <div class="overview-section-header">
               <div class="overview-section-group">
                  <h2 class="overview-section-title">Teams</h2>
                  <span class="overview-count-pill">{{ teams.length }}</span>
               </div>
               <NuxtLink :to="`/companies/${companyId}/teams`" class="overview-manage-link">
                  Manage all
               </NuxtLink>
            </div>
            <div class="table-shell">
               <table class="data-table">
                  <thead class="table-head">
                     <tr>
                        <th class="table-head-cell">Team</th>
                        <th class="table-head-cell-right">Members</th>
                     </tr>
                  </thead>
                  <tbody class="table-body">
                     <tr v-for="team in teams" :key="team.id" class="data-table-row">
                        <td class="data-table-cell table-primary">{{ team.name }}</td>
                        <td class="table-cell-right card-meta">{{ team.employees_count ?? 0 }}</td>
                     </tr>
                     <tr v-if="!teams.length">
                        <td colspan="2" class="table-empty">No teams created yet.</td>
                     </tr>
                  </tbody>
               </table>
            </div>
         </div>

         <div>
            <div class="overview-section-header">
               <div class="overview-section-group">
                  <h2 class="overview-section-title">Roles</h2>
                  <span class="overview-count-pill">{{ roles.length }}</span>
               </div>
               <NuxtLink :to="`/companies/${companyId}/roles`" class="overview-manage-link">
                  Manage all
               </NuxtLink>
            </div>
            <div class="table-shell">
               <table class="data-table">
                  <thead class="table-head">
                     <tr>
                        <th class="table-head-cell">Role</th>
                        <th class="table-head-cell-right">Responsibilities</th>
                     </tr>
                  </thead>
                  <tbody class="table-body">
                     <tr v-for="role in roles" :key="role.id" class="data-table-row">
                        <td class="data-table-cell table-primary">{{ role.name }}</td>
                        <td class="table-cell-right card-meta">
                           {{ responsibilitiesByRole[role.id]?.length ?? 0 }}
                        </td>
                     </tr>
                     <tr v-if="!roles.length">
                        <td colspan="2" class="table-empty">No roles defined yet.</td>
                     </tr>
                  </tbody>
               </table>
            </div>
         </div>
      </div>
   </div>
</template>
