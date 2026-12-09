import tailwindcss from '@tailwindcss/vite'

const developmentApiBase = 'http://localhost:8080/api/v1'
const productionApiBase = '/api/v1'

/**
 * Resolves the frontend API base URL. An explicit NUXT_PUBLIC_API_BASE wins;
 * otherwise production builds stay same-origin behind the Vercel Services
 * rewrite (/api/* -> backend) while development hits the Go API directly.
 */
function resolveApiBase(): string {
   if (process.env.NUXT_PUBLIC_API_BASE) return process.env.NUXT_PUBLIC_API_BASE
   return process.env.NODE_ENV === 'production' ? productionApiBase : developmentApiBase
}

/**
 * Nuxt 4 configuration for the Karyaflow HRIS frontend.
 */
export default defineNuxtConfig({
   compatibilityDate: '2025-07-15',
   devtools: { enabled: true },
   modules: ['@pinia/nuxt'],
   dir: {
      layouts: 'views/layouts',
      pages: 'views/pages',
   },
   components: [{ path: '~/views/components', pathPrefix: false }],
   css: ['~/styles/main.css'],
   vite: {
      plugins: [tailwindcss()],
   },
   runtimeConfig: {
      public: {
         apiBase: resolveApiBase(),
      },
   },
   typescript: {
      strict: true,
      typeCheck: 'dev',
   },
   app: {
      head: {
         title: 'Karyaflow — HRIS Platform',
         link: [{ rel: 'icon', type: 'image/svg+xml', href: '/logo.svg' }],
         meta: [
            { name: 'viewport', content: 'width=device-width, initial-scale=1' },
            {
               name: 'description',
               content: 'Modern Human Resource Information System for teams, roles, and employees.',
            },
         ],
      },
   },
})
