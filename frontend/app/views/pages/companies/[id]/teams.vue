<script setup lang="ts">
import { createTeamFormState } from '~/viewmodels/team-form.viewmodel'
import { useTeamStore } from '~/viewmodels/team.viewmodel'

definePageMeta({ middleware: 'auth' })

const route = useRoute()
const teamStore = useTeamStore()
const companyId = computed(() => Number(route.params.id))

onMounted(() => teamStore.fetchTeams(companyId.value))

const {
   modalOpen,
   editingTeam,
   formName,
   formIcon,
   validationError,
   openCreate,
   openEdit,
   handleSubmit,
   handleDelete,
} = createTeamFormState(teamStore, companyId)
</script>

<template>
   <section class="page-section">
      <div class="page-heading">
         <div>
            <CompanyBreadcrumb :company-id="companyId" current-section="Teams" link-company />
            <h1 class="page-title-offset">Teams</h1>
            <p class="page-description">Organize departments and squads in this company.</p>
         </div>
         <button type="button" class="btn-primary" @click="openCreate">+ New team</button>
      </div>

      <div v-if="teamStore.error" role="alert" class="alert-error">
         {{ teamStore.error }}
      </div>

      <div v-if="teamStore.loading" class="state-loading">Loading teams...</div>
      <div v-else-if="teamStore.teams.length" class="grid-teams">
         <TeamCard
            v-for="team in teamStore.teams"
            :key="team.id"
            :team="team"
            @edit="openEdit"
            @delete="handleDelete"
         />
      </div>
      <div v-else class="empty-state-message">No teams created yet.</div>

      <BaseModal
         :open="modalOpen"
         :title="editingTeam ? 'Edit Team' : 'Create Team'"
         description="Set a department name and short code for quick identification."
         @close="modalOpen = false"
      >
         <form class="form-stack" @submit.prevent="handleSubmit">
            <FormInput v-model="formName" label="Team name" required placeholder="Engineering" />
            <FormInput v-model="formIcon" label="Short icon / code (optional)" placeholder="ENG" />
            <div v-if="validationError" role="alert" class="alert-error">{{ validationError }}</div>
            <div class="form-actions">
               <button type="button" class="btn-secondary" @click="modalOpen = false">
                  Cancel
               </button>
               <button type="submit" class="btn-primary">
                  {{ editingTeam ? 'Save changes' : 'Create' }}
               </button>
            </div>
         </form>
      </BaseModal>
   </section>
</template>
