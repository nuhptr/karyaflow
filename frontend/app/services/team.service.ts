import type { ApiResponse } from '~/models/api.model'
import type { CreateTeamPayload, Team, UpdateTeamPayload } from '~/models/team.model'
import { createHttpClient, type IHttpClient } from '~/services/http.service'

/**
 * Contract for team API operations.
 */
export interface ITeamService {
  listByCompany(companyId: number): Promise<Team[]>
  create(payload: CreateTeamPayload): Promise<Team>
  update(id: number, payload: UpdateTeamPayload): Promise<Team>
  remove(id: number): Promise<void>
}

/**
 * Concrete team repository backed by an injected `IHttpClient`.
 */
export class TeamService implements ITeamService {
  constructor(private readonly http: IHttpClient) {}

  async listByCompany(companyId: number): Promise<Team[]> {
    const res = await this.http.get<ApiResponse<Team[]>>('/teams', { company_id: companyId })
    return res.data ?? []
  }

  async create(payload: CreateTeamPayload): Promise<Team> {
    const res = await this.http.post<ApiResponse<Team>>('/teams', { ...payload })
    return res.data
  }

  async update(id: number, payload: UpdateTeamPayload): Promise<Team> {
    const res = await this.http.put<ApiResponse<Team>>(`/teams/${id}`, { ...payload })
    return res.data
  }

  async remove(id: number): Promise<void> {
    await this.http.delete<ApiResponse<null>>(`/teams/${id}`)
  }
}

/**
 * Factory producing an `ITeamService` instance.
 */
export function createTeamService(http: IHttpClient = createHttpClient()): ITeamService {
  return new TeamService(http)
}
