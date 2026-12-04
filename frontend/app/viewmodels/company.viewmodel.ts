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
  const loading = ref(false)
  const error = ref<string | null>(null)
  const service: ICompanyService = createCompanyService()

  const activeCompany = computed(
    () => companies.value.find((item) => item.id === activeCompanyId.value) ?? null
  )

  function setActiveCompany(id: number | null): void {
    activeCompanyId.value = id
  }

  async function fetchCompanies(): Promise<void> {
    loading.value = true
    error.value = null
    try {
      companies.value = await service.list()
    } catch (err) {
      error.value = extractApiError(err, 'Failed to load companies')
    } finally {
      loading.value = false
    }
  }

  async function createCompany(payload: CompanyPayload): Promise<Company | null> {
    error.value = null
    try {
      const created = await service.create(payload)
      companies.value = [created, ...companies.value]
      return created
    } catch (err) {
      error.value = extractApiError(err, 'Failed to create company')
      return null
    }
  }

  async function updateCompany(id: number, payload: CompanyPayload): Promise<Company | null> {
    error.value = null
    try {
      const updated = await service.update(id, payload)
      companies.value = companies.value.map((item) => (item.id === id ? updated : item))
      return updated
    } catch (err) {
      error.value = extractApiError(err, 'Failed to update company')
      return null
    }
  }

  async function removeCompany(id: number): Promise<boolean> {
    error.value = null
    try {
      await service.remove(id)
      companies.value = companies.value.filter((item) => item.id !== id)
      if (activeCompanyId.value === id) activeCompanyId.value = null
      return true
    } catch (err) {
      error.value = extractApiError(err, 'Failed to delete company')
      return false
    }
  }

  return {
    companies,
    activeCompanyId,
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
