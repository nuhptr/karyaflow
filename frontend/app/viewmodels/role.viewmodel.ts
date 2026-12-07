import { defineStore } from 'pinia'
import { extractApiError } from '~/models/api.model'
import type { CreateRolePayload, Role, UpdateRolePayload } from '~/models/role.model'
import { createRoleService, type IRoleService } from '~/services/role.service'
import { createResponsibilityActions } from '~/viewmodels/responsibility.viewmodel'

/**
 * Pinia ViewModel managing roles and role responsibilities within a company.
 */
export const useRoleStore = defineStore('role', () => {
   const roles = ref<Role[]>([])
   const isFetching = ref(false)
   const initialized = ref(false)
   const loading = computed(() => isFetching.value || !initialized.value)
   const error = ref<string | null>(null)
   const service: IRoleService = createRoleService()

   const {
      responsibilitiesByRole,
      fetchResponsibilities,
      addResponsibility,
      removeResponsibility,
      initRoleBucket,
      clearRoleBucket,
   } = createResponsibilityActions(service, error)

   /** Loads all roles for a company along with each role's responsibilities. */
   async function fetchRoles(companyId: number): Promise<void> {
      isFetching.value = true
      error.value = null
      try {
         roles.value = await service.listByCompany(companyId)
         await Promise.all(roles.value.map((role) => fetchResponsibilities(role.id)))
      } catch (requestError) {
         error.value = extractApiError(requestError, 'Failed to load roles')
      } finally {
         isFetching.value = false
         initialized.value = true
      }
   }

   /** Creates a new role and initializes its empty responsibilities list. */
   async function createRole(payload: CreateRolePayload): Promise<Role | null> {
      error.value = null
      try {
         const created = await service.create(payload)
         roles.value = [created, ...roles.value]
         initRoleBucket(created.id)
         return created
      } catch (requestError) {
         error.value = extractApiError(requestError, 'Failed to create role')
         return null
      }
   }

   /** Updates an existing role title and synchronizes local store state. */
   async function updateRole(roleId: number, payload: UpdateRolePayload): Promise<Role | null> {
      error.value = null
      try {
         const updated = await service.update(roleId, payload)
         roles.value = roles.value.map((role) => (role.id === roleId ? updated : role))
         return updated
      } catch (requestError) {
         error.value = extractApiError(requestError, 'Failed to update role')
         return null
      }
   }

   /** Deletes a role and purges its cached responsibilities from local state. */
   async function removeRole(roleId: number): Promise<boolean> {
      error.value = null
      try {
         await service.remove(roleId)
         roles.value = roles.value.filter((role) => role.id !== roleId)
         clearRoleBucket(roleId)
         return true
      } catch (requestError) {
         error.value = extractApiError(requestError, 'Failed to delete role')
         return false
      }
   }

   return {
      roles,
      responsibilitiesByRole,
      loading,
      error,
      fetchRoles,
      createRole,
      updateRole,
      removeRole,
      addResponsibility,
      removeResponsibility,
   }
})
