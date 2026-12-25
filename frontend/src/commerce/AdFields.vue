<script setup lang="ts">
import { t } from "../i18n";
import type { Schema } from "../api";

const ad = defineModel<Schema["AdInput"]>({ required: true });
</script>

<template>
  <div class="ad-fields">
    <label
      >{{ t("orders.headline") }}
      <input
        v-model="ad.headline"
        maxlength="160"
        :placeholder="t('orders.short_advertisement_title')"
      />
    </label>
    <label
      >{{ t("orders.advertisement_type") }}
      <select v-model="ad.kind">
        <option value="paid">{{ t("orders.paid") }}</option>
        <option value="free">{{ t("orders.free") }}</option>
      </select>
    </label>
    <label v-if="ad.kind === 'free'"
      >{{ t("orders.reason_for_free_placement") }}
      <input v-model="ad.freeReason" maxlength="500" />
    </label>
    <label
      >{{ t("orders.advertisement_text") }}
      <textarea v-model="ad.body" rows="3" maxlength="8000" />
    </label>
    <label
      >{{ t("orders.advertisement_contacts") }}
      <input
        v-model="ad.contacts"
        maxlength="1000"
        :placeholder="t('orders.phone_email_or_other_contacts_for')"
      />
    </label>
    <details class="extra-fields">
      <summary>{{ t("orders.additional_details") }}</summary>
      <label
        >{{ t("orders.category") }}<input v-model="ad.category" maxlength="80"
      /></label>
      <label
        >{{ t("common.internal_notes")
        }}<textarea v-model="ad.notes" rows="2" maxlength="3000" />
      </label>
    </details>
  </div>
</template>

<style scoped>
.extra-fields {
  margin: 12px 0;
}
.extra-fields summary {
  cursor: pointer;
  color: var(--muted);
}
</style>
