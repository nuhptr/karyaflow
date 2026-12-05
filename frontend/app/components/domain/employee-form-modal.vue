<script setup lang="ts">
import type { Employee, EmployeeGender, UpdateEmployeePayload } from '~/models/employee.model'
import type { Role } from '~/models/role.model'
import type { Team } from '~/models/team.model'

/**
 * Modal form component for creating or editing an employee record.
 */
const props = defineProps<{
   open: boolean
   employee: Employee | null
   teams: readonly Team[]
   roles: readonly Role[]
}>()

const emit = defineEmits<{
   close: []
   submit: [payload: UpdateEmployeePayload]
}>()

const form = reactive({
   name: '',
   email: '',
   phone: '',
   gender: 'male' as EmployeeGender,
   age: 25,
   team_id: 0,
   role_id: 0,
   is_verified: false,
})

watch(
   () => [props.open, props.employee] as const,
   ([isOpen, target]) => {
      if (!isOpen) return
      form.name = target?.name ?? ''
      form.email = target?.email ?? ''
      form.phone = target?.phone ?? ''
      form.gender = target?.gender ?? 'male'
      form.age = target?.age ?? 25
      form.team_id = target?.team_id ?? props.teams[0]?.id ?? 0
      form.role_id = target?.role_id ?? props.roles[0]?.id ?? 0
      form.is_verified = target?.is_verified ?? false
   },
   { immediate: true }
)

/** Validates required employee fields and emits a normalized payload to the parent view. */
function handleSubmit(): void {
   if (!form.name.trim() || !form.email.trim() || !form.team_id || !form.role_id) return
   emit('submit', {
      team_id: Number(form.team_id),
      role_id: Number(form.role_id),
      name: form.name.trim(),
      email: form.email.trim(),
      gender: form.gender,
      age: Number(form.age),
      phone: form.phone.trim(),
      is_verified: form.is_verified,
   })
}
</script>

<template>
   <BaseModal
      :open="open"
      :title="employee ? 'Edit Employee' : 'Add Employee'"
      @close="emit('close')"
   >
      <form class="space-y-4" @submit.prevent="handleSubmit">
         <div class="grid gap-4 sm:grid-cols-2">
            <FormInput v-model="form.name" label="Full name" required placeholder="Jane Doe" />
            <FormInput
               v-model="form.email"
               label="Email"
               type="email"
               required
               placeholder="jane@company.com"
            />
         </div>
         <div class="grid gap-4 sm:grid-cols-3">
            <FormInput v-model="form.phone" label="Phone" required placeholder="+62812..." />
            <FormInput v-model="form.age" label="Age" type="number" :min="16" :max="100" required />
            <div class="space-y-1.5">
               <label class="block text-sm font-medium text-ink-700">Gender</label>
               <select
                  v-model="form.gender"
                  class="w-full rounded-xl border border-surface-200 px-3 py-2.5 text-sm"
               >
                  <option value="male">Male</option>
                  <option value="female">Female</option>
                  <option value="other">Other</option>
               </select>
            </div>
         </div>
         <div class="grid gap-4 sm:grid-cols-2">
            <div class="space-y-1.5">
               <label class="block text-sm font-medium text-ink-700">Team</label>
               <select
                  v-model.number="form.team_id"
                  required
                  class="w-full rounded-xl border border-surface-200 px-3 py-2.5 text-sm"
               >
                  <option v-for="team in teams" :key="team.id" :value="team.id">
                     {{ team.name }}
                  </option>
               </select>
            </div>
            <div class="space-y-1.5">
               <label class="block text-sm font-medium text-ink-700">Role</label>
               <select
                  v-model.number="form.role_id"
                  required
                  class="w-full rounded-xl border border-surface-200 px-3 py-2.5 text-sm"
               >
                  <option v-for="role in roles" :key="role.id" :value="role.id">
                     {{ role.name }}
                  </option>
               </select>
            </div>
         </div>
         <label class="flex items-center gap-2 text-sm text-ink-700">
            <input
               v-model="form.is_verified"
               type="checkbox"
               class="size-4 rounded border-surface-200"
            />
            Mark employee as verified
         </label>
         <div class="flex justify-end gap-2 pt-2">
            <button
               type="button"
               class="rounded-xl border border-surface-200 px-4 py-2 text-sm font-medium text-ink-700"
               @click="emit('close')"
            >
               Cancel
            </button>
            <button
               type="submit"
               class="rounded-xl bg-brand-600 px-4 py-2 text-sm font-semibold text-white hover:bg-brand-700"
            >
               {{ employee ? 'Save changes' : 'Create employee' }}
            </button>
         </div>
      </form>
   </BaseModal>
</template>
