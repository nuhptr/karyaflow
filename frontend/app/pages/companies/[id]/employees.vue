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
   <section class="space-y-6">
      <div class="flex flex-wrap items-center justify-between gap-4">
         <div>
            <h1 class="text-2xl font-bold tracking-tight text-ink-900">Employees</h1>
            <p class="mt-1 text-sm text-ink-600">Search, filter, and manage company staff.</p>
         </div>
         <button
            type="button"
            class="rounded-xl bg-brand-600 px-4 py-2.5 text-sm font-semibold text-white transition hover:bg-brand-700"
            @click="openCreate"
         >
            + Add employee
         </button>
      </div>

      <EmployeeFilterBar
         v-model:search="search"
         v-model:team-id="selectedTeamId"
         v-model:role-id="selectedRoleId"
         :teams="teamStore.teams"
         :roles="roleStore.roles"
         @submit="loadEmployees"
      />

      <div
         v-if="employeeStore.error"
         role="alert"
         class="rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 text-sm text-rose-700"
      >
         {{ employeeStore.error }}
      </div>

      <EmployeeTable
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
