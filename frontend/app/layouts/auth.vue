<template>
   <div
      class="min-h-screen bg-linear-to-br from-brand-50 via-white to-surface-100 flex items-center justify-center p-4"
   >
      <div class="w-full max-w-md">
         <div class="mb-8 text-center">
            <div
               class="mx-auto mb-3 flex size-12 items-center justify-center rounded-2xl bg-brand-600 text-xl font-bold text-white shadow-sm"
            >
               KF
            </div>
            <h1 class="text-2xl font-bold tracking-tight text-ink-900">KaryaFlow</h1>
            <p class="mt-1 text-sm text-ink-600">Modern Human Resource Information System</p>
         </div>
         <div class="rounded-2xl border border-surface-200 bg-white p-6 shadow-sm sm:p-8">
            <slot />
         </div>
      </div>
   </div>
</template>
