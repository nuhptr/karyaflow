import type { CreateTeamPayload, Team, UpdateTeamPayload } from '~/models/team.model'
import { useNotificationStore } from '~/viewmodels/notification.viewmodel'

/** Minimal team store contract required to persist submissions from the team form. */
export interface ITeamFormStore {
   createTeam(payload: CreateTeamPayload): Promise<Team | null>
   updateTeam(teamId: number, payload: UpdateTeamPayload): Promise<Team | null>
   removeTeam(teamId: number): Promise<boolean>
}

/**
 * Creates the modal form state and CRUD handlers used by the teams page.
 */
export function createTeamFormState(store: ITeamFormStore, companyId: Ref<number>) {
   const notificationStore = useNotificationStore()
   const modalOpen = ref(false)
   const editingTeam = ref<Team | null>(null)
   const formName = ref('')
   const formIcon = ref('')
   const validationError = ref<string | null>(null)

   /** Opens the team modal in create mode with blank fields. */
   function openCreate(): void {
      editingTeam.value = null
      formName.value = ''
      formIcon.value = ''
      validationError.value = null
      modalOpen.value = true
   }

   /** Opens the team modal prefilled with an existing team for editing. */
   function openEdit(team: Team): void {
      editingTeam.value = team
      formName.value = team.name
      formIcon.value = team.icon ?? ''
      validationError.value = null
      modalOpen.value = true
   }

   /** Creates or updates a company team and closes the modal when saved. */
   async function handleSubmit(): Promise<void> {
      validationError.value = null
      const name = formName.value.trim()

      if (!name) {
         validationError.value = 'Team name is required.'
         return
      }
      const isEditing = Boolean(editingTeam.value)
      const icon = formIcon.value.trim() || undefined
      const result = editingTeam.value
         ? await store.updateTeam(editingTeam.value.id, { name, icon })
         : await store.createTeam({ company_id: companyId.value, name, icon })

      if (result) {
         modalOpen.value = false
         notificationStore.notifySuccess(isEditing ? 'Team updated.' : 'Team created.')
      }
   }

   /** Confirms deletion and removes the selected team from the company. */
   async function handleDelete(team: Team): Promise<void> {
      if (!confirm(`Delete team "${team.name}"?`)) return

      const removed = await store.removeTeam(team.id)
      if (removed) notificationStore.notifySuccess(`Team "${team.name}" deleted.`)
   }

   return {
      modalOpen,
      editingTeam,
      formName,
      formIcon,
      validationError,
      openCreate,
      openEdit,
      handleSubmit,
      handleDelete,
   }
}
