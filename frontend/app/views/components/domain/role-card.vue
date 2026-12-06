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
    deleteResponsibility: [roleId: number, responsibilityId: number]
}>()

const newResponsibility = ref('')
const validationError = ref<string | null>(null)

/** Validates the inline responsibility input and emits a creation event for this role. */
function handleAdd(): void {
   validationError.value = null
   const trimmed = newResponsibility.value.trim()

   if (!trimmed) {
      validationError.value = 'Responsibility description is required.'
      return
   }

   emit('addResponsibility', props.role.id, trimmed)
   newResponsibility.value = ''
}
</script>

<template>
    <article class="card-surface card-role">
       <div class="card-header-row">
          <div class="min-w-0">
             <h3 class="truncate card-title">{{ role.name }}</h3>
             <p class="mt-0.5 card-meta">
                {{ responsibilities.length }} responsibilities
             </p>
          </div>
          <div class="card-actions">
             <button
                type="button"
                class="btn-quiet"
                @click="emit('edit', role)"
             >
                Edit
             </button>
             <button
                type="button"
                class="btn-danger"
                @click="emit('delete', role)"
             >
                Delete
             </button>
          </div>
       </div>

       <ul v-if="responsibilities.length" class="responsibility-list">
          <li
             v-for="item in responsibilities"
             :key="item.id"
             class="responsibility-item"
          >
             <span class="truncate">{{ item.name }}</span>
             <button
                type="button"
                class="btn-danger-link"
                @click="emit('deleteResponsibility', role.id, item.id)"
             >
                Remove
             </button>
          </li>
       </ul>
       <p v-else class="mt-4 flex-1 card-meta">No responsibilities assigned yet.</p>

       <form class="responsibility-form" @submit.prevent="handleAdd">
          <input
             v-model="newResponsibility"
             type="text"
             placeholder="Add responsibility..."
             class="field-control-compact"
          />
          <button
             type="submit"
             class="btn-add"
          >
             Add
          </button>
       </form>
       <p v-if="validationError" role="alert" class="mt-2 field-error">{{ validationError }}</p>
    </article>
</template>
