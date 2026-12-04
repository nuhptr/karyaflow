import type { QueryParams } from '~/models/api.model'

/**
 * Abstraction for HTTP communication with the backend API (DIP).
 */
export interface IHttpClient {
  /** Sends an authenticated HTTP GET request to fetch a resource or collection. */
  get<TResponse>(path: string, query?: QueryParams): Promise<TResponse>
  /** Sends an authenticated HTTP POST request to create a resource or trigger an action. */
  post<TResponse>(path: string, body?: Record<string, unknown>): Promise<TResponse>
  /** Sends an authenticated HTTP PUT request to update an existing resource. */
  put<TResponse>(path: string, body?: Record<string, unknown>): Promise<TResponse>
  /** Sends an authenticated HTTP DELETE request to remove a resource. */
  delete<TResponse>(path: string): Promise<TResponse>
}

/**
 * Concrete HTTP client backed by Nuxt's `$fetch` with automatic Bearer auth.
 */
export class FetchHttpClient implements IHttpClient {
  constructor(
    private readonly baseURL: string,
    private readonly getToken: () => string | null
  ) {}

  /** Builds request headers attaching the Bearer token when an auth session exists. */
  private buildHeaders(): Record<string, string> {
    const token = this.getToken()
    return token ? { Authorization: `Bearer ${token}` } : {}
  }

  /** Executes a GET request with optional query parameters against the backend API. */
  async get<TResponse>(path: string, query?: QueryParams): Promise<TResponse> {
    return $fetch<TResponse>(path, {
      baseURL: this.baseURL,
      method: 'GET',
      query: query ? { ...query } : undefined,
      headers: this.buildHeaders(),
    })
  }

  /** Executes a POST request with a JSON payload against the backend API. */
  async post<TResponse>(path: string, body?: Record<string, unknown>): Promise<TResponse> {
    return $fetch<TResponse>(path, {
      baseURL: this.baseURL,
      method: 'POST',
      body,
      headers: this.buildHeaders(),
    })
  }

  /** Executes a PUT request to persist updates to an existing backend resource. */
  async put<TResponse>(path: string, body?: Record<string, unknown>): Promise<TResponse> {
    return $fetch<TResponse>(path, {
      baseURL: this.baseURL,
      method: 'PUT',
      body,
      headers: this.buildHeaders(),
    })
  }

  /** Executes a DELETE request to remove a backend resource by path. */
  async delete<TResponse>(path: string): Promise<TResponse> {
    return $fetch<TResponse>(path, {
      baseURL: this.baseURL,
      method: 'DELETE',
      headers: this.buildHeaders(),
    })
  }
}

/**
 * Creates a configured `IHttpClient` bound to Nuxt runtime config and the auth token cookie.
 */
export function createHttpClient(): IHttpClient {
  const config = useRuntimeConfig()
  const baseURL = String(config.public.apiBase || 'http://localhost:8080/api/v1')
  return new FetchHttpClient(baseURL, () => {
    const tokenCookie = useCookie<string | null>('kf_token')
    return tokenCookie.value ?? null
  })
}
