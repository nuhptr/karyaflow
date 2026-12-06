<script setup lang="ts">
import { useCompanyStore } from '~/viewmodels/company.viewmodel'

/**
 * Consistent workspace breadcrumb trail (`Companies / <Company Name> / <Section>`).
 */
const props = defineProps<{
   companyId: number
   currentSection: string
   linkCompany?: boolean
}>()

const companyStore = useCompanyStore()

watch(
   () => props.companyId,
   async (nextCompanyId) => {
      companyStore.setActiveCompany(nextCompanyId)

      if (import.meta.client && !companyStore.companies.length) {
         await companyStore.fetchCompanies()
      }
   },
   { immediate: true }
)

/** Resolves the active company display name with a numeric fallback while loading. */
const companyName = computed(
   () => companyStore.activeCompany?.name || `Company #${props.companyId}`
)
</script>

<template>
   <nav aria-label="Breadcrumb" class="page-breadcrumb">
      <NuxtLink to="/" class="page-breadcrumb-link">Companies</NuxtLink>
      <span aria-hidden="true" class="page-breadcrumb-separator">/</span>
      <NuxtLink
         v-if="linkCompany"
         :to="`/companies/${companyId}`"
         class="page-breadcrumb-link"
      >
         {{ companyName }}
      </NuxtLink>
      <span v-else class="font-medium text-ink-600">{{ companyName }}</span>
      <span aria-hidden="true" class="page-breadcrumb-separator">/</span>
      <span class="page-breadcrumb-current">{{ currentSection }}</span>
   </nav>
</template>
