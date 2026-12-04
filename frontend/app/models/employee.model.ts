/**
 * Supported gender values for employee records.
 */
export type EmployeeGender = 'male' | 'female' | 'other'

/**
 * Employee domain entity belonging to a company, team, and role.
 */
export interface Employee {
   readonly id: number
   readonly company_id: number
   readonly team_id: number
   readonly role_id: number
   readonly name: string
   readonly email: string
   readonly gender: EmployeeGender
   readonly age: number
   readonly phone: string
   readonly photo?: string
   readonly is_verified: boolean
   readonly team_name?: string
   readonly role_name?: string
   readonly created_at?: string
}

/**
 * Query filters supported when listing employees.
 */
export interface EmployeeFilter {
   readonly company_id: number
   readonly team_id?: number
   readonly role_id?: number
   readonly search?: string
}

/**
 * Payload for creating a new employee record.
 */
export interface CreateEmployeePayload {
   readonly company_id: number
   readonly team_id: number
   readonly role_id: number
   readonly name: string
   readonly email: string
   readonly gender: EmployeeGender
   readonly age: number
   readonly phone: string
   readonly photo?: string
   readonly is_verified?: boolean
}

/**
 * Payload for updating an existing employee record.
 */
export interface UpdateEmployeePayload {
   readonly team_id: number
   readonly role_id: number
   readonly name: string
   readonly email: string
   readonly gender: EmployeeGender
   readonly age: number
   readonly phone: string
   readonly photo?: string
   readonly is_verified?: boolean
}
