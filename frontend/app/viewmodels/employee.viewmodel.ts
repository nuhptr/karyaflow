import { defineStore } from 'pinia'
import { extractApiError } from '~/models/api.model'
import type {
   CreateEmployeePayload,
   Employee,
   EmployeeFilter,
   UpdateEmployeePayload,
} from '~/models/employee.model'
import { createEmployeeService, type IEmployeeService } from '~/services/employee.service'

/**
 * Pinia ViewModel managing employee records, filtering, and CRUD actions.
 */
export const useEmployeeStore = defineStore('employee', () => {
   const employees = ref<Employee[]>([])
   const isFetching = ref(false)
   const initialized = ref(false)
   const loading = computed(() => isFetching.value || !initialized.value)
   const error = ref<string | null>(null)
   const service: IEmployeeService = createEmployeeService()

   /** Counts verified staff members for company dashboard summary metrics. */
   const verifiedCount = computed(
      () => employees.value.filter((employee) => employee.verified).length
   )

   /** Loads employees matching the active company, team, role, and search filters. */
   async function fetchEmployees(filter: EmployeeFilter): Promise<void> {
      isFetching.value = true
      error.value = null
      try {
         employees.value = await service.list(filter)
      } catch (requestError) {
         error.value = extractApiError(requestError, 'Failed to load employees')
      } finally {
         isFetching.value = false
         initialized.value = true
      }
   }

   /** Creates a new employee record and prepends it to the active list. */
   async function createEmployee(payload: CreateEmployeePayload): Promise<Employee | null> {
      error.value = null
      try {
         const created = await service.create(payload)
         employees.value = [created, ...employees.value]
         return created
      } catch (requestError) {
         error.value = extractApiError(requestError, 'Failed to create employee')
         return null
      }
   }

   /** Updates an existing employee record and refreshes it in local store state. */
   async function updateEmployee(
      employeeId: number,
      payload: UpdateEmployeePayload
   ): Promise<Employee | null> {
      error.value = null
      try {
         const updated = await service.update(employeeId, payload)
         employees.value = employees.value.map((employee) =>
            employee.id === employeeId ? updated : employee
         )
         return updated
      } catch (requestError) {
         error.value = extractApiError(requestError, 'Failed to update employee')
         return null
      }
   }

   /** Deletes an employee record from the backend and removes it from local state. */
   async function removeEmployee(employeeId: number): Promise<boolean> {
      error.value = null
      try {
         await service.remove(employeeId)
         employees.value = employees.value.filter((employee) => employee.id !== employeeId)
         return true
      } catch (requestError) {
         error.value = extractApiError(requestError, 'Failed to delete employee')
         return false
      }
   }

   return {
      employees,
      verifiedCount,
      loading,
      error,
      fetchEmployees,
      createEmployee,
      updateEmployee,
      removeEmployee,
   }
})
