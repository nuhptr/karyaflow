import type { ApiResponse } from '~/models/api.model'
import type { AuthSession, RefreshPayload } from '~/models/auth.model'
import {
   clearSessionCookies,
   saveSessionCookies,
   useSessionCookies,
} from '~/services/session-cookie.service'

/** Public refresh endpoint; also lets the HTTP client skip retrying this path itself. */
export const REFRESH_PATH = '/auth/refresh'

/**
 * Contract for renewing an expired access token (DIP).
 */
export interface ITokenRefresher {
   /** Attempts to renew the session and reports whether a fresh token is now available. */
   refresh(): Promise<boolean>
}

/** Refreshers are scoped per Nuxt app so separate SSR requests never share a promise. */
const appRefreshers = new WeakMap<object, ITokenRefresher>()

/**
 * Renews the session cookie pair with a single-flight promise shared by concurrent requests.
 */
export class CookieTokenRefresher implements ITokenRefresher {
   private pending: Promise<boolean> | null = null

   /** Creates a refresher bound to the API base URL used for direct refresh calls. */
   constructor(private readonly baseURL: string) {}

   /** Returns one shared promise so a burst of 401s triggers only one token renewal. */
   refresh(): Promise<boolean> {
      if (!this.pending) {
         this.pending = this.exchange().finally(() => {
            this.pending = null
         })
      }

      return this.pending
   }

   /** Exchanges the refresh token without a Bearer header and rewrites both cookies. */
   private async exchange(): Promise<boolean> {
      const cookies = useSessionCookies()
      const refreshToken = cookies.refresh.value

      if (!refreshToken) {
         clearSessionCookies(cookies)
         return false
      }

      try {
         const body: RefreshPayload = { refresh_token: refreshToken }
         const response = await $fetch<ApiResponse<AuthSession>>(REFRESH_PATH, {
            baseURL: this.baseURL,
            method: 'POST',
            body,
         })

         saveSessionCookies(cookies, response.data)
         return true
      } catch {
         clearSessionCookies(cookies)
         return false
      }
   }
}

/** Creates or reuses the app-scoped `ITokenRefresher` for the current Nuxt context. */
export function createTokenRefresher(): ITokenRefresher {
   const nuxtApp = useNuxtApp() as object

   const existing = appRefreshers.get(nuxtApp)
   if (existing) return existing

   const runtimeConfiguration = useRuntimeConfig()

   const baseURL = String(runtimeConfiguration.public.apiBase || 'http://localhost:8080/api/v1')

   const refresher = new CookieTokenRefresher(baseURL)
   appRefreshers.set(nuxtApp, refresher)

   return refresher
}
