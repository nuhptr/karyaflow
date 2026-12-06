<script setup lang="ts">
import { createEmployeePageState } from '~/viewmodels/employee-page.viewmodel'
import { useEmployeeStore } from '~/viewmodels/employee.viewmodel'
import { useRoleStore } from '~/viewmodels/role.viewmodel'
import { useTeamStore } from '~/viewmodels/team.viewmodel'

definePageMeta({ middleware: 'auth' })

const route = useRoute()
const employeeStore = useEmployeeStore()
const teamStore = useTeamStore()
const roleStore = useRoleStore()
const companyId = computed(() => Number(route.params.id))

const {
   search,
   selectedTeamId,
   selectedRoleId,
   modalOpen,
   editingEmployee,
   loadEmployees,
   openCreate,
   openEdit,
   handleSubmit,
   handleDelete,
} = createEmployeePageState(employeeStore, companyId)

onMounted(async () => {
   await Promise.all([
      teamStore.fetchTeams(companyId.value),
      roleStore.fetchRoles(companyId.value),
      loadEmployees(),
   ])
})
</script>

<template>
   <section class="page-section">
      <div class="page-heading">
         <div>
            <CompanyBreadcrumb :company-id="companyId" current-section="Employees" link-company />
            <h1 class="page-title-offset">Employees</h1>
            <p class="page-description">Search, filter, and manage company staff.</p>
         </div>
         <button
            type="button"
            class="btn-primary"
            @click="openCreate"
         >
            + Add employee
         </button>
      </div>

      <EmployeeFilterBar
         v-model:search="search"
         v-model:team-id="selectedTeamId"
         v-model:role-id="selectedRoleId"
         :employees="employeeStore.employees"
         :teams="teamStore.teams"
         :roles="roleStore.roles"
         @submit="loadEmployees"
      />

      <div v-if="employeeStore.error" role="alert" class="alert-error">
         {{ employeeStore.error }}
      </div>

      <div v-if="employeeStore.loading" class="state-loading">Loading employees...</div>

      <EmployeeTable
         v-else
         :employees="employeeStore.employees"
         :teams="teamStore.teams"
         :roles="roleStore.roles"
         @edit="openEdit"
         @delete="handleDelete"
      />

      <EmployeeFormModal
         :open="modalOpen"
         :employee="editingEmployee"
         :teams="teamStore.teams"
         :roles="roleStore.roles"
         @close="modalOpen = false"
         @submit="handleSubmit"
      />
   </section>
</template>
