<script setup lang="ts">
const sidebarOpen = ref(false)
</script>

<template>
   <div class="app-shell">
      <AppSidebar :open="sidebarOpen" @close="sidebarOpen = false" />
      <div class="app-body">
         <div class="app-canvas">
            <AppTopbar @toggle-sidebar="sidebarOpen = !sidebarOpen" />
            <main class="app-main">
               <div class="app-content">
                  <slot />
               </div>
            </main>
         </div>
      </div>
   </div>
</template>
