<script setup lang="ts">
import { createCompanyFormState } from '~/viewmodels/company-form.viewmodel'
import { useCompanyStore } from '~/viewmodels/company.viewmodel'

definePageMeta({ middleware: 'auth' })

const companyStore = useCompanyStore()

onMounted(() => companyStore.fetchCompanies())

const {
   modalOpen,
   editingCompany,
   formName,
   formLogo,
   validationError,
   openCreate,
   openEdit,
   handleSubmit,
   handleDelete,
} = createCompanyFormState(companyStore)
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
            <div v-if="validationError" role="alert" class="alert-error">{{ validationError }}</div>
            <div class="form-actions">
               <button type="button" class="btn-secondary" @click="modalOpen = false">
                  Cancel
               </button>
               <button type="submit" class="btn-primary">
                  {{ editingCompany ? 'Save changes' : 'Create' }}
               </button>
            </div>
         </form>
      </BaseModal>
   </section>
</template>
