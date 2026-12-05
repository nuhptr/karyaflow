<script setup lang="ts">
import type { Role } from '~/models/role.model'
import { useRoleStore } from '~/viewmodels/role.viewmodel'

definePageMeta({ middleware: 'auth' })

const route = useRoute()
const roleStore = useRoleStore()

const companyId = computed(() => Number(route.params.id))
const modalOpen = ref(false)
const editingRole = ref<Role | null>(null)
const formName = ref('')

onMounted(() => roleStore.fetchRoles(companyId.value))

/** Opens the role modal in create mode with an empty title input. */
function openCreate(): void {
   editingRole.value = null
   formName.value = ''
   modalOpen.value = true
}

/** Opens the role modal prefilled with an existing role title for editing. */
function openEdit(role: Role): void {
   editingRole.value = role
   formName.value = role.name
   modalOpen.value = true
}

/** Creates or updates a role record and closes the modal on success. */
async function handleSubmit(): Promise<void> {
   const name = formName.value.trim()
   if (!name) return
   const result = editingRole.value
      ? await roleStore.updateRole(editingRole.value.id, { name })
      : await roleStore.createRole({ company_id: companyId.value, name })
   if (result) modalOpen.value = false
}

/** Confirms deletion and removes the selected role from the company. */
async function handleDelete(role: Role): Promise<void> {
   if (!confirm(`Delete role "${role.name}"?`)) return
   await roleStore.removeRole(role.id)
}
</script>

<template>
   <section class="space-y-6">
      <div class="flex flex-wrap items-center justify-between gap-4">
         <div>
            <h1 class="text-2xl font-bold tracking-tight text-ink-900">
               Roles &amp; Responsibilities
            </h1>
            <p class="mt-1 text-sm text-ink-600">Define roles and attach clear responsibilities.</p>
         </div>
         <button
            type="button"
            class="rounded-xl bg-brand-600 px-4 py-2.5 text-sm font-semibold text-white transition hover:bg-brand-700"
            @click="openCreate"
         >
            + New role
         </button>
      </div>

      <div
         v-if="roleStore.error"
         role="alert"
         class="rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 text-sm text-rose-700"
      >
         {{ roleStore.error }}
      </div>

      <div v-if="roleStore.loading" class="py-12 text-center text-sm text-ink-600">
         Loading roles...
      </div>
      <div v-else-if="roleStore.roles.length" class="grid gap-5 md:grid-cols-2">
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
            @delete-responsibility="(roleId, id) => roleStore.removeResponsibility(roleId, id)"
         />
      </div>
      <div
         v-else
         class="rounded-2xl border border-dashed border-surface-200 bg-white p-12 text-center text-sm text-ink-600"
      >
         No roles defined yet.
      </div>

      <BaseModal
         :open="modalOpen"
         :title="editingRole ? 'Edit Role' : 'Create Role'"
         @close="modalOpen = false"
      >
         <form class="space-y-4" @submit.prevent="handleSubmit">
            <FormInput
               v-model="formName"
               label="Role title"
               required
               placeholder="Senior Engineer"
            />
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
                  {{ editingRole ? 'Save changes' : 'Create' }}
               </button>
            </div>
         </form>
      </BaseModal>
   </section>
</template>
