import { defineStore } from 'pinia'
import { extractApiError } from '~/models/api.model'
import type { LoginPayload, RegisterPayload, User } from '~/models/auth.model'
import { createAuthService, type IAuthService } from '~/services/auth.service'

/**
 * Pinia ViewModel managing authentication state and session lifecycle.
 */
export const useAuthStore = defineStore('auth', () => {
  const tokenCookie = useCookie<string | null>('kf_token', {
    sameSite: 'lax',
    default: () => null,
  })
  const user = ref<User | null>(null)
  const loading = ref(false)
  const error = ref<string | null>(null)
  const service: IAuthService = createAuthService()

  /** Indicates whether an auth token cookie is currently present for route guarding. */
  const isAuthenticated = computed(() => Boolean(tokenCookie.value))

  /** Clears stale authentication error messages when entering login or register views. */
  function clearError(): void {
    error.value = null
  }

  /** Authenticates a user with email/password and stores the resulting session. */
  async function login(payload: LoginPayload): Promise<boolean> {
    loading.value = true
    error.value = null
    try {
      const session = await service.login(payload)
      tokenCookie.value = session.token
      user.value = session.user
      return true
    } catch (err) {
      error.value = extractApiError(err, 'Invalid email or password')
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
      tokenCookie.value = session.token
      user.value = session.user
      return true
    } catch (err) {
      error.value = extractApiError(err, 'Registration failed')
      return false
    } finally {
      loading.value = false
    }
  }

  /** Hydrates the active user profile from the API or resets invalid sessions. */
  async function fetchMe(): Promise<User | null> {
    if (!tokenCookie.value) return null
    try {
      user.value = await service.me()
      return user.value
    } catch {
      tokenCookie.value = null
      user.value = null
      return null
    }
  }

  /** Signs out the user on the backend and clears local session state. */
  async function logout(): Promise<void> {
    try {
      if (tokenCookie.value) await service.logout()
    } catch {
      // Proceed with local cleanup even if token was already expired
    } finally {
      tokenCookie.value = null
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
