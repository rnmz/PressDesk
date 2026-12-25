<script setup lang="ts">
import { locale, setLocale, t, type Locale } from "./i18n";
function change(event: Event) {
  setLocale((event.target as HTMLSelectElement).value as Locale);
}
</script>
<template>
  <select
    class="language-picker"
    :aria-label="t('common.interface_language')"
    :value="locale"
    @change="change"
  >
    <option value="en">English</option>
    <option value="ru">Русский</option>
  </select>
</template>
