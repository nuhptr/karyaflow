import { useAuthStore } from '~/viewmodels/auth.viewmodel'

/**
 * Route middleware guarding protected HRIS pages from unauthenticated access.
 */
export default defineNuxtRouteMiddleware(async (to) => {
   const authStore = useAuthStore()

   if (!authStore.isAuthenticated) {
      return navigateTo({ path: '/login', query: { redirect: to.fullPath } })
   }

   if (!authStore.user) {
      const profile = await authStore.fetchMe()
      if (!profile) {
         return navigateTo('/login')
      }
   }
})
