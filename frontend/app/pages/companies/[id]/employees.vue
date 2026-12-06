<script setup lang="ts">
import type { Employee, UpdateEmployeePayload } from '~/models/employee.model'
import { useEmployeeStore } from '~/viewmodels/employee.viewmodel'
import { useRoleStore } from '~/viewmodels/role.viewmodel'
import { useTeamStore } from '~/viewmodels/team.viewmodel'

definePageMeta({ middleware: 'auth' })

const route = useRoute()
const employeeStore = useEmployeeStore()
const teamStore = useTeamStore()
const roleStore = useRoleStore()

const companyId = computed(() => Number(route.params.id))
const search = ref('')
const selectedTeamId = ref<number | undefined>(undefined)
const selectedRoleId = ref<number | undefined>(undefined)
const modalOpen = ref(false)
const editingEmployee = ref<Employee | null>(null)

/** Fetches company employees matching the current search, team, and role filters. */
async function loadEmployees(): Promise<void> {
   await employeeStore.fetchEmployees({
      company_id: companyId.value,
      team_id: selectedTeamId.value,
      role_id: selectedRoleId.value,
      search: search.value,
   })
}

onMounted(async () => {
   await Promise.all([
      teamStore.fetchTeams(companyId.value),
      roleStore.fetchRoles(companyId.value),
      loadEmployees(),
   ])
})

watch([selectedTeamId, selectedRoleId], () => loadEmployees())

/** Opens the employee modal in create mode for onboarding a new staff member. */
function openCreate(): void {
   editingEmployee.value = null
   modalOpen.value = true
}

/** Opens the employee modal prefilled with the selected employee's profile. */
function openEdit(employee: Employee): void {
   editingEmployee.value = employee
   modalOpen.value = true
}

/** Saves a newly created or updated employee record and closes the modal. */
async function handleSubmit(payload: UpdateEmployeePayload): Promise<void> {
   const result = editingEmployee.value
      ? await employeeStore.updateEmployee(editingEmployee.value.id, payload)
      : await employeeStore.createEmployee({ ...payload, company_id: companyId.value })
   if (result) modalOpen.value = false
}

/** Confirms removal and deletes the selected employee record. */
async function handleDelete(employee: Employee): Promise<void> {
   if (!confirm(`Remove employee "${employee.name}"?`)) return
   await employeeStore.removeEmployee(employee.id)
}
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
