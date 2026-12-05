<script setup lang="ts">
import type { Team } from '~/models/team.model'
import { useTeamStore } from '~/viewmodels/team.viewmodel'

definePageMeta({ middleware: 'auth' })

const route = useRoute()
const teamStore = useTeamStore()

const companyId = computed(() => Number(route.params.id))
const modalOpen = ref(false)
const editingTeam = ref<Team | null>(null)
const formName = ref('')
const formIcon = ref('')

onMounted(() => teamStore.fetchTeams(companyId.value))

/** Opens the team modal in create mode with blank fields. */
function openCreate(): void {
   editingTeam.value = null
   formName.value = ''
   formIcon.value = ''
   modalOpen.value = true
}

/** Opens the team modal prefilled with an existing team for editing. */
function openEdit(team: Team): void {
   editingTeam.value = team
   formName.value = team.name
   formIcon.value = team.icon ?? ''
   modalOpen.value = true
}

/** Creates or updates a company team and closes the modal when saved. */
async function handleSubmit(): Promise<void> {
   const name = formName.value.trim()
   if (!name) return
   const icon = formIcon.value.trim() || undefined
   const result = editingTeam.value
      ? await teamStore.updateTeam(editingTeam.value.id, { name, icon })
      : await teamStore.createTeam({ company_id: companyId.value, name, icon })
   if (result) modalOpen.value = false
}

/** Confirms deletion and removes the selected team from the company. */
async function handleDelete(team: Team): Promise<void> {
   if (!confirm(`Delete team "${team.name}"?`)) return
   await teamStore.removeTeam(team.id)
}
</script>

<template>
   <section class="space-y-6">
      <div class="flex flex-wrap items-center justify-between gap-4">
         <div>
            <h1 class="text-2xl font-bold tracking-tight text-ink-900">Teams</h1>
            <p class="mt-1 text-sm text-ink-600">
               Organize departments and squads in this company.
            </p>
         </div>
         <button
            type="button"
            class="rounded-xl bg-brand-600 px-4 py-2.5 text-sm font-semibold text-white transition hover:bg-brand-700"
            @click="openCreate"
         >
            + New team
         </button>
      </div>

      <div
         v-if="teamStore.error"
         role="alert"
         class="rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 text-sm text-rose-700"
      >
         {{ teamStore.error }}
      </div>

      <div v-if="teamStore.loading" class="py-12 text-center text-sm text-ink-600">
         Loading teams...
      </div>
      <div v-else-if="teamStore.teams.length" class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
         <TeamCard
            v-for="team in teamStore.teams"
            :key="team.id"
            :team="team"
            @edit="openEdit"
            @delete="handleDelete"
         />
      </div>
      <div
         v-else
         class="rounded-2xl border border-dashed border-surface-200 bg-white p-12 text-center text-sm text-ink-600"
      >
         No teams created yet.
      </div>

      <BaseModal
         :open="modalOpen"
         :title="editingTeam ? 'Edit Team' : 'Create Team'"
         @close="modalOpen = false"
      >
         <form class="space-y-4" @submit.prevent="handleSubmit">
            <FormInput v-model="formName" label="Team name" required placeholder="Engineering" />
            <FormInput v-model="formIcon" label="Short icon / code (optional)" placeholder="ENG" />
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
                  {{ editingTeam ? 'Save changes' : 'Create' }}
               </button>
            </div>
         </form>
      </BaseModal>
   </section>
</template>
