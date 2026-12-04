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

function teamLabel(emp: Employee): string {
  return emp.team_name || props.teams.find((t) => t.id === emp.team_id)?.name || '—'
}

function roleLabel(emp: Employee): string {
  return emp.role_name || props.roles.find((r) => r.id === emp.role_id)?.name || '—'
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
        <tr v-for="emp in employees" :key="emp.id" class="hover:bg-surface-50/70">
          <td class="px-5 py-4">
            <p class="font-semibold text-ink-900">{{ emp.name }}</p>
            <p class="text-xs text-ink-600">{{ emp.email }}</p>
          </td>
          <td class="px-5 py-4 text-ink-700">{{ teamLabel(emp) }}</td>
          <td class="px-5 py-4 text-ink-700">{{ roleLabel(emp) }}</td>
          <td class="px-5 py-4 text-xs text-ink-600">
            <p>{{ emp.phone }}</p>
            <p class="capitalize">{{ emp.gender }}, {{ emp.age }} yrs</p>
          </td>
          <td class="px-5 py-4">
            <span
              class="inline-flex rounded-full px-2.5 py-1 text-xs font-semibold"
              :class="
                emp.is_verified
                  ? 'bg-emerald-50 text-emerald-700'
                  : 'bg-amber-50 text-amber-700'
              "
            >
              {{ emp.is_verified ? 'Verified' : 'Pending' }}
            </span>
          </td>
          <td class="px-5 py-4 text-right">
            <button
              type="button"
              class="rounded-lg px-2.5 py-1 text-xs font-medium text-ink-700 hover:bg-surface-100"
              @click="emit('edit', emp)"
            >
              Edit
            </button>
            <button
              type="button"
              class="ml-1 rounded-lg px-2.5 py-1 text-xs font-medium text-rose-600 hover:bg-rose-50"
              @click="emit('delete', emp)"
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
