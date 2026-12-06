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

onMounted(async () => {
   if (!companyStore.companies.length) await companyStore.fetchCompanies()
   companyStore.setActiveCompany(companyId.value)
   await Promise.all([
      teamStore.fetchTeams(companyId.value),
      roleStore.fetchRoles(companyId.value),
      employeeStore.fetchEmployees({ company_id: companyId.value }),
   ])
})

/** Builds quick-navigation cards linking to employees, teams, and roles management views. */
const quickLinks = computed(() => [
   {
      title: 'Manage Employees',
      description: 'Search, filter, onboard, and update employee profiles.',
      to: `/companies/${companyId.value}/employees`,
   },
   {
      title: 'Manage Teams',
      description: 'Organize departments and functional squads.',
      to: `/companies/${companyId.value}/teams`,
   },
   {
      title: 'Manage Roles',
      description: 'Define job titles and role responsibilities.',
      to: `/companies/${companyId.value}/roles`,
   },
])
</script>

<template>
   <section class="page-section-spacious">
      <div class="page-heading">
         <div>
            <NuxtLink to="/" class="page-back-link">
               &larr; All companies
            </NuxtLink>
            <h1 class="page-title-offset">
               {{ companyStore.activeCompany?.name || `Company #${companyId}` }}
            </h1>
         </div>
      </div>

      <div class="grid-stats">
         <StatCard label="Total Employees" :value="employeeStore.employees.length" accent="brand" />
         <StatCard label="Verified Staff" :value="employeeStore.verifiedCount" accent="emerald" />
         <StatCard label="Teams" :value="teamStore.teams.length" accent="sky" />
         <StatCard label="Roles" :value="roleStore.roles.length" accent="amber" />
      </div>

      <div class="grid-shortcuts">
         <NuxtLink
            v-for="link in quickLinks"
            :key="link.to"
            :to="link.to"
            class="shortcut-card"
         >
            <h2 class="card-title">{{ link.title }}</h2>
            <p class="shortcut-description">{{ link.description }}</p>
            <span class="shortcut-action">Open &rarr;</span>
         </NuxtLink>
      </div>
   </section>
</template>
