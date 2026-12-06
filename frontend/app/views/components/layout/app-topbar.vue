<script setup lang="ts">
/**
 * Compact mobile-only header bar with sidebar drawer toggle and brand label.
 */
const emit = defineEmits<{
   toggleSidebar: []
}>()
</script>

<template>
   <header class="topbar">
      <div class="topbar-group">
         <button
            type="button"
            aria-label="Toggle navigation menu"
            class="topbar-menu"
            @click="emit('toggleSidebar')"
         >
            &#9776;
         </button>
         <span class="topbar-label">Karyaflow</span>
      </div>
   </header>
</template>
