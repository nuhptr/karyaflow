import type { ApiResponse } from '~/models/api.model'
import type { Company, CompanyPayload } from '~/models/company.model'
import { createHttpClient, type IHttpClient } from '~/services/http.service'

/**
 * Contract for company API operations.
 */
export interface ICompanyService {
   /** Lists all companies accessible to the authenticated user. */
   list(): Promise<Company[]>
   /** Creates a new company workspace. */
   create(payload: CompanyPayload): Promise<Company>
   /** Updates an existing company's details. */
   update(companyId: number, payload: CompanyPayload): Promise<Company>
   /** Deletes a company workspace by its identifier. */
   remove(companyId: number): Promise<void>
}

/**
 * Concrete company repository backed by an injected `IHttpClient`.
 */
export class CompanyService implements ICompanyService {
   constructor(private readonly http: IHttpClient) {}

   /** Fetches all company workspaces for the dashboard selector. */
   async list(): Promise<Company[]> {
      const response = await this.http.get<ApiResponse<Company[]>>('/companies')
      return response.data ?? []
   }

   /** Persists a newly created company workspace. */
   async create(payload: CompanyPayload): Promise<Company> {
      const response = await this.http.post<ApiResponse<Company>>('/companies', { ...payload })
      return response.data
   }

   /** Updates a company's name or logo metadata. */
   async update(companyId: number, payload: CompanyPayload): Promise<Company> {
      const response = await this.http.put<ApiResponse<Company>>(`/companies/${companyId}`, {
         ...payload,
      })
      return response.data
   }

   /** Permanently deletes a company workspace from the backend. */
   async remove(companyId: number): Promise<void> {
      await this.http.delete<ApiResponse<null>>(`/companies/${companyId}`)
   }
}

/**
 * Creates an `ICompanyService` instance wired to the provided or default HTTP client.
 */
export function createCompanyService(http: IHttpClient = createHttpClient()): ICompanyService {
   return new CompanyService(http)
}
