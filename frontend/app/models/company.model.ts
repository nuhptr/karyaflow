/**
 * Company domain entity managed within Karyaflow.
 */
export interface Company {
   readonly id: number
   readonly name: string
   readonly logo?: string
   readonly teams_count?: number
   readonly roles_count?: number
   readonly employees_count?: number
   readonly created_at?: string
}

/**
 * Payload for creating or updating a company.
 */
export interface CompanyPayload {
   readonly name: string
   readonly logo?: string
}
