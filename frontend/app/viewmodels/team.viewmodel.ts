import { defineStore } from 'pinia'
import { extractApiError } from '~/models/api.model'
import type { CreateTeamPayload, Team, UpdateTeamPayload } from '~/models/team.model'
import { createTeamService, type ITeamService } from '~/services/team.service'

/**
 * Pinia ViewModel managing teams within the active company.
 */
export const useTeamStore = defineStore('team', () => {
  const teams = ref<Team[]>([])
  const loading = ref(false)
  const error = ref<string | null>(null)
  const service: ITeamService = createTeamService()

  async function fetchTeams(companyId: number): Promise<void> {
    loading.value = true
    error.value = null
    try {
      teams.value = await service.listByCompany(companyId)
    } catch (err) {
      error.value = extractApiError(err, 'Failed to load teams')
    } finally {
      loading.value = false
    }
  }

  async function createTeam(payload: CreateTeamPayload): Promise<Team | null> {
    error.value = null
    try {
      const created = await service.create(payload)
      teams.value = [created, ...teams.value]
      return created
    } catch (err) {
      error.value = extractApiError(err, 'Failed to create team')
      return null
    }
  }

  async function updateTeam(id: number, payload: UpdateTeamPayload): Promise<Team | null> {
    error.value = null
    try {
      const updated = await service.update(id, payload)
      teams.value = teams.value.map((item) => (item.id === id ? updated : item))
      return updated
    } catch (err) {
      error.value = extractApiError(err, 'Failed to update team')
      return null
    }
  }

  async function removeTeam(id: number): Promise<boolean> {
    error.value = null
    try {
      await service.remove(id)
      teams.value = teams.value.filter((item) => item.id !== id)
      return true
    } catch (err) {
      error.value = extractApiError(err, 'Failed to delete team')
      return false
    }
  }

  return { teams, loading, error, fetchTeams, createTeam, updateTeam, removeTeam }
})
