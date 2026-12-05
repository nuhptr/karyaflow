import type { ApiResponse } from '~/models/api.model'
import type { CreateTeamPayload, Team, UpdateTeamPayload } from '~/models/team.model'
import { createHttpClient, type IHttpClient } from '~/services/http.service'

/**
 * Contract for team API operations.
 */
export interface ITeamService {
   /** Lists all teams belonging to a given company. */
   listByCompany(companyId: number): Promise<Team[]>
   /** Creates a new team under a company. */
   create(payload: CreateTeamPayload): Promise<Team>
   /** Updates an existing team's name or icon. */
   update(teamId: number, payload: UpdateTeamPayload): Promise<Team>
   /** Deletes a team by its identifier. */
   remove(teamId: number): Promise<void>
}

/**
 * Concrete team repository backed by an injected `IHttpClient`.
 */
export class TeamService implements ITeamService {
   constructor(private readonly http: IHttpClient) {}

   /** Fetches all teams scoped to the active company workspace. */
   async listByCompany(companyId: number): Promise<Team[]> {
      const response = await this.http.get<ApiResponse<Team[]>>('/teams', { company_id: companyId })
      return response.data ?? []
   }

   /** Persists a new team record for a company. */
   async create(payload: CreateTeamPayload): Promise<Team> {
      const response = await this.http.post<ApiResponse<Team>>('/teams', { ...payload })
      return response.data
   }

   /** Persists edits to an existing team record. */
   async update(teamId: number, payload: UpdateTeamPayload): Promise<Team> {
      const response = await this.http.put<ApiResponse<Team>>(`/teams/${teamId}`, { ...payload })
      return response.data
   }

   /** Permanently deletes a team record from the backend. */
   async remove(teamId: number): Promise<void> {
      await this.http.delete<ApiResponse<null>>(`/teams/${teamId}`)
   }
}

/**
 * Creates an `ITeamService` instance wired to the provided or default HTTP client.
 */
export function createTeamService(http: IHttpClient = createHttpClient()): ITeamService {
   return new TeamService(http)
}
