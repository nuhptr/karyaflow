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
       minlength?: number | string
       autocomplete?: string
       error?: string
    }>(),
    {
       type: 'text',
       placeholder: '',
       required: false,
       min: undefined,
       max: undefined,
       minlength: undefined,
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
    <div class="field-group">
       <label :for="inputId" class="field-label">
          {{ props.label }}
          <span v-if="props.required" class="field-required">*</span>
       </label>
       <input
          :id="inputId"
          :type="props.type"
          :value="props.modelValue"
          :placeholder="props.placeholder"
          :required="props.required"
          :min="props.min"
          :max="props.max"
          :minlength="props.minlength"
          :autocomplete="props.autocomplete"
          class="field-control"
          @input="onInput"
       />
       <p v-if="props.error" class="field-error">{{ props.error }}</p>
    </div>
</template>
