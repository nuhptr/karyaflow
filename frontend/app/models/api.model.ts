/**
 * Standard API success envelope returned by the KaryaFlow backend.
 */
export interface ApiResponse<T> {
  readonly data: T
  readonly message?: string
}

/**
 * Standard API error envelope returned by the KaryaFlow backend.
 */
export interface ApiErrorResponse {
  readonly error: string
}

/**
 * Query parameter map accepted by HTTP GET requests.
 */
export type QueryParams = Readonly<Record<string, string | number | boolean | undefined>>

/**
 * Extracts a safe, user-readable error message from an unknown thrown value.
 */
export function extractApiError(err: unknown, fallback = 'An unexpected error occurred'): string {
  if (typeof err === 'object' && err !== null) {
    const candidate = err as { data?: { error?: string }; message?: string }
    if (typeof candidate.data?.error === 'string' && candidate.data.error.trim().length > 0) {
      return candidate.data.error
    }
    if (typeof candidate.message === 'string' && candidate.message.trim().length > 0) {
      return candidate.message
    }
  }
  return fallback
}
