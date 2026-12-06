<script setup lang="ts" generic="TValue extends string | number | undefined">
/**
 * Accessible labeled form select primitive supporting slotted option elements.
 */
const props = withDefaults(
   defineProps<{
      label: string
      required?: boolean
   }>(),
   {
      required: false,
   }
)

const selectedValue = defineModel<TValue>()
const selectId = useId()
</script>

<template>
   <div class="field-group">
      <label :for="selectId" class="field-label">
         {{ props.label }}
         <span v-if="props.required" class="field-required">*</span>
      </label>
      <select
         :id="selectId"
         v-model="selectedValue"
         :required="props.required"
         class="field-control"
      >
         <slot />
      </select>
   </div>
</template>
