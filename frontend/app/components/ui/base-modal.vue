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
       class="modal-dialog"
       @cancel.prevent="emit('close')"
       @click="handleBackdropClick"
    >
       <div class="modal-header">
          <h2 class="modal-title">{{ title }}</h2>
          <button
             type="button"
             aria-label="Close modal"
             class="modal-close"
             @click="emit('close')"
          >
             &times;
          </button>
       </div>
       <div class="modal-body">
          <slot />
       </div>
    </dialog>
</template>
