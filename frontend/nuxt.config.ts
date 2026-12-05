import tailwindcss from '@tailwindcss/vite'

/**
 * Nuxt 4 configuration for the KaryaFlow HRIS frontend.
 */
export default defineNuxtConfig({
   compatibilityDate: '2025-07-15',
   devtools: { enabled: true },
   modules: ['@pinia/nuxt'],
   components: [{ path: '~/components', pathPrefix: false }],
   css: ['~/assets/css/main.css'],
   vite: {
      plugins: [tailwindcss()],
   },
   runtimeConfig: {
      public: {
         apiBase: 'http://localhost:8080/api/v1',
      },
   },
   typescript: {
      strict: true,
      typeCheck: 'dev',
   },
   app: {
      head: {
         title: 'KaryaFlow — HRIS Platform',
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
