<script setup lang="ts">
import type { Responsibility, Role } from '~/models/role.model'

/**
 * Presentational card displaying a role and inline responsibility management.
 */
const props = defineProps<{
   role: Role
   responsibilities: readonly Responsibility[]
}>()

const emit = defineEmits<{
   edit: [role: Role]
   delete: [role: Role]
   addResponsibility: [roleId: number, name: string]
   deleteResponsibility: [roleId: number, id: number]
}>()

const newResponsibility = ref('')

/** Validates the inline responsibility input and emits a creation event for this role. */
function handleAdd(): void {
   const trimmed = newResponsibility.value.trim()
   if (!trimmed) return
   emit('addResponsibility', props.role.id, trimmed)
   newResponsibility.value = ''
}
</script>

<template>
   <article class="flex flex-col rounded-2xl border border-surface-200 bg-white p-5 shadow-xs">
      <div class="flex items-start justify-between gap-3">
         <div>
            <h3 class="text-base font-semibold text-ink-900">{{ role.name }}</h3>
            <p class="mt-0.5 text-xs text-ink-600">
               {{ responsibilities.length }} responsibilities
            </p>
         </div>
         <div class="flex shrink-0 items-center gap-1.5">
            <button
               type="button"
               class="rounded-lg px-2.5 py-1 text-xs font-medium text-ink-600 transition hover:bg-surface-100 hover:text-ink-900"
               @click="emit('edit', role)"
            >
               Edit
            </button>
            <button
               type="button"
               class="rounded-lg px-2.5 py-1 text-xs font-medium text-rose-600 transition hover:bg-rose-50"
               @click="emit('delete', role)"
            >
               Delete
            </button>
         </div>
      </div>

      <ul v-if="responsibilities.length" class="mt-4 space-y-2">
         <li
            v-for="item in responsibilities"
            :key="item.id"
            class="flex items-center justify-between gap-2 rounded-xl bg-surface-50 px-3 py-2 text-xs text-ink-700"
         >
            <span class="truncate">{{ item.name }}</span>
            <button
               type="button"
               class="shrink-0 font-semibold text-rose-600 hover:underline"
               @click="emit('deleteResponsibility', role.id, item.id)"
            >
               Remove
            </button>
         </li>
      </ul>
      <p v-else class="mt-4 text-xs text-ink-600">No responsibilities assigned yet.</p>

      <form class="mt-4 flex gap-2 border-t border-surface-100 pt-4" @submit.prevent="handleAdd">
         <input
            v-model="newResponsibility"
            type="text"
            placeholder="Add responsibility..."
            class="min-w-0 flex-1 rounded-xl border border-surface-200 px-3 py-2 text-xs text-ink-900 outline-none focus:border-brand-500"
         />
         <button
            type="submit"
            class="shrink-0 rounded-xl bg-brand-600 px-3 py-2 text-xs font-semibold text-white transition hover:bg-brand-700"
         >
            Add
         </button>
      </form>
   </article>
</template>
