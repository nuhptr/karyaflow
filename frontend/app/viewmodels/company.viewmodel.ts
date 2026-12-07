import { defineStore } from 'pinia'
import { extractApiError } from '~/models/api.model'
import type { Company, CompanyPayload } from '~/models/company.model'
import { createCompanyService, type ICompanyService } from '~/services/company.service'

/**
 * Pinia ViewModel managing companies and active workspace selection.
 */
export const useCompanyStore = defineStore('company', () => {
   const companies = ref<Company[]>([])
   const activeCompanyId = ref<number | null>(null)
   const isFetching = ref(false)
   const initialized = ref(false)
   const loading = computed(() => isFetching.value || !initialized.value)
   const error = ref<string | null>(null)
   const service: ICompanyService = createCompanyService()

   /** Resolves the currently selected company workspace object for overview headers. */
   const activeCompany = computed(
      () => companies.value.find((company) => company.id === activeCompanyId.value) ?? null
   )

   /** Updates the active company workspace identifier when navigating between companies. */
   function setActiveCompany(companyId: number | null): void {
      activeCompanyId.value = companyId
   }

   /** Loads all companies accessible to the authenticated user. */
   async function fetchCompanies(): Promise<void> {
      if (isFetching.value) return

      isFetching.value = true
      error.value = null

      try {
         companies.value = await service.list()
      } catch (requestError) {
         error.value = extractApiError(requestError, 'Failed to load companies')
      } finally {
         isFetching.value = false
         initialized.value = true
      }
   }

   /** Creates a new company workspace and prepends it to the local list. */
   async function createCompany(payload: CompanyPayload): Promise<Company | null> {
      error.value = null
      try {
         const created = await service.create(payload)
         companies.value = [created, ...companies.value]
         return created
      } catch (requestError) {
         error.value = extractApiError(requestError, 'Failed to create company')
         return null
      }
   }

   /** Updates an existing company workspace and synchronizes local store state. */
   async function updateCompany(
      companyId: number,
      payload: CompanyPayload
   ): Promise<Company | null> {
      error.value = null
      try {
         const updated = await service.update(companyId, payload)
         companies.value = companies.value.map((company) =>
            company.id === companyId ? updated : company
         )
         return updated
      } catch (requestError) {
         error.value = extractApiError(requestError, 'Failed to update company')
         return null
      }
   }

   /** Deletes a company workspace and clears active selection if it was selected. */
   async function removeCompany(companyId: number): Promise<boolean> {
      error.value = null
      try {
         await service.remove(companyId)
         companies.value = companies.value.filter((company) => company.id !== companyId)
         if (activeCompanyId.value === companyId) activeCompanyId.value = null
         return true
      } catch (requestError) {
         error.value = extractApiError(requestError, 'Failed to delete company')
         return false
      }
   }

   return {
      companies,
      activeCompany,
      loading,
      error,
      setActiveCompany,
      fetchCompanies,
      createCompany,
      updateCompany,
      removeCompany,
   }
})
