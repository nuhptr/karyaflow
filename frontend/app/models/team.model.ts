/**
 * Team domain entity belonging to a company.
 */
export interface Team {
   readonly id: number
   readonly company_id: number
   readonly name: string
   readonly icon?: string
   readonly employees_count?: number
   readonly created_at?: string
}

/**
 * Payload for creating a new team under a company.
 */
export interface CreateTeamPayload {
   readonly company_id: number
   readonly name: string
   readonly icon?: string
}

/**
 * Payload for updating an existing team.
 */
export interface UpdateTeamPayload {
   readonly name: string
   readonly icon?: string
}
