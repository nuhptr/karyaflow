import type { Company, CompanyPayload } from '~/models/company.model'
import { useNotificationStore } from '~/viewmodels/notification.viewmodel'

/** Minimal company store contract required to persist submissions from the company form. */
export interface ICompanyFormStore {
   /** Creates a new company workspace and returns the persisted record. */
   createCompany(payload: CompanyPayload): Promise<Company | null>
   /** Updates an existing company workspace and returns the persisted record. */
   updateCompany(companyId: number, payload: CompanyPayload): Promise<Company | null>
   /** Deletes a company workspace by identifier and reports success. */
   removeCompany(companyId: number): Promise<boolean>
}

/**
 * Creates the modal form state and CRUD handlers used by the companies directory page.
 */
export function createCompanyFormState(store: ICompanyFormStore) {
   const notificationStore = useNotificationStore()
   const modalOpen = ref(false)
   const editingCompany = ref<Company | null>(null)
   const formName = ref('')
   const formLogo = ref('')
   const validationError = ref<string | null>(null)

   /** Opens the company modal in create mode with empty form inputs. */
   function openCreate(): void {
      editingCompany.value = null
      formName.value = ''
      formLogo.value = ''
      validationError.value = null
      modalOpen.value = true
   }

   /** Opens the company modal prefilled with an existing company's details for editing. */
   function openEdit(company: Company): void {
      editingCompany.value = company
      formName.value = company.name
      formLogo.value = company.logo ?? ''
      validationError.value = null
      modalOpen.value = true
   }

   /** Persists a new or edited company workspace and closes the modal on success. */
   async function handleSubmit(): Promise<void> {
      validationError.value = null
      const payload: CompanyPayload = {
         name: formName.value.trim(),
         logo: formLogo.value.trim() || undefined,
      }

      if (!payload.name) {
         validationError.value = 'Company name is required.'
         return
      }

      const isEditing = Boolean(editingCompany.value)
      const result = editingCompany.value
         ? await store.updateCompany(editingCompany.value.id, payload)
         : await store.createCompany(payload)

      if (result) {
         modalOpen.value = false
         notificationStore.notifySuccess(isEditing ? 'Company updated.' : 'Company created.')
      }
   }

   /** Confirms destructive deletion and removes the selected company workspace. */
   async function handleDelete(company: Company): Promise<void> {
      if (!confirm(`Delete "${company.name}" and all its associated records?`)) return

      const removed = await store.removeCompany(company.id)
      if (removed) notificationStore.notifySuccess(`Company "${company.name}" deleted.`)
   }

   return {
      modalOpen,
      editingCompany,
      formName,
      formLogo,
      validationError,
      openCreate,
      openEdit,
      handleSubmit,
      handleDelete,
   }
}
