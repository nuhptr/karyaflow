<script setup lang="ts">
import { useCompanyStore } from '~/viewmodels/company.viewmodel'
import { useEmployeeStore } from '~/viewmodels/employee.viewmodel'
import { useRoleStore } from '~/viewmodels/role.viewmodel'
import { useTeamStore } from '~/viewmodels/team.viewmodel'

definePageMeta({ middleware: 'auth' })

const route = useRoute()
const companyStore = useCompanyStore()
const teamStore = useTeamStore()
const roleStore = useRoleStore()
const employeeStore = useEmployeeStore()

/** Resolves the numeric company identifier from the current route. */
const companyId = computed(() => Number(route.params.id))

/** Indicates whether initial overview data is still being fetched from the backend. */
const isLoading = computed(
   () => teamStore.loading || roleStore.loading || employeeStore.loading
)

onMounted(async () => {
   await Promise.all([
      teamStore.fetchTeams(companyId.value),
      roleStore.fetchRoles(companyId.value),
      employeeStore.fetchEmployees({ company_id: companyId.value }),
   ])
})
</script>

<template>
   <section class="page-section-spacious">
      <div class="page-heading">
         <div>
            <CompanyBreadcrumb :company-id="companyId" current-section="Overview" />
            <h1 class="page-title-offset">
               {{ companyStore.activeCompany?.name || `Company #${companyId}` }}
            </h1>
         </div>
      </div>

      <div v-if="isLoading" class="state-loading">Loading...</div>

      <template v-else>
         <div class="grid-stats">
            <StatCard
               label="Total Employees"
               :value="employeeStore.employees.length"
               hint="Active workspace staff"
               accent="brand"
            />
            <StatCard
               label="Verified Staff"
               :value="employeeStore.verifiedCount"
               hint="Completed verification"
               accent="emerald"
            />
            <StatCard
               label="Teams"
               :value="teamStore.teams.length"
               hint="Departments & squads"
               accent="sky"
            />
            <StatCard
               label="Roles"
               :value="roleStore.roles.length"
               hint="Defined positions"
               accent="amber"
            />
         </div>

         <OverviewTables
            :company-id="companyId"
            :employees="employeeStore.employees"
            :teams="teamStore.teams"
            :roles="roleStore.roles"
            :responsibilities-by-role="roleStore.responsibilitiesByRole"
         />
      </template>
   </section>
</template>
