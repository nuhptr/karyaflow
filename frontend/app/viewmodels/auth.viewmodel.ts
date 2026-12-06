import { defineStore } from 'pinia'

import { extractApiError } from '~/models/api.model'
import type {
   AuthSession, ForgotPasswordPayload, ForgotPasswordResult,
   LoginPayload, RegisterPayload, ResetPasswordPayload, User,
} from '~/models/auth.model'
import { createAuthService, type IAuthService } from '~/services/auth.service'
import {
   clearSessionCookies, saveSessionCookies, useSessionCookies,
} from '~/services/session-cookie.service'
import { useNotificationStore } from '~/viewmodels/notification.viewmodel'

/**
 * Pinia ViewModel managing authentication state and session lifecycle.
 */
export const useAuthStore = defineStore('auth', () => {
   const cookies = useSessionCookies()
   const notificationStore = useNotificationStore()
   const user = ref<User | null>(null)
   const loading = ref(false)
   const error = ref<string | null>(null)
   const service: IAuthService = createAuthService()

   /** Indicates whether an access token cookie is currently present for route guarding. */
   const isAuthenticated = computed(() => Boolean(cookies.token.value))

   /** Clears stale authentication error messages when entering authentication views. */
   function clearError(): void {
      error.value = null
   }

   /** Executes an authentication request while managing shared loading and error state. */
   async function runAuthRequest<TResult>(
      operation: () => Promise<TResult>,
      fallbackMessage: string,
      successMessage?: string
   ): Promise<TResult | null> {
      loading.value = true
      error.value = null

      try {
         const result = await operation()
         if (successMessage) notificationStore.notifySuccess(successMessage)
         return result
      } catch (requestError) {
         error.value = extractApiError(requestError, fallbackMessage)
         return null
      } finally {
         loading.value = false
      }
   }

   /** Persists a session returned by login or registration into cookies and store state. */
   async function authenticate(
      operation: () => Promise<AuthSession>,
      fallbackMessage: string,
      successMessage: string
   ): Promise<boolean> {
      const session = await runAuthRequest(operation, fallbackMessage, successMessage)
      if (!session) return false
      saveSessionCookies(cookies, session)
      user.value = session.user
      return true
   }

   /** Authenticates a user with email/password and stores the resulting token pair. */
   function login(payload: LoginPayload): Promise<boolean> {
      return authenticate(() => service.login(payload), 'Invalid email or password', 'Signed in successfully.')
   }

   /** Registers a new account and initializes the authenticated user session. */
   function register(payload: RegisterPayload): Promise<boolean> {
      return authenticate(() => service.register(payload), 'Registration failed', 'Account created successfully.')
   }

   /** Requests password reset instructions for the given email address. */
   function requestPasswordReset(payload: ForgotPasswordPayload): Promise<ForgotPasswordResult | null> {
      return runAuthRequest(() => service.forgotPassword(payload), 'Password reset request failed', 'Password reset instructions generated.')
   }

   /** Resets an account password using a one-time reset token. */
   async function resetPassword(payload: ResetPasswordPayload): Promise<boolean> {
      const result = await runAuthRequest(() => service.resetPassword(payload), 'Password reset failed', 'Password updated successfully.')
      return result !== null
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
         notificationStore.notifySuccess('Signed out.')
      }
   }

   return {
      user, loading, error, isAuthenticated, clearError,
      login, register, requestPasswordReset, resetPassword, fetchMe, logout,
   }
})
