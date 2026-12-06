import type {
   CreateEmployeePayload,
   Employee,
   EmployeeFilter,
   UpdateEmployeePayload,
} from '~/models/employee.model'
import { useNotificationStore } from '~/viewmodels/notification.viewmodel'

/** Minimal employee store contract required by the employees directory page ViewModel. */
export interface IEmployeePageStore {
   /** Loads employees matching the active filter criteria. */
   fetchEmployees(filter: EmployeeFilter): Promise<void>
   /** Creates a new employee record and returns the persisted entity. */
   createEmployee(payload: CreateEmployeePayload): Promise<Employee | null>
   /** Updates an existing employee record and returns the persisted entity. */
   updateEmployee(employeeId: number, payload: UpdateEmployeePayload): Promise<Employee | null>
   /** Deletes an employee record by identifier and reports success. */
   removeEmployee(employeeId: number): Promise<boolean>
}

/**
 * Creates the search, filter, modal, and CRUD handlers owned by the employees page.
 */
export function createEmployeePageState(store: IEmployeePageStore, companyId: Ref<number>) {
   const notificationStore = useNotificationStore()
   const search = ref('')
   const selectedTeamId = ref<number | undefined>(undefined)
   const selectedRoleId = ref<number | undefined>(undefined)
   const modalOpen = ref(false)
   const editingEmployee = ref<Employee | null>(null)

   /** Fetches company employees matching the current search, team, and role filters. */
   async function loadEmployees(): Promise<void> {
      await store.fetchEmployees({
         company_id: companyId.value,
         team_id: selectedTeamId.value,
         role_id: selectedRoleId.value,
         search: search.value,
      })
   }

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
      const isEditing = Boolean(editingEmployee.value)
      const result = editingEmployee.value
         ? await store.updateEmployee(editingEmployee.value.id, payload)
         : await store.createEmployee({ ...payload, company_id: companyId.value })

      if (result) {
         modalOpen.value = false
         notificationStore.notifySuccess(isEditing ? 'Employee updated.' : 'Employee created.')
      }
   }

   /** Confirms removal and deletes the selected employee record. */
   async function handleDelete(employee: Employee): Promise<void> {
      if (!confirm(`Remove employee "${employee.name}"?`)) return

      const removed = await store.removeEmployee(employee.id)
      if (removed) notificationStore.notifySuccess(`Employee "${employee.name}" removed.`)
   }

   return {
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
   }
}
