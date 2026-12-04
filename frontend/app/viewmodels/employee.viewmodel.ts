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
  const loading = ref(false)
  const error = ref<string | null>(null)
  const service: IEmployeeService = createEmployeeService()

  const verifiedCount = computed(() => employees.value.filter((item) => item.is_verified).length)

  async function fetchEmployees(filter: EmployeeFilter): Promise<void> {
    loading.value = true
    error.value = null
    try {
      employees.value = await service.list(filter)
    } catch (err) {
      error.value = extractApiError(err, 'Failed to load employees')
    } finally {
      loading.value = false
    }
  }

  async function createEmployee(payload: CreateEmployeePayload): Promise<Employee | null> {
    error.value = null
    try {
      const created = await service.create(payload)
      employees.value = [created, ...employees.value]
      return created
    } catch (err) {
      error.value = extractApiError(err, 'Failed to create employee')
      return null
    }
  }

  async function updateEmployee(
    id: number,
    payload: UpdateEmployeePayload
  ): Promise<Employee | null> {
    error.value = null
    try {
      const updated = await service.update(id, payload)
      employees.value = employees.value.map((item) => (item.id === id ? updated : item))
      return updated
    } catch (err) {
      error.value = extractApiError(err, 'Failed to update employee')
      return null
    }
  }

  async function removeEmployee(id: number): Promise<boolean> {
    error.value = null
    try {
      await service.remove(id)
      employees.value = employees.value.filter((item) => item.id !== id)
      return true
    } catch (err) {
      error.value = extractApiError(err, 'Failed to delete employee')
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
