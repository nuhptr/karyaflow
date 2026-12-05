import type { Ref } from 'vue'
import type { AuthSession } from '~/models/auth.model'

/**
 * Pair of cookies that back the current authentication session.
 */
export interface SessionCookiePair {
   /** Short-lived access token used for Bearer authorization and route guarding. */
   readonly token: Ref<string | null>
   /** Long-lived token used to obtain a new access token after expiry. */
   readonly refresh: Ref<string | null>
}

/** Reads the shared access and refresh cookies with consistent browser attributes. */
export function useSessionCookies(): SessionCookiePair {
   return {
      token: useCookie<string | null>('kf_token', { sameSite: 'lax', default: () => null }),
      refresh: useCookie<string | null>('kf_refresh_token', {
         sameSite: 'lax',
         default: () => null,
      }),
   }
}

/** Persists a newly issued access and refresh token pair into the session cookies. */
export function saveSessionCookies(cookies: SessionCookiePair, session: AuthSession): void {
   cookies.token.value = session.token
   cookies.refresh.value = session.refresh_token
}

/** Removes both session cookies after logout, refresh failure, or an invalid profile. */
export function clearSessionCookies(cookies: SessionCookiePair): void {
   cookies.token.value = null
   cookies.refresh.value = null
}
