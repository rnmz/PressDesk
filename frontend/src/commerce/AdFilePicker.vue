<script setup lang="ts">
import { ref } from "vue";
import { t } from "../i18n";

defineProps<{ disabled?: boolean }>();
const files = defineModel<File[]>({ required: true });
const error = ref("");
function select(event: Event) {
  const input = event.target as HTMLInputElement;
  const selected = Array.from(input.files || []);
  error.value = "";
  const accepted: File[] = [];
  for (const file of selected) {
    if (!/\.(jpe?g|png|webp|pdf)$/i.test(file.name)) {
      error.value = t("orders.select_a_jpg_png_webp_or");
    } else if (file.size === 0 || file.size > 20 * 1024 * 1024) {
      error.value = t("orders.the_file_must_be_nonempty_and");
    } else if (
      ![...files.value, ...accepted].some(
        (f) =>
          f.name === file.name &&
          f.size === file.size &&
          f.lastModified === file.lastModified,
      )
    ) {
      accepted.push(file);
    }
  }
  files.value = [...files.value, ...accepted];
  input.value = "";
}
</script>
<template>
  <div class="file-picker">
    <label class="file-select" :class="{ disabled }">
      {{ t("orders.attach_jpg_png_webp_or_pdf") }}
      <input
        type="file"
        multiple
        accept=".jpg,.jpeg,.png,.webp,.pdf"
        :aria-label="t('orders.attach_jpg_png_webp_or_pdf')"
        :disabled="disabled"
        @change="select"
      />
    </label>
    <p class="field-help">{{ t("orders.up_to_20_mb_per_file") }}</p>
    <p v-if="error" role="alert">{{ error }}</p>
    <ul v-if="files.length">
      <li v-for="(file, index) in files" :key="index">
        <span
          >{{ file.name }} · {{ Math.ceil(file.size / 1024) }}
          {{ t("orders.kb") }}</span
        >
        <button
          type="button"
          :disabled="disabled"
          @click="files = files.filter((_, i) => i !== index)"
        >
          {{ t("orders.remove_from_list") }}
        </button>
      </li>
    </ul>
  </div>
</template>
<style scoped>
.file-picker {
  margin: 12px 0;
}
.file-select {
  position: relative;
  display: inline-flex;
  align-items: center;
  border: 1px solid var(--line);
  border-radius: 8px;
  padding: 10px 14px;
  background: white;
  cursor: pointer;
  font-weight: 600;
}
.file-select:focus-within {
  outline: 2px solid var(--accent, #167763);
  outline-offset: 2px;
}
.file-select.disabled {
  opacity: 0.6;
  cursor: default;
}
.file-select input {
  position: absolute;
  width: 1px;
  height: 1px;
  clip-path: inset(50%);
  overflow: hidden;
}
ul {
  padding: 0;
  margin: 8px 0;
  list-style: none;
}
li {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  padding: 6px 0;
}
li span {
  overflow-wrap: anywhere;
}
</style>
