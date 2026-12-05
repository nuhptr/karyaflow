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
   <section class="space-y-6">
      <div class="flex flex-wrap items-center justify-between gap-4">
         <div>
            <h1 class="text-2xl font-bold tracking-tight text-ink-900">Companies</h1>
            <p class="mt-1 text-sm text-ink-600">Select a company workspace or create a new one.</p>
         </div>
         <button
            type="button"
            class="rounded-xl bg-brand-600 px-4 py-2.5 text-sm font-semibold text-white transition hover:bg-brand-700"
            @click="openCreate"
         >
            + New company
         </button>
      </div>

      <div
         v-if="companyStore.error"
         role="alert"
         class="rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 text-sm text-rose-700"
      >
         {{ companyStore.error }}
      </div>

      <div v-if="companyStore.loading" class="py-12 text-center text-sm text-ink-600">
         Loading companies...
      </div>
      <div
         v-else-if="companyStore.companies.length"
         class="grid gap-5 sm:grid-cols-2 lg:grid-cols-3"
      >
         <CompanyCard
            v-for="company in companyStore.companies"
            :key="company.id"
            :company="company"
            @edit="openEdit"
            @delete="handleDelete"
         />
      </div>
      <div
         v-else
         class="rounded-2xl border border-dashed border-surface-200 bg-white p-12 text-center"
      >
         <p class="text-sm font-medium text-ink-700">No companies yet.</p>
         <p class="mt-1 text-xs text-ink-600">
            Create your first company to start managing teams and employees.
         </p>
      </div>

      <BaseModal
         :open="modalOpen"
         :title="editingCompany ? 'Edit Company' : 'Create Company'"
         @close="modalOpen = false"
      >
         <form class="space-y-4" @submit.prevent="handleSubmit">
            <FormInput v-model="formName" label="Company name" required placeholder="Acme Corp" />
            <FormInput v-model="formLogo" label="Logo URL (optional)" placeholder="https://..." />
            <div class="flex justify-end gap-2 pt-2">
               <button
                  type="button"
                  class="rounded-xl border border-surface-200 px-4 py-2 text-sm text-ink-700"
                  @click="modalOpen = false"
               >
                  Cancel
               </button>
               <button
                  type="submit"
                  class="rounded-xl bg-brand-600 px-4 py-2 text-sm font-semibold text-white hover:bg-brand-700"
               >
                  {{ editingCompany ? 'Save changes' : 'Create' }}
               </button>
            </div>
         </form>
      </BaseModal>
   </section>
</template>
