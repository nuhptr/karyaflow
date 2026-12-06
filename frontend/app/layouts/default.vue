<script setup lang="ts">
const sidebarOpen = ref(false)
</script>

<template>
    <div class="app-shell">
       <AppSidebar :open="sidebarOpen" @close="sidebarOpen = false" />
       <div class="app-body">
          <AppTopbar @toggle-sidebar="sidebarOpen = !sidebarOpen" />
          <main class="app-main">
             <slot />
          </main>
       </div>
    </div>
</template>
