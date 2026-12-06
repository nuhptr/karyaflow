<script setup lang="ts">
import { useNotificationStore } from '~/viewmodels/notification.viewmodel'

/**
 * Global floating toast stack rendering success and error feedback alerts.
 */
const notificationStore = useNotificationStore()
</script>

<template>
   <div
      v-if="notificationStore.notifications.length"
      class="toast-stack"
      aria-live="polite"
      aria-atomic="true"
   >
      <div
         v-for="item in notificationStore.notifications"
         :key="item.id"
         role="status"
         class="toast-card"
         :class="item.tone === 'success' ? 'toast-success' : 'toast-error'"
      >
         <span
            aria-hidden="true"
            class="toast-dot"
            :class="item.tone === 'success' ? 'toast-dot-success' : 'toast-dot-error'"
         />
         <p class="toast-message">{{ item.message }}</p>
         <button
            type="button"
            aria-label="Dismiss notification"
            class="toast-close"
            @click="notificationStore.dismiss(item.id)"
         >
            &times;
         </button>
      </div>
   </div>
</template>
