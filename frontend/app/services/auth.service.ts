import type { ApiResponse } from '~/models/api.model'
import type { AuthSession, LoginPayload, RegisterPayload, User } from '~/models/auth.model'
import { createHttpClient, type IHttpClient } from '~/services/http.service'

/**
 * Contract for authentication API operations.
 */
export interface IAuthService {
  /** Registers a new user account and returns the issued session. */
  register(payload: RegisterPayload): Promise<AuthSession>
  /** Authenticates user credentials and returns the issued session. */
  login(payload: LoginPayload): Promise<AuthSession>
  /** Invalidates the current bearer token on the server. */
  logout(): Promise<void>
  /** Fetches the profile of the currently authenticated user. */
  me(): Promise<User>
}

/**
 * Concrete authentication repository backed by an injected `IHttpClient`.
 */
export class AuthService implements IAuthService {
  constructor(private readonly http: IHttpClient) {}

  /** Submits a new account registration request during onboarding. */
  async register(payload: RegisterPayload): Promise<AuthSession> {
    const response = await this.http.post<ApiResponse<AuthSession>>('/auth/register', { ...payload })
    return response.data
  }

  /** Submits email and password credentials to sign in a user. */
  async login(payload: LoginPayload): Promise<AuthSession> {
    const response = await this.http.post<ApiResponse<AuthSession>>('/auth/login', { ...payload })
    return response.data
  }

  /** Requests server-side session revocation when the user signs out. */
  async logout(): Promise<void> {
    await this.http.post<ApiResponse<null>>('/auth/logout', {})
  }

  /** Retrieves the active user's profile to hydrate authenticated sessions. */
  async me(): Promise<User> {
    const response = await this.http.get<ApiResponse<User>>('/auth/me')
    return response.data
  }
}

/**
 * Creates an `IAuthService` instance wired to the provided or default HTTP client.
 */
export function createAuthService(http: IHttpClient = createHttpClient()): IAuthService {
  return new AuthService(http)
}
