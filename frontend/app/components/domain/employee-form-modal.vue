<script setup lang="ts">
import type { Employee, UpdateEmployeePayload } from '~/models/employee.model'
import type { Role } from '~/models/role.model'
import type { Team } from '~/models/team.model'
import { createEmployeeFormState } from '~/viewmodels/employee-form.viewmodel'

/**
 * Slide-over drawer form for onboarding or editing an employee record.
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

const { form, reset, buildPayload } = createEmployeeFormState()
const genderSelectId = useId()
const teamSelectId = useId()
const roleSelectId = useId()

watch(
   () => [props.open, props.employee] as const,
   ([isOpen, target]) => {
      if (!isOpen) return
      reset(target, props.teams, props.roles)
   },
   { immediate: true }
)

/** Validates required employee fields and emits a normalized payload to the parent view. */
function handleSubmit(): void {
   const payload = buildPayload()
   if (payload) emit('submit', payload)
}
</script>

<template>
   <BaseModal
      :open="open"
      :title="employee ? 'Edit Employee' : 'Add Employee'"
      description="Enter personal details and assign a team and role."
      @close="emit('close')"
   >
      <form class="form-stack" @submit.prevent="handleSubmit">
         <div class="form-section">
            <p class="form-section-title">Personal information</p>
            <FormInput v-model="form.name" label="Full name" required placeholder="Jane Doe" />
            <FormInput
               v-model="form.email"
               label="Email address"
               type="email"
               required
               placeholder="jane@company.com"
            />
            <FormInput v-model="form.phone" label="Phone number" required placeholder="+628123456789" />
            <div class="form-grid-2">
               <FormInput v-model="form.age" label="Age" type="number" :min="16" :max="100" required />
               <div class="field-group">
                  <label :for="genderSelectId" class="field-label">Gender</label>
                  <select :id="genderSelectId" v-model="form.gender" class="field-control">
                     <option value="male">Male</option>
                     <option value="female">Female</option>
                     <option value="other">Other</option>
                  </select>
               </div>
            </div>
         </div>

         <div class="form-section form-divider">
            <p class="form-section-title">Workspace assignment</p>
            <div class="field-group">
               <label :for="teamSelectId" class="field-label">
                  Team <span class="field-required">*</span>
               </label>
               <select :id="teamSelectId" v-model.number="form.team_id" required class="field-control">
                  <option :value="0" disabled>
                     {{ teams.length ? 'Select a team' : 'No teams available yet' }}
                  </option>
                  <option v-for="team in teams" :key="team.id" :value="team.id">{{ team.name }}</option>
               </select>
            </div>
            <div class="field-group">
               <label :for="roleSelectId" class="field-label">
                  Role <span class="field-required">*</span>
               </label>
               <select :id="roleSelectId" v-model.number="form.role_id" required class="field-control">
                  <option :value="0" disabled>
                     {{ roles.length ? 'Select a role' : 'No roles available yet' }}
                  </option>
                  <option v-for="role in roles" :key="role.id" :value="role.id">{{ role.name }}</option>
               </select>
            </div>
         </div>

         <label class="form-check-card">
            <input v-model="form.verified" type="checkbox" class="form-checkbox" />
            <span>
               <span class="form-check-title">Mark employee as verified</span>
               <span class="form-check-hint">Verified staff are counted as active in overview metrics.</span>
            </span>
         </label>

         <div class="form-actions">
            <button type="button" class="btn-secondary" @click="emit('close')">Cancel</button>
            <button type="submit" class="btn-primary-sm">
               {{ employee ? 'Save changes' : 'Create employee' }}
            </button>
         </div>
      </form>
   </BaseModal>
</template>
