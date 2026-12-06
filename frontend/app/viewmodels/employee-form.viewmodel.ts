import type { Employee, EmployeeGender, UpdateEmployeePayload } from '~/models/employee.model'
import type { Role } from '~/models/role.model'
import type { Team } from '~/models/team.model'

/**
 * Creates the reactive form state and normalization logic owned by the employee modal.
 */
export function createEmployeeFormState() {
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

   /** Resets the form from the edited employee or from sensible creation defaults. */
   function reset(employee: Employee | null, teams: readonly Team[], roles: readonly Role[]): void {
      form.name = employee?.name ?? ''
      form.email = employee?.email ?? ''
      form.phone = employee?.phone ?? ''
      form.gender = employee?.gender ?? 'male'
      form.age = employee?.age ?? 25
      form.team_id = employee?.team_id ?? teams[0]?.id ?? 0
      form.role_id = employee?.role_id ?? roles[0]?.id ?? 0
      form.is_verified = employee?.is_verified ?? false
   }

   /** Validates required fields and returns a normalized payload, or null when invalid. */
   function buildPayload(): UpdateEmployeePayload | null {
      if (!form.name.trim() || !form.email.trim() || !form.team_id || !form.role_id) return null
      return {
         team_id: Number(form.team_id),
         role_id: Number(form.role_id),
         name: form.name.trim(),
         email: form.email.trim(),
         gender: form.gender,
         age: Number(form.age),
         phone: form.phone.trim(),
         is_verified: form.is_verified,
      }
   }

   return { form, reset, buildPayload }
}
