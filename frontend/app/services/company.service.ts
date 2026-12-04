import type { ApiResponse } from '~/models/api.model'
import type { Company, CompanyPayload } from '~/models/company.model'
import { createHttpClient, type IHttpClient } from '~/services/http.service'

/**
 * Contract for company API operations.
 */
export interface ICompanyService {
  list(): Promise<Company[]>
  create(payload: CompanyPayload): Promise<Company>
  update(id: number, payload: CompanyPayload): Promise<Company>
  remove(id: number): Promise<void>
}

/**
 * Concrete company repository backed by an injected `IHttpClient`.
 */
export class CompanyService implements ICompanyService {
  constructor(private readonly http: IHttpClient) {}

  async list(): Promise<Company[]> {
    const res = await this.http.get<ApiResponse<Company[]>>('/companies')
    return res.data ?? []
  }

  async create(payload: CompanyPayload): Promise<Company> {
    const res = await this.http.post<ApiResponse<Company>>('/companies', { ...payload })
    return res.data
  }

  async update(id: number, payload: CompanyPayload): Promise<Company> {
    const res = await this.http.put<ApiResponse<Company>>(`/companies/${id}`, { ...payload })
    return res.data
  }

  async remove(id: number): Promise<void> {
    await this.http.delete<ApiResponse<null>>(`/companies/${id}`)
  }
}

/**
 * Factory producing an `ICompanyService` instance.
 */
export function createCompanyService(http: IHttpClient = createHttpClient()): ICompanyService {
  return new CompanyService(http)
}
