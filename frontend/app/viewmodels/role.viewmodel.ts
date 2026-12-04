import { defineStore } from 'pinia'
import { extractApiError } from '~/models/api.model'
import type {
  CreateResponsibilityPayload,
  CreateRolePayload,
  Responsibility,
  Role,
  UpdateRolePayload,
} from '~/models/role.model'
import { createRoleService, type IRoleService } from '~/services/role.service'

/**
 * Pinia ViewModel managing roles and role responsibilities within a company.
 */
export const useRoleStore = defineStore('role', () => {
  const roles = ref<Role[]>([])
  const responsibilitiesByRole = ref<Record<number, Responsibility[]>>({})
  const loading = ref(false)
  const error = ref<string | null>(null)
  const service: IRoleService = createRoleService()

  async function fetchResponsibilities(roleId: number): Promise<void> {
    try {
      responsibilitiesByRole.value[roleId] = await service.listResponsibilities(roleId)
    } catch {
      responsibilitiesByRole.value[roleId] = []
    }
  }

  async function fetchRoles(companyId: number): Promise<void> {
    loading.value = true
    error.value = null
    try {
      roles.value = await service.listByCompany(companyId)
      await Promise.all(roles.value.map((role) => fetchResponsibilities(role.id)))
    } catch (err) {
      error.value = extractApiError(err, 'Failed to load roles')
    } finally {
      loading.value = false
    }
  }

  async function createRole(payload: CreateRolePayload): Promise<Role | null> {
    error.value = null
    try {
      const created = await service.create(payload)
      roles.value = [created, ...roles.value]
      responsibilitiesByRole.value[created.id] = []
      return created
    } catch (err) {
      error.value = extractApiError(err, 'Failed to create role')
      return null
    }
  }

  async function updateRole(id: number, payload: UpdateRolePayload): Promise<Role | null> {
    error.value = null
    try {
      const updated = await service.update(id, payload)
      roles.value = roles.value.map((item) => (item.id === id ? updated : item))
      return updated
    } catch (err) {
      error.value = extractApiError(err, 'Failed to update role')
      return null
    }
  }

  async function removeRole(id: number): Promise<boolean> {
    error.value = null
    try {
      await service.remove(id)
      roles.value = roles.value.filter((item) => item.id !== id)
      delete responsibilitiesByRole.value[id]
      return true
    } catch (err) {
      error.value = extractApiError(err, 'Failed to delete role')
      return false
    }
  }

  async function addResponsibility(payload: CreateResponsibilityPayload): Promise<Responsibility | null> {
    error.value = null
    try {
      const created = await service.addResponsibility(payload)
      const list = responsibilitiesByRole.value[payload.role_id] ?? []
      responsibilitiesByRole.value[payload.role_id] = [...list, created]
      return created
    } catch (err) {
      error.value = extractApiError(err, 'Failed to add responsibility')
      return null
    }
  }

  async function removeResponsibility(roleId: number, id: number): Promise<boolean> {
    error.value = null
    try {
      await service.removeResponsibility(id)
      const list = responsibilitiesByRole.value[roleId] ?? []
      responsibilitiesByRole.value[roleId] = list.filter((item) => item.id !== id)
      return true
    } catch (err) {
      error.value = extractApiError(err, 'Failed to delete responsibility')
      return false
    }
  }

  return {
    roles, responsibilitiesByRole, loading, error,
    fetchRoles, fetchResponsibilities, createRole, updateRole, removeRole,
    addResponsibility, removeResponsibility,
  }
})
