<script setup lang="ts">
/**
 * Accessible labeled form input primitive with validation feedback.
 */
const props = withDefaults(
   defineProps<{
      modelValue: string | number
      label: string
      type?: string
      placeholder?: string
      required?: boolean
      min?: number
      max?: number
      autocomplete?: string
      error?: string
   }>(),
   {
      type: 'text',
      placeholder: '',
      required: false,
      min: undefined,
      max: undefined,
      autocomplete: undefined,
      error: '',
   }
)

const emit = defineEmits<{
   'update:modelValue': [value: string]
}>()

const inputId = useId()

/** Propagates raw input changes back to the parent v-model binding. */
function onInput(event: Event): void {
   const target = event.target as HTMLInputElement
   emit('update:modelValue', target.value)
}
</script>

<template>
   <div class="space-y-1.5">
      <label :for="inputId" class="block text-sm font-medium text-ink-700">
         {{ props.label }}
         <span v-if="props.required" class="text-rose-600">*</span>
      </label>
      <input
         :id="inputId"
         :type="props.type"
         :value="props.modelValue"
         :placeholder="props.placeholder"
         :required="props.required"
         :min="props.min"
         :max="props.max"
         :autocomplete="props.autocomplete"
         class="w-full rounded-xl border border-surface-200 bg-white px-3.5 py-2.5 text-sm text-ink-900 outline-none transition placeholder:text-slate-400 focus:border-brand-500 focus:ring-2 focus:ring-brand-500/20"
         @input="onInput"
      />
      <p v-if="props.error" class="text-xs text-rose-600">{{ props.error }}</p>
   </div>
</template>
