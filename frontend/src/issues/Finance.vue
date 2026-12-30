<script setup lang="ts">
import { computed, ref } from "vue";
import { can, message, type Schema, call } from "../api";
import { t } from "../i18n";
import {
  formatAmount,
  parseMinorAmount,
  decimalAmount,
} from "../payments/service";
import { type Sale, type MonthlyIssue, dateLabel } from "./service";
import Modal from "../Modal.vue";
const props = defineProps<{ issues: MonthlyIssue[]; sales: Sale[] }>();
const emit = defineEmits(["reload"]);
import { price, finance } from "./finance";
const rows = computed(() => finance(props.issues, props.sales));
const totals = computed(() =>
  [...new Set(rows.value.map((r) => r.currency))].map((code) => {
    const part = rows.value.filter((r) => r.currency === code);
    const known = part.filter((r) => r.profit !== undefined);
    return {
      code,
      count: known.length,
      total: part.length,
      value:
        known.length === part.length
          ? price(
              known.reduce((n, r) => n + r.profit!, 0n),
              part[0]!.scale,
              code,
            )
          : "—",
    };
  }),
);
const edit = ref<(typeof rows.value)[number]>(),
  amount = ref(""),
  error = ref(""),
  busy = ref(false);
async function save() {
  const r = edit.value;
  if (!r) return;
  const n =
    /^0([.,]0+)?$/.test(amount.value.trim()) &&
    (amount.value.trim().split(/[.,]/)[1]?.length || 0) <= r.scale
      ? 0n
      : parseMinorAmount(amount.value, r.scale);
  if (n === undefined) {
    error.value = t("desk.invalid");
    return;
  }
  busy.value = true;
  try {
    const input: Schema["IssueCost"] = {
      currency: r.currency,
      scale: r.scale,
      amount: String(n),
      version: r.cost?.version || 0,
    };
    await call("issues/" + r.i.id + "/cost", input, "PUT");
    edit.value = undefined;
    emit("reload");
  } catch (e) {
    error.value = message(e);
  } finally {
    busy.value = false;
  }
}
</script>
<template>
  <section v-if="rows.length">
    <h2>{{ t("desk.money") }}</h2>
    <p>{{ t("desk.explain") }}</p>
    <p v-for="s in totals" :key="s.code">
      {{ s.code }} · {{ t("desk.costsKnown") }} {{ s.count }} / {{ s.total }} ·
      <strong>{{ t("desk.profit") }} {{ s.value }}</strong>
    </p>
    <div class="sheet">
      <div class="entry" v-for="r in rows" :key="r.i.id + r.currency">
        <strong
          >{{ r.i.prefix }}{{ r.i.number }} · {{ dateLabel(r.i.date) }}</strong
        >
        <div>
          {{ t("reports.amount")
          }}<b>{{ price(r.amount, r.scale, r.currency) }}</b>
        </div>
        <div>
          {{ t("desk.cost")
          }}<b>{{
            r.cost ? formatAmount(r.cost.amount, r.scale, r.currency) : "—"
          }}</b>
        </div>
        <div>
          {{ t("desk.profit")
          }}<b :class="{ loss: r.profit !== undefined && r.profit < 0n }">{{
            r.profit === undefined ? "—" : price(r.profit, r.scale, r.currency)
          }}</b>
        </div>
        <button
          v-if="can('payments.manage') && r.currency === r.i.currency"
          @click="
            edit = r;
            amount = r.cost ? decimalAmount(r.cost.amount, r.scale) : '';
            error = '';
          "
        >
          {{ t("desk.cost") }}
        </button>
      </div>
    </div>
    <Modal
      v-if="edit"
      :title="t('desk.cost') + ' · ' + edit.i.prefix + edit.i.number"
      :busy="busy"
      :error="error"
      @close="edit = undefined"
      @save="save"
    >
      <label
        >{{ t("desk.cost") }} · {{ edit.currency
        }}<input required inputmode="decimal" v-model="amount"
      /></label>
    </Modal>
  </section>
</template>
<style scoped>
section {
  margin: 26px 0;
}
.entry {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 12px;
  padding: 16px;
  border-bottom: 1px solid var(--line);
  font-size: 13px;
  color: var(--muted);
}
.entry > * {
  flex: 1 1 125px;
  overflow-wrap: anywhere;
}
b,
strong {
  display: block;
  color: var(--ink);
  font-size: 15px;
}
.loss {
  color: var(--danger);
}
</style>
