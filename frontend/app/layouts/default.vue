<script setup lang="ts">
const sidebarOpen = ref(false)
</script>

<template>
   <div class="flex min-h-screen bg-surface-50 text-ink-900">
      <AppSidebar :open="sidebarOpen" @close="sidebarOpen = false" />
      <div class="flex min-w-0 flex-1 flex-col">
         <AppTopbar @toggle-sidebar="sidebarOpen = !sidebarOpen" />
         <main class="mx-auto w-full max-w-7xl flex-1 p-4 sm:p-6 lg:p-8">
            <slot />
         </main>
      </div>
   </div>
</template>
