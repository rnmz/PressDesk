<script setup lang="ts">
import { t } from "./i18n";

import { ref, onMounted, useId } from "vue";
import { X } from "@lucide/vue";
defineProps<{
  title: string;
  busy: boolean;
  error: string;
  readonly?: boolean;
  interactive?: boolean;
  submitLabel?: string;
  submitDisabled?: boolean;
  wide?: boolean;
}>();
defineEmits(["close", "save"]);
const dialog = ref<HTMLDialogElement>();
const titleId = useId();
onMounted(() => dialog.value?.showModal());
</script>
<template>
  <dialog
    ref="dialog"
    :class="{ 'wide-dialog': wide }"
    :aria-labelledby="titleId"
    @cancel.prevent="!busy && $emit('close')"
  >
    <form @submit.prevent="$emit('save')">
      <div class="heading">
        <h2 :id="titleId">{{ title }}</h2>
        <button
          class="icon"
          type="button"
          :aria-label="t('common.close')"
          :disabled="busy"
          @click="$emit('close')"
        >
          <X />
        </button>
      </div>
      <fieldset :disabled="busy || (readonly && !interactive)">
        <slot />
      </fieldset>
      <p v-if="error" role="alert">{{ error }}</p>
      <footer>
        <button type="button" @click="$emit('close')" :disabled="busy">
          {{
            readonly ? t("common.close") : t("common.cancel")
          }}</button><button
          v-if="!readonly"
          class="primary"
          :disabled="busy || submitDisabled"
        >
          {{ busy ? t("common.please_wait") : submitLabel || t("common.save") }}
        </button>
      </footer>
    </form>
  </dialog>
</template>
