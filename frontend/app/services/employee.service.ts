import type { ApiResponse } from '~/models/api.model'
import type {
   CreateEmployeePayload,
   Employee,
   EmployeeFilter,
   UpdateEmployeePayload,
} from '~/models/employee.model'
import { createHttpClient, type IHttpClient } from '~/services/http.service'

/**
 * Contract for employee API operations.
 */
export interface IEmployeeService {
   /** Lists employees matching the company, team, role, and search filters. */
   list(filter: EmployeeFilter): Promise<Employee[]>
   /** Creates a new employee record. */
   create(payload: CreateEmployeePayload): Promise<Employee>
   /** Updates an existing employee record. */
   update(employeeId: number, payload: UpdateEmployeePayload): Promise<Employee>
   /** Deletes an employee record by its identifier. */
   remove(employeeId: number): Promise<void>
}

/**
 * Concrete employee repository backed by an injected `IHttpClient`.
 */
export class EmployeeService implements IEmployeeService {
   constructor(private readonly http: IHttpClient) {}

   /** Queries employees using optional team, role, and search filters. */
   async list(filter: EmployeeFilter): Promise<Employee[]> {
      const response = await this.http.get<ApiResponse<Employee[]>>('/employees', {
         company_id: filter.company_id,
         team_id: filter.team_id || undefined,
         role_id: filter.role_id || undefined,
         search: filter.search?.trim() || undefined,
      })
      return response.data ?? []
   }

   /** Persists a newly onboarded employee record. */
   async create(payload: CreateEmployeePayload): Promise<Employee> {
      const response = await this.http.post<ApiResponse<Employee>>('/employees', { ...payload })
      return response.data
   }

   /** Persists profile and assignment updates for an existing employee. */
   async update(employeeId: number, payload: UpdateEmployeePayload): Promise<Employee> {
      const response = await this.http.put<ApiResponse<Employee>>(`/employees/${employeeId}`, {
         ...payload,
      })
      return response.data
   }

   /** Permanently deletes an employee record from the backend. */
   async remove(employeeId: number): Promise<void> {
      await this.http.delete<ApiResponse<null>>(`/employees/${employeeId}`)
   }
}

/**
 * Creates an `IEmployeeService` instance wired to the provided or default HTTP client.
 */
export function createEmployeeService(http: IHttpClient = createHttpClient()): IEmployeeService {
   return new EmployeeService(http)
}
