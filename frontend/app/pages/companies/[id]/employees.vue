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

function openCreate(): void {
  editingEmployee.value = null
  modalOpen.value = true
}

function openEdit(employee: Employee): void {
  editingEmployee.value = employee
  modalOpen.value = true
}

async function handleSubmit(payload: UpdateEmployeePayload): Promise<void> {
  const result = editingEmployee.value
    ? await employeeStore.updateEmployee(editingEmployee.value.id, payload)
    : await employeeStore.createEmployee({ ...payload, company_id: companyId.value })
  if (result) modalOpen.value = false
}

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

    <form class="grid gap-3 sm:grid-cols-4" @submit.prevent="loadEmployees">
      <input
        v-model="search"
        type="search"
        placeholder="Search by name or email..."
        class="rounded-xl border border-surface-200 bg-white px-3.5 py-2.5 text-sm sm:col-span-2"
      />
      <select v-model="selectedTeamId" class="rounded-xl border border-surface-200 bg-white px-3 py-2.5 text-sm">
        <option :value="undefined">All teams</option>
        <option v-for="team in teamStore.teams" :key="team.id" :value="team.id">{{ team.name }}</option>
      </select>
      <select v-model="selectedRoleId" class="rounded-xl border border-surface-200 bg-white px-3 py-2.5 text-sm">
        <option :value="undefined">All roles</option>
        <option v-for="role in roleStore.roles" :key="role.id" :value="role.id">{{ role.name }}</option>
      </select>
    </form>

    <div v-if="employeeStore.error" role="alert" class="rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 text-sm text-rose-700">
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
