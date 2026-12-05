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
      desc: 'Search, filter, onboard, and update employee profiles.',
      to: `/companies/${companyId.value}/employees`,
   },
   {
      title: 'Manage Teams',
      desc: 'Organize departments and functional squads.',
      to: `/companies/${companyId.value}/teams`,
   },
   {
      title: 'Manage Roles',
      desc: 'Define job titles and role responsibilities.',
      to: `/companies/${companyId.value}/roles`,
   },
])
</script>

<template>
   <section class="space-y-8">
      <div class="flex flex-wrap items-center justify-between gap-4">
         <div>
            <NuxtLink to="/" class="text-xs font-semibold text-brand-600 hover:underline">
               &larr; All companies
            </NuxtLink>
            <h1 class="mt-1 text-2xl font-bold tracking-tight text-ink-900">
               {{ companyStore.activeCompany?.name || `Company #${companyId}` }}
            </h1>
         </div>
      </div>

      <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
         <StatCard label="Total Employees" :value="employeeStore.employees.length" accent="brand" />
         <StatCard label="Verified Staff" :value="employeeStore.verifiedCount" accent="emerald" />
         <StatCard label="Teams" :value="teamStore.teams.length" accent="sky" />
         <StatCard label="Roles" :value="roleStore.roles.length" accent="amber" />
      </div>

      <div class="grid gap-5 md:grid-cols-3">
         <NuxtLink
            v-for="link in quickLinks"
            :key="link.to"
            :to="link.to"
            class="rounded-2xl border border-surface-200 bg-white p-6 shadow-xs transition hover:border-brand-500/50"
         >
            <h2 class="text-base font-semibold text-ink-900">{{ link.title }}</h2>
            <p class="mt-1.5 text-sm text-ink-600">{{ link.desc }}</p>
            <span class="mt-4 inline-block text-xs font-semibold text-brand-600">Open &rarr;</span>
         </NuxtLink>
      </div>
   </section>
</template>
