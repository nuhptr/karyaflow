import type { ApiResponse } from '~/models/api.model'
import type {
   AuthSession,
   ForgotPasswordPayload,
   ForgotPasswordResult,
   LoginPayload,
   RegisterPayload,
   ResetPasswordPayload,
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
   /** Invalidates the current refresh-token family on the server. */
   logout(refreshToken?: string): Promise<void>
   /** Fetches the profile of the currently authenticated user. */
   me(): Promise<User>
   /** Requests a password reset token and delivery message for an account email. */
   forgotPassword(payload: ForgotPasswordPayload): Promise<ForgotPasswordResult>
   /** Resets a user's password using a valid one-time reset token. */
   resetPassword(payload: ResetPasswordPayload): Promise<string>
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

   /** Submits a password reset request for the provided email address. */
   async forgotPassword(payload: ForgotPasswordPayload): Promise<ForgotPasswordResult> {
      const response = await this.http.post<ApiResponse<ForgotPasswordResult>>(
         '/auth/forgot-password',
         { ...payload }
      )

      return response.data
   }

   /** Submits a one-time reset token and new password to complete password recovery. */
   async resetPassword(payload: ResetPasswordPayload): Promise<string> {
      const response = await this.http.post<{ readonly message: string }>('/auth/reset-password', {
         ...payload,
      })

      return response.message
   }
}

/**
 * Creates an `IAuthService` instance wired to the provided or default HTTP client.
 */
export function createAuthService(http: IHttpClient = createHttpClient()): IAuthService {
   return new AuthService(http)
}
