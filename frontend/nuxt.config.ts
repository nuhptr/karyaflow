import tailwindcss from '@tailwindcss/vite'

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
         // Local dev hits the Go API directly; on the single-domain Vercel
         // Services deployment set NUXT_PUBLIC_API_BASE to "/api/v1" (same origin).
         apiBase: process.env.NUXT_PUBLIC_API_BASE || 'http://localhost:8080/api/v1',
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
