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

  const isAuthenticated = computed(() => Boolean(tokenCookie.value))

  function clearError(): void {
    error.value = null
  }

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
