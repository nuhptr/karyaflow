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
  list(filter: EmployeeFilter): Promise<Employee[]>
  create(payload: CreateEmployeePayload): Promise<Employee>
  update(id: number, payload: UpdateEmployeePayload): Promise<Employee>
  remove(id: number): Promise<void>
}

/**
 * Concrete employee repository backed by an injected `IHttpClient`.
 */
export class EmployeeService implements IEmployeeService {
  constructor(private readonly http: IHttpClient) {}

  async list(filter: EmployeeFilter): Promise<Employee[]> {
    const res = await this.http.get<ApiResponse<Employee[]>>('/employees', {
      company_id: filter.company_id,
      team_id: filter.team_id || undefined,
      role_id: filter.role_id || undefined,
      search: filter.search?.trim() || undefined,
    })
    return res.data ?? []
  }

  async create(payload: CreateEmployeePayload): Promise<Employee> {
    const res = await this.http.post<ApiResponse<Employee>>('/employees', { ...payload })
    return res.data
  }

  async update(id: number, payload: UpdateEmployeePayload): Promise<Employee> {
    const res = await this.http.put<ApiResponse<Employee>>(`/employees/${id}`, { ...payload })
    return res.data
  }

  async remove(id: number): Promise<void> {
    await this.http.delete<ApiResponse<null>>(`/employees/${id}`)
  }
}

/**
 * Factory producing an `IEmployeeService` instance.
 */
export function createEmployeeService(http: IHttpClient = createHttpClient()): IEmployeeService {
  return new EmployeeService(http)
}
