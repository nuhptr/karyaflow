<script setup lang="ts">
import { createRoleFormState } from '~/viewmodels/role-form.viewmodel'
import { useRoleStore } from '~/viewmodels/role.viewmodel'

definePageMeta({ middleware: 'auth' })

const route = useRoute()
const roleStore = useRoleStore()
const companyId = computed(() => Number(route.params.id))

onMounted(() => roleStore.fetchRoles(companyId.value))

const {
   modalOpen,
   editingRole,
   formName,
   validationError,
   openCreate,
   openEdit,
   handleSubmit,
   handleDelete,
} = createRoleFormState(roleStore, companyId)
</script>

<template>
   <section class="page-section">
      <div class="page-heading">
         <div>
            <CompanyBreadcrumb :company-id="companyId" current-section="Roles" link-company />
            <h1 class="page-title-offset">Roles &amp; Responsibilities</h1>
            <p class="page-description">Define roles and attach clear responsibilities.</p>
         </div>
         <button type="button" class="btn-primary" @click="openCreate">+ New role</button>
      </div>

      <div v-if="roleStore.error" role="alert" class="alert-error">
         {{ roleStore.error }}
      </div>

      <div v-if="roleStore.loading" class="state-loading">Loading roles...</div>
      <div v-else-if="roleStore.roles.length" class="grid-roles">
         <RoleCard
            v-for="role in roleStore.roles"
            :key="role.id"
            :role="role"
            :responsibilities="roleStore.responsibilitiesByRole[role.id] ?? []"
            @edit="openEdit"
            @delete="handleDelete"
            @add-responsibility="
               (roleId, name) => roleStore.addResponsibility({ role_id: roleId, name })
            "
            @delete-responsibility="
               (roleId, responsibilityId) =>
                  roleStore.removeResponsibility(roleId, responsibilityId)
            "
         />
      </div>
      <div v-else class="empty-state-message">No roles defined yet.</div>

      <BaseModal
         :open="modalOpen"
         :title="editingRole ? 'Edit Role' : 'Create Role'"
         description="Define a role title; responsibilities can be added directly on the role card."
         @close="modalOpen = false"
      >
         <form class="form-stack" @submit.prevent="handleSubmit">
            <FormInput v-model="formName" label="Role title" required placeholder="Senior Engineer" />
            <div v-if="validationError" role="alert" class="alert-error">{{ validationError }}</div>
            <div class="form-actions">
               <button type="button" class="btn-secondary" @click="modalOpen = false">
                  Cancel
               </button>
               <button type="submit" class="btn-primary">
                  {{ editingRole ? 'Save changes' : 'Create' }}
               </button>
            </div>
         </form>
      </BaseModal>
   </section>
</template>
