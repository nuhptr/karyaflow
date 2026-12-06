<script setup lang="ts">
/**
 * Accessible autocomplete input powered by Reka UI for selecting or typing
 * values from a filtered suggestion list.
 */
import {
   AutocompleteAnchor,
   AutocompleteContent,
   AutocompleteInput,
   AutocompleteItem,
   AutocompletePortal,
   AutocompleteRoot,
   AutocompleteViewport,
} from 'reka-ui'

const props = withDefaults(
   defineProps<{
      label: string
      suggestions: readonly string[]
      placeholder?: string
   }>(),
   {
      placeholder: '',
   }
)

const searchText = defineModel<string>({ required: true })
const inputId = useId()
</script>

<template>
   <div class="field-group">
      <label :for="inputId" class="field-label">{{ props.label }}</label>
      <AutocompleteRoot v-model="searchText" :open-on-click="true">
         <AutocompleteAnchor class="autocomplete-anchor">
            <AutocompleteInput
               :id="inputId"
               :aria-label="props.label"
               :placeholder="props.placeholder"
               class="field-control"
            />
         </AutocompleteAnchor>
         <AutocompletePortal>
            <AutocompleteContent
               position="popper"
               align="start"
               hide-when-empty
               class="autocomplete-content"
            >
               <AutocompleteViewport class="autocomplete-viewport">
                  <AutocompleteItem
                     v-for="suggestion in props.suggestions"
                     :key="suggestion"
                     :value="suggestion"
                     class="autocomplete-option"
                  >
                     {{ suggestion }}
                  </AutocompleteItem>
               </AutocompleteViewport>
            </AutocompleteContent>
         </AutocompletePortal>
      </AutocompleteRoot>
   </div>
</template>
