/**
 * Responsibility item attached to a specific role.
 */
export interface Responsibility {
   readonly id: number
   readonly role_id: number
   readonly name: string
   readonly created_at?: string
}

/**
 * Role domain entity belonging to a company.
 */
export interface Role {
   readonly id: number
   readonly company_id: number
   readonly name: string
   readonly responsibilities?: readonly Responsibility[]
   readonly employees_count?: number
   readonly created_at?: string
}

/**
 * Payload for creating a new role under a company.
 */
export interface CreateRolePayload {
   readonly company_id: number
   readonly name: string
}

/**
 * Payload for updating an existing role.
 */
export interface UpdateRolePayload {
   readonly name: string
}

/**
 * Payload for adding a responsibility to a role.
 */
export interface CreateResponsibilityPayload {
   readonly role_id: number
   readonly name: string
}
