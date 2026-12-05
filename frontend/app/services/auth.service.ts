import type { ApiResponse } from '~/models/api.model'
import type {
   AuthSession,
   LoginPayload,
   RefreshPayload,
   RegisterPayload,
   User,
} from '~/models/auth.model'
import { createHttpClient, type IHttpClient } from '~/services/http.service'

/**
 * Contract for authentication API operations.
 */
export interface IAuthService {
   /** Registers a new user account and returns the issued session. */
   register(payload: RegisterPayload): Promise<AuthSession>
   /** Authenticates user credentials and returns the issued session. */
   login(payload: LoginPayload): Promise<AuthSession>
   /** Exchanges a refresh token for a newly issued authentication session. */
   refresh(refreshToken: string): Promise<AuthSession>
   /** Invalidates the current refresh-token family on the server. */
   logout(refreshToken?: string): Promise<void>
   /** Fetches the profile of the currently authenticated user. */
   me(): Promise<User>
}

/**
 * Concrete authentication repository backed by an injected `IHttpClient`.
 */
export class AuthService implements IAuthService {
   /** Creates an authentication service around the supplied HTTP client abstraction. */
   constructor(private readonly http: IHttpClient) {}

   /** Submits a new account registration request during onboarding. */
   async register(payload: RegisterPayload): Promise<AuthSession> {
      const response = await this.http.post<ApiResponse<AuthSession>>('/auth/register', {
         ...payload,
      })
      return response.data
   }

   /** Submits email and password credentials to sign in a user. */
   async login(payload: LoginPayload): Promise<AuthSession> {
      const response = await this.http.post<ApiResponse<AuthSession>>('/auth/login', { ...payload })
      return response.data
   }

   /** Requests a fresh token pair when the short-lived access token has expired. */
   async refresh(refreshToken: string): Promise<AuthSession> {
      const body: RefreshPayload = { refresh_token: refreshToken }
      const response = await this.http.post<ApiResponse<AuthSession>>('/auth/refresh', {
         ...body,
      })
      return response.data
   }

   /** Requests server-side revocation of the refresh-token family on sign out. */
   async logout(refreshToken?: string): Promise<void> {
      const body = refreshToken ? { refresh_token: refreshToken } : {}
      await this.http.post<ApiResponse<null>>('/auth/logout', body)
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
