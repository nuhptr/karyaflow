import { defineStore } from 'pinia'
import { extractApiError } from '~/models/api.model'
import type { CreateTeamPayload, Team, UpdateTeamPayload } from '~/models/team.model'
import { createTeamService, type ITeamService } from '~/services/team.service'

/**
 * Pinia ViewModel managing teams within the active company.
 */
export const useTeamStore = defineStore('team', () => {
   const teams = ref<Team[]>([])
   const isFetching = ref(false)
   const initialized = ref(false)
   const loading = computed(() => isFetching.value || !initialized.value)
   const error = ref<string | null>(null)
   const service: ITeamService = createTeamService()

   /** Loads all teams belonging to the specified company workspace. */
   async function fetchTeams(companyId: number): Promise<void> {
      isFetching.value = true
      error.value = null
      try {
         teams.value = await service.listByCompany(companyId)
      } catch (requestError) {
         error.value = extractApiError(requestError, 'Failed to load teams')
      } finally {
         isFetching.value = false
         initialized.value = true
      }
   }

   /** Creates a new team and prepends it to the company's team list. */
   async function createTeam(payload: CreateTeamPayload): Promise<Team | null> {
      error.value = null
      try {
         const created = await service.create(payload)
         teams.value = [created, ...teams.value]
         return created
      } catch (requestError) {
         error.value = extractApiError(requestError, 'Failed to create team')
         return null
      }
   }

   /** Updates an existing team and refreshes its entry in local store state. */
   async function updateTeam(teamId: number, payload: UpdateTeamPayload): Promise<Team | null> {
      error.value = null
      try {
         const updated = await service.update(teamId, payload)
         teams.value = teams.value.map((team) => (team.id === teamId ? updated : team))
         return updated
      } catch (requestError) {
         error.value = extractApiError(requestError, 'Failed to update team')
         return null
      }
   }

   /** Deletes a team from the backend and removes it from local store state. */
   async function removeTeam(teamId: number): Promise<boolean> {
      error.value = null
      try {
         await service.remove(teamId)
         teams.value = teams.value.filter((team) => team.id !== teamId)
         return true
      } catch (requestError) {
         error.value = extractApiError(requestError, 'Failed to delete team')
         return false
      }
   }

   return { teams, loading, error, fetchTeams, createTeam, updateTeam, removeTeam }
})
