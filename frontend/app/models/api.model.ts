/**
 * Standard API success envelope returned by the Karyaflow backend.
 */
export interface ApiResponse<TData> {
   readonly data: TData
   readonly message?: string
}

/**
 * Query parameter map accepted by HTTP GET requests.
 */
export type QueryParams = Readonly<Record<string, string | number | boolean | undefined>>

/**
 * Normalizes thrown API or runtime errors into a user-readable message for ViewModel alert banners.
 */
export function extractApiError(
   caughtError: unknown,
   fallback = 'An unexpected error occurred'
): string {
   if (typeof caughtError === 'object' && caughtError !== null) {
      const candidate = caughtError as { data?: { error?: string }; message?: string }
      if (typeof candidate.data?.error === 'string' && candidate.data.error.trim().length > 0) {
         return candidate.data.error
      }
      if (typeof candidate.message === 'string' && candidate.message.trim().length > 0) {
         return candidate.message
      }
   }
   return fallback
}
