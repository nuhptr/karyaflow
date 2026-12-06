import type { CreateRolePayload, Role, UpdateRolePayload } from '~/models/role.model'
import { useNotificationStore } from '~/viewmodels/notification.viewmodel'

/** Minimal role store contract required to persist submissions from the role form. */
export interface IRoleFormStore {
   createRole(payload: CreateRolePayload): Promise<Role | null>
   updateRole(roleId: number, payload: UpdateRolePayload): Promise<Role | null>
   removeRole(roleId: number): Promise<boolean>
}

/**
 * Creates the modal form state and CRUD handlers used by the roles page.
 */
export function createRoleFormState(store: IRoleFormStore, companyId: Ref<number>) {
   const notificationStore = useNotificationStore()
   const modalOpen = ref(false)
   const editingRole = ref<Role | null>(null)
   const formName = ref('')
   const validationError = ref<string | null>(null)

   /** Opens the role modal in create mode with an empty title input. */
   function openCreate(): void {
      editingRole.value = null
      formName.value = ''
      validationError.value = null
      modalOpen.value = true
   }

   /** Opens the role modal prefilled with an existing role title for editing. */
   function openEdit(role: Role): void {
      editingRole.value = role
      formName.value = role.name
      validationError.value = null
      modalOpen.value = true
   }

   /** Creates or updates a role record and closes the modal on success. */
   async function handleSubmit(): Promise<void> {
      validationError.value = null
      const name = formName.value.trim()

      if (!name) {
         validationError.value = 'Role title is required.'
         return
      }
      const isEditing = Boolean(editingRole.value)
      const result = editingRole.value
         ? await store.updateRole(editingRole.value.id, { name })
         : await store.createRole({ company_id: companyId.value, name })

      if (result) {
         modalOpen.value = false
         notificationStore.notifySuccess(isEditing ? 'Role updated.' : 'Role created.')
      }
   }

   /** Confirms deletion and removes the selected role from the company. */
   async function handleDelete(role: Role): Promise<void> {
      if (!confirm(`Delete role "${role.name}"?`)) return

      const removed = await store.removeRole(role.id)
      if (removed) notificationStore.notifySuccess(`Role "${role.name}" deleted.`)
   }

   return {
      modalOpen,
      editingRole,
      formName,
      validationError,
      openCreate,
      openEdit,
      handleSubmit,
      handleDelete,
   }
}
