import { defineStore } from 'pinia'

/** Visual severity supported by global toast alerts. */
export type NotificationTone = 'success' | 'error'

/** Single toast notification item displayed in the global alert stack. */
export interface NotificationItem {
   readonly id: number
   readonly tone: NotificationTone
   readonly message: string
}

const DEFAULT_DURATION_MS = 3500

/**
 * Pinia ViewModel managing global floating action-feedback toast notifications.
 */
export const useNotificationStore = defineStore('notification', () => {
   const notifications = ref<NotificationItem[]>([])
   let nextIdentifier = 1

   /** Removes a notification from the active stack by its identifier. */
   function dismiss(notificationId: number): void {
      notifications.value = notifications.value.filter((item) => item.id !== notificationId)
   }

   /** Appends a notification and schedules automatic dismissal after a short delay. */
   function push(tone: NotificationTone, message: string): void {
      const notificationId = nextIdentifier++
      notifications.value = [...notifications.value, { id: notificationId, tone, message }]

      if (import.meta.client) {
         setTimeout(() => dismiss(notificationId), DEFAULT_DURATION_MS)
      }
   }

   /** Displays a green success toast confirming a completed user action. */
   function notifySuccess(message: string): void {
      push('success', message)
   }

   /** Displays a red error toast when an action fails. */
   function notifyError(message: string): void {
      push('error', message)
   }

   return { notifications, notifySuccess, notifyError, dismiss }
})
