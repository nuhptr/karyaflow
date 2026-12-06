import { defineStore } from 'pinia'

import { extractApiError } from '~/models/api.model'
import type { LoginPayload, RegisterPayload, User } from '~/models/auth.model'
import { createAuthService, type IAuthService } from '~/services/auth.service'
import {
   clearSessionCookies,
   saveSessionCookies,
   useSessionCookies,
} from '~/services/session-cookie.service'

/**
 * Pinia ViewModel managing authentication state and session lifecycle.
 */
export const useAuthStore = defineStore('auth', () => {
   const cookies = useSessionCookies()
   const user = ref<User | null>(null)
   const loading = ref(false)
   const error = ref<string | null>(null)
   const service: IAuthService = createAuthService()

   /** Indicates whether an access token cookie is currently present for route guarding. */
   const isAuthenticated = computed(() => Boolean(cookies.token.value))

   /** Clears stale authentication error messages when entering login or register views. */
   function clearError(): void {
      error.value = null
   }

   /** Authenticates a user with email/password and stores the resulting token pair. */
   async function login(payload: LoginPayload): Promise<boolean> {
      loading.value = true
      error.value = null

      try {
         const session = await service.login(payload)
         saveSessionCookies(cookies, session)
         user.value = session.user
         return true
      } catch (requestError) {
         error.value = extractApiError(requestError, 'Invalid email or password')
         return false
      } finally {
         loading.value = false
      }
   }

   /** Registers a new account and initializes the authenticated user session. */
   async function register(payload: RegisterPayload): Promise<boolean> {
      loading.value = true
      error.value = null

      try {
         const session = await service.register(payload)
         saveSessionCookies(cookies, session)
         user.value = session.user
         return true
      } catch (requestError) {
         error.value = extractApiError(requestError, 'Registration failed')
         return false
      } finally {
         loading.value = false
      }
   }

   /** Hydrates the active user profile from the API or resets invalid sessions. */
   async function fetchMe(): Promise<User | null> {
      if (!cookies.token.value) return null
      try {
         user.value = await service.me()
         return user.value
      } catch {
         clearSessionCookies(cookies)
         user.value = null
         return null
      }
   }

   /** Revokes the remote refresh-token family and clears both local session cookies. */
   async function logout(): Promise<void> {
      try {
         if (cookies.token.value) await service.logout(cookies.refresh.value ?? undefined)
      } catch {
         // Proceed with local cleanup even if the token was already revoked or expired
      } finally {
         clearSessionCookies(cookies)
         user.value = null
      }
   }

   return {
      user,
      loading,
      error,
      isAuthenticated,
      clearError,
      login,
      register,
      fetchMe,
      logout,
   }
})
