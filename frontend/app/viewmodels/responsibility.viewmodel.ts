import { extractApiError } from '~/models/api.model'
import type { CreateResponsibilityPayload, Responsibility } from '~/models/role.model'
import type { IRoleService } from '~/services/role.service'
import { useNotificationStore } from '~/viewmodels/notification.viewmodel'

/**
 * Creates reactive responsibility state and CRUD actions composed into `useRoleStore`.
 */
export function createResponsibilityActions(service: IRoleService, error: Ref<string | null>) {
   const notificationStore = useNotificationStore()
   const responsibilitiesByRole = ref<Record<number, Responsibility[]>>({})

   /** Loads all responsibilities assigned to a given role identifier. */
   async function fetchResponsibilities(roleId: number): Promise<void> {
      try {
         responsibilitiesByRole.value[roleId] = await service.listResponsibilities(roleId)
      } catch {
         responsibilitiesByRole.value[roleId] = []
      }
   }

   /** Attaches a new responsibility item to a role and updates its cached list. */
   async function addResponsibility(
      payload: CreateResponsibilityPayload
   ): Promise<Responsibility | null> {
      error.value = null
      try {
         const created = await service.addResponsibility(payload)
         const currentList = responsibilitiesByRole.value[payload.role_id] ?? []
         responsibilitiesByRole.value[payload.role_id] = [...currentList, created]
         notificationStore.notifySuccess('Responsibility added.')
         return created
      } catch (requestError) {
         error.value = extractApiError(requestError, 'Failed to add responsibility')
         return null
      }
   }

   /** Removes a responsibility item from a role and updates its cached list. */
   async function removeResponsibility(roleId: number, responsibilityId: number): Promise<boolean> {
      error.value = null
      try {
         await service.removeResponsibility(responsibilityId)
         const currentList = responsibilitiesByRole.value[roleId] ?? []
         responsibilitiesByRole.value[roleId] = currentList.filter(
            (responsibility) => responsibility.id !== responsibilityId
         )
         notificationStore.notifySuccess('Responsibility removed.')
         return true
      } catch (requestError) {
         error.value = extractApiError(requestError, 'Failed to delete responsibility')
         return false
      }
   }

   /** Initializes an empty responsibility bucket for a newly created role. */
   function initRoleBucket(roleId: number): void {
      responsibilitiesByRole.value[roleId] = []
   }

   /** Removes cached responsibilities when a parent role is deleted. */
   function clearRoleBucket(roleId: number): void {
      delete responsibilitiesByRole.value[roleId]
   }

   return {
      responsibilitiesByRole,
      fetchResponsibilities,
      addResponsibility,
      removeResponsibility,
      initRoleBucket,
      clearRoleBucket,
   }
}
