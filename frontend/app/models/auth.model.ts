/**
 * Authenticated user profile returned by the backend.
 */
export interface User {
   readonly id: number
   readonly name: string
   readonly email: string
   readonly created_at?: string
}

/**
 * Payload for registering a new user account.
 */
export interface RegisterPayload {
   readonly name: string
   readonly email: string
   readonly password: string
}

/**
 * Payload for authenticating an existing user.
 */
export interface LoginPayload {
   readonly email: string
   readonly password: string
}

/**
 * Authentication response containing the bearer token, refresh token, and user profile.
 */
export interface AuthSession {
   readonly token: string
   readonly refresh_token: string
   readonly user: User
}

/**
 * Payload for exchanging a refresh token for a freshly issued access token.
 */
export interface RefreshPayload {
   readonly refresh_token: string
}
