<script setup lang="ts">
/**
 * Reusable accessible modal dialog backed by the native HTML `<dialog>` element.
 */
const props = defineProps<{
   open: boolean
   title: string
}>()

const emit = defineEmits<{
   close: []
}>()

const dialogRef = ref<HTMLDialogElement | null>(null)

watch(
   () => props.open,
   (isOpen) => {
      const dialogElement = dialogRef.value
      if (!dialogElement) return
      if (isOpen && !dialogElement.open) {
         dialogElement.showModal()
      } else if (!isOpen && dialogElement.open) {
         dialogElement.close()
      }
   }
)

onMounted(() => {
   if (props.open && dialogRef.value && !dialogRef.value.open) {
      dialogRef.value.showModal()
   }
})

/** Closes the modal when the user clicks directly on the native dialog backdrop. */
function handleBackdropClick(event: MouseEvent): void {
   if (event.target === dialogRef.value) {
      emit('close')
   }
}
</script>

<template>
   <dialog
      ref="dialogRef"
      class="m-auto w-full max-w-lg rounded-2xl border border-surface-200 bg-white p-0 text-ink-900 shadow-xl"
      @cancel.prevent="emit('close')"
      @click="handleBackdropClick"
   >
      <div class="flex items-center justify-between border-b border-surface-200 px-6 py-4">
         <h2 class="text-lg font-semibold text-ink-900">{{ title }}</h2>
         <button
            type="button"
            aria-label="Close modal"
            class="flex size-8 items-center justify-center rounded-lg text-ink-600 transition hover:bg-surface-100 hover:text-ink-900"
            @click="emit('close')"
         >
            &times;
         </button>
      </div>
      <div class="p-6">
         <slot />
      </div>
   </dialog>
</template>
