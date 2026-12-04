import type { QueryParams } from '~/models/api.model'

/**
 * Abstraction for HTTP communication with the backend API (DIP).
 */
export interface IHttpClient {
  get<T>(path: string, query?: QueryParams): Promise<T>
  post<T>(path: string, body?: Record<string, unknown>): Promise<T>
  put<T>(path: string, body?: Record<string, unknown>): Promise<T>
  delete<T>(path: string): Promise<T>
}

/**
 * Concrete HTTP client backed by Nuxt's `$fetch` with automatic Bearer auth.
 */
export class FetchHttpClient implements IHttpClient {
  constructor(
    private readonly baseURL: string,
    private readonly getToken: () => string | null
  ) {}

  private buildHeaders(): Record<string, string> {
    const token = this.getToken()
    return token ? { Authorization: `Bearer ${token}` } : {}
  }

  async get<T>(path: string, query?: QueryParams): Promise<T> {
    return $fetch<T>(path, {
      baseURL: this.baseURL,
      method: 'GET',
      query: query ? { ...query } : undefined,
      headers: this.buildHeaders(),
    })
  }

  async post<T>(path: string, body?: Record<string, unknown>): Promise<T> {
    return $fetch<T>(path, {
      baseURL: this.baseURL,
      method: 'POST',
      body,
      headers: this.buildHeaders(),
    })
  }

  async put<T>(path: string, body?: Record<string, unknown>): Promise<T> {
    return $fetch<T>(path, {
      baseURL: this.baseURL,
      method: 'PUT',
      body,
      headers: this.buildHeaders(),
    })
  }

  async delete<T>(path: string): Promise<T> {
    return $fetch<T>(path, {
      baseURL: this.baseURL,
      method: 'DELETE',
      headers: this.buildHeaders(),
    })
  }
}

/**
 * Factory creating a configured `IHttpClient` bound to Nuxt runtime config and auth cookie.
 */
export function createHttpClient(): IHttpClient {
  const config = useRuntimeConfig()
  const baseURL = String(config.public.apiBase || 'http://localhost:8080/api/v1')
  return new FetchHttpClient(baseURL, () => {
    const tokenCookie = useCookie<string | null>('kf_token')
    return tokenCookie.value ?? null
  })
}
