<script setup lang="ts">
import { t } from "./i18n";

import { ref } from "vue";
import Modal from "./Modal.vue";
import { api, message } from "./api";
defineEmits(["close"]);
const current = ref(""),
  password = ref(""),
  repeat = ref(""),
  error = ref(""),
  busy = ref(false);
async function save() {
  if (password.value !== repeat.value) {
    error.value = t("account.passwords_do_not_match");
    return;
  }
  busy.value = true;
  try {
    await api.password(current.value, password.value);
  } catch (e) {
    error.value = message(e);
  } finally {
    busy.value = false;
  }
}
</script>
<template>
  <Modal
    :title="t('audit.action.auth_password')"
    :busy="busy"
    :error="error"
    @close="$emit('close')"
    @save="save"
  >
    <p>
      {{ t("account.after_saving_you_must_sign_in") }}
    </p>
    <label
      >{{ t("account.current_password")
      }}<input
        type="password"
        autocomplete="current-password"
        required
        v-model="current"
    /></label>
    <label
      >{{ t("account.new_password")
      }}<input
        type="password"
        autocomplete="new-password"
        required
        minlength="12"
        :placeholder="t('common.at_least_12_characters')"
        v-model="password"
    /></label>
    <label
      >{{ t("account.repeat_password")
      }}<input
        type="password"
        autocomplete="new-password"
        required
        minlength="12"
        v-model="repeat"
    /></label>
  </Modal>
</template>
