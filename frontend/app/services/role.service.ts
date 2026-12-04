import type { ApiResponse } from '~/models/api.model'
import type {
  CreateResponsibilityPayload,
  CreateRolePayload,
  Responsibility,
  Role,
  UpdateRolePayload,
} from '~/models/role.model'
import { createHttpClient, type IHttpClient } from '~/services/http.service'

/**
 * Contract for role and responsibility API operations.
 */
export interface IRoleService {
  listByCompany(companyId: number): Promise<Role[]>
  create(payload: CreateRolePayload): Promise<Role>
  update(id: number, payload: UpdateRolePayload): Promise<Role>
  remove(id: number): Promise<void>
  listResponsibilities(roleId: number): Promise<Responsibility[]>
  addResponsibility(payload: CreateResponsibilityPayload): Promise<Responsibility>
  removeResponsibility(id: number): Promise<void>
}

/**
 * Concrete role & responsibility repository backed by an injected `IHttpClient`.
 */
export class RoleService implements IRoleService {
  constructor(private readonly http: IHttpClient) {}

  async listByCompany(companyId: number): Promise<Role[]> {
    const res = await this.http.get<ApiResponse<Role[]>>('/roles', { company_id: companyId })
    return res.data ?? []
  }

  async create(payload: CreateRolePayload): Promise<Role> {
    const res = await this.http.post<ApiResponse<Role>>('/roles', { ...payload })
    return res.data
  }

  async update(id: number, payload: UpdateRolePayload): Promise<Role> {
    const res = await this.http.put<ApiResponse<Role>>(`/roles/${id}`, { ...payload })
    return res.data
  }

  async remove(id: number): Promise<void> {
    await this.http.delete<ApiResponse<null>>(`/roles/${id}`)
  }

  async listResponsibilities(roleId: number): Promise<Responsibility[]> {
    const res = await this.http.get<ApiResponse<Responsibility[]>>('/responsibilities', {
      role_id: roleId,
    })
    return res.data ?? []
  }

  async addResponsibility(payload: CreateResponsibilityPayload): Promise<Responsibility> {
    const res = await this.http.post<ApiResponse<Responsibility>>('/responsibilities', {
      ...payload,
    })
    return res.data
  }

  async removeResponsibility(id: number): Promise<void> {
    await this.http.delete<ApiResponse<null>>(`/responsibilities/${id}`)
  }
}

/**
 * Factory producing an `IRoleService` instance.
 */
export function createRoleService(http: IHttpClient = createHttpClient()): IRoleService {
  return new RoleService(http)
}
