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
   /** Lists all roles belonging to a company. */
   listByCompany(companyId: number): Promise<Role[]>
   /** Creates a new role under a company. */
   create(payload: CreateRolePayload): Promise<Role>
   /** Updates an existing role's title. */
   update(roleId: number, payload: UpdateRolePayload): Promise<Role>
   /** Deletes a role by its identifier. */
   remove(roleId: number): Promise<void>
   /** Lists all responsibilities assigned to a role. */
   listResponsibilities(roleId: number): Promise<Responsibility[]>
   /** Attaches a new responsibility item to a role. */
   addResponsibility(payload: CreateResponsibilityPayload): Promise<Responsibility>
   /** Removes a responsibility item by its identifier. */
   removeResponsibility(responsibilityId: number): Promise<void>
}

/**
 * Concrete role & responsibility repository backed by an injected `IHttpClient`.
 */
export class RoleService implements IRoleService {
   constructor(private readonly http: IHttpClient) {}

   /** Fetches all roles defined for the specified company. */
   async listByCompany(companyId: number): Promise<Role[]> {
      const response = await this.http.get<ApiResponse<Role[]>>('/roles', { company_id: companyId })
      return response.data ?? []
   }

   /** Persists a new role within a company. */
   async create(payload: CreateRolePayload): Promise<Role> {
      const response = await this.http.post<ApiResponse<Role>>('/roles', { ...payload })
      return response.data
   }

   /** Persists title changes for an existing role. */
   async update(roleId: number, payload: UpdateRolePayload): Promise<Role> {
      const response = await this.http.put<ApiResponse<Role>>(`/roles/${roleId}`, { ...payload })
      return response.data
   }

   /** Permanently deletes a role from the backend. */
   async remove(roleId: number): Promise<void> {
      await this.http.delete<ApiResponse<null>>(`/roles/${roleId}`)
   }

   /** Fetches all responsibilities attached to a specific role. */
   async listResponsibilities(roleId: number): Promise<Responsibility[]> {
      const response = await this.http.get<ApiResponse<Responsibility[]>>('/responsibilities', {
         role_id: roleId,
      })
      return response.data ?? []
   }

   /** Creates and attaches a new responsibility under a role. */
   async addResponsibility(payload: CreateResponsibilityPayload): Promise<Responsibility> {
      const response = await this.http.post<ApiResponse<Responsibility>>('/responsibilities', {
         ...payload,
      })
      return response.data
   }

   /** Permanently deletes a responsibility item from a role. */
   async removeResponsibility(responsibilityId: number): Promise<void> {
      await this.http.delete<ApiResponse<null>>(`/responsibilities/${responsibilityId}`)
   }
}

/**
 * Creates an `IRoleService` instance wired to the provided or default HTTP client.
 */
export function createRoleService(http: IHttpClient = createHttpClient()): IRoleService {
   return new RoleService(http)
}
