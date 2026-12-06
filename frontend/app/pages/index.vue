<script setup lang="ts">
import type { Company } from '~/models/company.model'
import { useCompanyStore } from '~/viewmodels/company.viewmodel'

definePageMeta({ middleware: 'auth' })

const companyStore = useCompanyStore()

const modalOpen = ref(false)
const editingCompany = ref<Company | null>(null)
const formName = ref('')
const formLogo = ref('')

onMounted(() => companyStore.fetchCompanies())

/** Opens the company modal in create mode with empty form inputs. */
function openCreate(): void {
   editingCompany.value = null
   formName.value = ''
   formLogo.value = ''
   modalOpen.value = true
}

/** Opens the company modal prefilled with an existing company's details for editing. */
function openEdit(company: Company): void {
   editingCompany.value = company
   formName.value = company.name
   formLogo.value = company.logo ?? ''
   modalOpen.value = true
}

/** Persists a new or edited company workspace and closes the modal on success. */
async function handleSubmit(): Promise<void> {
   const payload = { name: formName.value.trim(), logo: formLogo.value.trim() || undefined }
   if (!payload.name) return

   const result = editingCompany.value
      ? await companyStore.updateCompany(editingCompany.value.id, payload)
      : await companyStore.createCompany(payload)

   if (result) modalOpen.value = false
}

/** Confirms destructive deletion and removes the selected company workspace. */
async function handleDelete(company: Company): Promise<void> {
   if (!confirm(`Delete "${company.name}" and all its associated records?`)) return
   await companyStore.removeCompany(company.id)
}
</script>

<template>
   <section class="page-section">
      <div class="page-heading">
         <div>
            <h1 class="page-title">Companies</h1>
            <p class="page-description">Select a company workspace or create a new one.</p>
         </div>
         <button type="button" class="btn-primary" @click="openCreate">
            + New company
         </button>
      </div>

      <div v-if="companyStore.error" role="alert" class="alert-error">
         {{ companyStore.error }}
      </div>

      <div v-if="companyStore.loading" class="state-loading">Loading companies...</div>
      <div v-else-if="companyStore.companies.length" class="grid-companies">
         <CompanyCard
            v-for="company in companyStore.companies"
            :key="company.id"
            :company="company"
            @edit="openEdit"
            @delete="handleDelete"
         />
      </div>
      <div v-else class="empty-state">
         <p class="empty-state-title">No companies yet.</p>
         <p class="empty-state-copy">
            Create your first company to start managing teams and employees.
         </p>
      </div>

      <BaseModal
         :open="modalOpen"
         :title="editingCompany ? 'Edit Company' : 'Create Company'"
         description="Configure your company workspace name and optional logo."
         @close="modalOpen = false"
      >
         <form class="form-stack" @submit.prevent="handleSubmit">
            <FormInput v-model="formName" label="Company name" required placeholder="Acme Corp" />
            <FormInput v-model="formLogo" label="Logo URL (optional)" placeholder="https://..." />
            <div class="form-actions">
               <button type="button" class="btn-secondary" @click="modalOpen = false">
                  Cancel
               </button>
               <button type="submit" class="btn-primary-sm">
                  {{ editingCompany ? 'Save changes' : 'Create' }}
               </button>
            </div>
         </form>
      </BaseModal>
   </section>
</template>
