<script setup lang="ts">
import { t } from "./i18n";
import { rights, type Permission, type Schema } from "./api";
import { actions } from "./audit";

defineProps<{ event: Schema["Event"] }>();
const fields: Record<string, string> = {
  version: t("common.version"),
  layoutVersion: t("audit.layout_version"),
  name: t("common.name"),
  email: t("common.email"),
  active: t("common.active_2"),
  status: t("common.status"),
  reason: t("common.reason"),
  description: t("common.description"),
  timezone: t("common.timezone"),
  currency: t("common.iso_currency"),
  prefix: t("common.number_prefix"),
  width: t("common.width_mm"),
  height: t("common.height_mm"),
  pages: t("common.number_of_pages"),
  margin: t("common.margins_mm"),
  bleed: t("common.bleed_mm"),
  permissions: t("common.permissions"),
  amount: t("audit.amount_in_minor_units"),
  fileName: t("audit.file_name"),
  method: t("common.payment_method"),
  code: t("common.block_code"),
  effective: t("common.effective_from"),
};
const statuses: Record<string, string> = {
  draft: t("common.draft"),
  awaiting_confirmation: t("common.awaiting_confirmation"),
  confirmed: t("common.confirmed"),
  in_progress: t("common.in_progress"),
  completed: t("common.completed"),
  cancelled: t("common.cancelled"),
  planned: t("common.planned_2"),
  prepared: t("common.prepared"),
  placed: t("common.placed_on_page"),
  proofed: t("common.proofed"),
  published: t("common.published"),
  accepting_ads: t("common.ad_intake"),
  layout_in_progress: t("common.layout"),
  proofing: t("common.proofing"),
  approved_for_print: t("common.approved_for_print"),
  exported: t("common.exported"),
  archived: t("common.archived_2"),
  cash: t("common.cash"),
  card: t("common.card"),
  bank: t("common.bank_transfer"),
};
function display(key: string, value: unknown): string {
  if (typeof value === "boolean") return value ? t("audit.yes") : t("audit.no");
  if (key === "permissions" && Array.isArray(value))
    return value
      .map((p) => rights[p as Permission] || t("common.no_permissions"))
      .join(", ");
  if (typeof value === "string" && (key === "status" || key === "method"))
    return statuses[value] || t("common.unknown_status");
  return typeof value === "string" || typeof value === "number"
    ? String(value)
    : "";
}
function rows(value: Record<string, unknown> | null) {
  return Object.entries(value || {}).filter(
    ([key, v]) => key in fields && display(key, v),
  );
}
</script>
<template>
  <div>
    <h3>{{ actions[event.action] || t("common.system_action") }}</h3>
    <template v-for="(value, key) in event.changes" :key="key">
      <section v-if="rows(value).length">
        <h4>
          {{
            key === "before"
              ? t("audit.before_change")
              : t("audit.after_change")
          }}
        </h4>
        <dl class="audit-fields">
          <template v-for="[field, content] in rows(value)" :key="field">
            <dt>{{ fields[field] }}</dt>
            <dd>{{ display(field, content) }}</dd>
          </template>
        </dl>
      </section>
    </template>
    <details>
      <summary>{{ t("audit.technical_details") }}</summary>
      <p>{{ t("audit.request") }} {{ event.request }}</p>
      <pre>{{ JSON.stringify(event.changes, null, 2) }}</pre>
    </details>
  </div>
</template>
<style scoped>
.audit-fields {
  display: grid;
  grid-template-columns: minmax(100px, 1fr) 2fr;
  gap: 6px 12px;
}
.audit-fields dt {
  color: var(--muted);
}
.audit-fields dd {
  margin: 0;
  overflow-wrap: anywhere;
}
pre {
  overflow: auto;
}
</style>
