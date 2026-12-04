import type { ApiResponse } from '~/models/api.model'
import type { AuthSession, LoginPayload, RegisterPayload, User } from '~/models/auth.model'
import { createHttpClient, type IHttpClient } from '~/services/http.service'

/**
 * Contract for authentication API operations.
 */
export interface IAuthService {
  register(payload: RegisterPayload): Promise<AuthSession>
  login(payload: LoginPayload): Promise<AuthSession>
  logout(): Promise<void>
  me(): Promise<User>
}

/**
 * Concrete authentication repository backed by an injected `IHttpClient`.
 */
export class AuthService implements IAuthService {
  constructor(private readonly http: IHttpClient) {}

  async register(payload: RegisterPayload): Promise<AuthSession> {
    const res = await this.http.post<ApiResponse<AuthSession>>('/auth/register', { ...payload })
    return res.data
  }

  async login(payload: LoginPayload): Promise<AuthSession> {
    const res = await this.http.post<ApiResponse<AuthSession>>('/auth/login', { ...payload })
    return res.data
  }

  async logout(): Promise<void> {
    await this.http.post<ApiResponse<null>>('/auth/logout', {})
  }

  async me(): Promise<User> {
    const res = await this.http.get<ApiResponse<User>>('/auth/me')
    return res.data
  }
}

/**
 * Factory producing an `IAuthService` instance.
 */
export function createAuthService(http: IHttpClient = createHttpClient()): IAuthService {
  return new AuthService(http)
}
