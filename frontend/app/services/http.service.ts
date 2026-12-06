import type { QueryParams } from '~/models/api.model'
import { useSessionCookies } from '~/services/session-cookie.service'
import { createTokenRefresher, REFRESH_PATH } from '~/services/token-refresh.service'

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

/** HTTP verbs routed through the client's single request pipeline. */
type RequestMethod = 'GET' | 'POST' | 'PUT' | 'DELETE'

/** Detects an HTTP 401 response thrown by ofetch without relying on concrete error classes. */
function isUnauthorized(caughtError: unknown): boolean {
   if (typeof caughtError !== 'object' || caughtError === null) return false
   const candidate = caughtError as { response?: { status?: number } }
   return candidate.response?.status === 401
}

/**
 * Concrete HTTP client backed by `$fetch`, with Bearer auth and a single 401 retry.
 */
export class FetchHttpClient implements IHttpClient {
   /** Wires the base URL, token reader, and injected unauthorized-recovery callback. */
   constructor(
      private readonly baseURL: string,
      private readonly getToken: () => string | null,
      private readonly onUnauthorized: () => Promise<boolean>
   ) {}

   /** Builds request headers attaching the Bearer token held at call time. */
   private buildHeaders(): Record<string, string> {
      const token = this.getToken()
      return token ? { Authorization: `Bearer ${token}` } : {}
   }

   /** Executes one HTTP call with headers freshly built from current session state. */
   private send<TResponse>(
      method: RequestMethod,
      path: string,
      body?: Record<string, unknown>,
      query?: QueryParams
   ): Promise<TResponse> {
      return $fetch<TResponse>(path, {
         baseURL: this.baseURL,
         method,
         body,
         query,
         headers: this.buildHeaders(),
      })
   }

   /** Refreshes once on 401 and replays the request so the retry uses the new token. */
   private async request<TResponse>(
      method: RequestMethod,
      path: string,
      body?: Record<string, unknown>,
      query?: QueryParams
   ): Promise<TResponse> {
      try {
         return await this.send<TResponse>(method, path, body, query)
      } catch (requestError) {
         if (path === REFRESH_PATH || !isUnauthorized(requestError)) throw requestError
         if (!(await this.onUnauthorized())) throw requestError
         return this.send<TResponse>(method, path, body, query)
      }
   }

   /** Executes a GET request with optional query parameters against the backend API. */
   async get<TResponse>(path: string, query?: QueryParams): Promise<TResponse> {
      return this.request<TResponse>('GET', path, undefined, query)
   }

   /** Executes a POST request with a JSON payload against the backend API. */
   async post<TResponse>(path: string, body?: Record<string, unknown>): Promise<TResponse> {
      return this.request<TResponse>('POST', path, body)
   }

   /** Executes a PUT request to persist updates to an existing backend resource. */
   async put<TResponse>(path: string, body?: Record<string, unknown>): Promise<TResponse> {
      return this.request<TResponse>('PUT', path, body)
   }

   /** Executes a DELETE request to remove a backend resource by path. */
   async delete<TResponse>(path: string): Promise<TResponse> {
      return this.request<TResponse>('DELETE', path)
   }
}

/** Creates an `IHttpClient` wired to runtime config and the app-scoped token refresher. */
export function createHttpClient(): IHttpClient {
   const runtimeConfiguration = useRuntimeConfig()
   const baseURL = String(runtimeConfiguration.public.apiBase || 'http://localhost:8080/api/v1')
   const refresher = createTokenRefresher()
   return new FetchHttpClient(
      baseURL,
      () => useSessionCookies().token.value ?? null,
      () => refresher.refresh()
   )
}
