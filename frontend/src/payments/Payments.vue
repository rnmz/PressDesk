<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { can, message } from "../api";
import { t, languageTag } from "../i18n";
import {
  payments,
  formatAmount,
  targetLabel,
  type Payment,
  type Balance,
} from "./service";
import PaymentDialog from "./PaymentDialog.vue";
const route = useRoute(),
  router = useRouter();
const rows = ref<Payment[]>([]),
  balances = ref<Balance[]>([]),
  next = ref("");
const busy = ref(false),
  error = ref(""),
  dialog = ref(false),
  selected = ref<Payment>();
const order = () =>
  typeof route.query.orderId === "string" ? route.query.orderId : "";
const customer = () =>
  typeof route.query.customerId === "string" ? route.query.customerId : "";
const orderContext = ref("");
const filterLabel = computed(() =>
  order()
    ? orderContext.value || t("payments.selected_order")
    : customer()
      ? rows.value[0]?.customer || t("payments.selected_customer")
      : "",
);
let contextSequence = 0;
watch(
  order,
  async (id) => {
    const token = ++contextSequence;
    orderContext.value = "";
    if (!id) return;
    try {
      const o = await payments.order(id);
      if (token === contextSequence)
        orderContext.value = o.number + " · " + o.customer;
    } catch {
      // The payment list reports its own loading errors.
    }
  },
  { immediate: true },
);
let sequence = 0;
async function load(more = false) {
  const token = ++sequence;
  busy.value = true;
  error.value = "";
  if (!more) {
    rows.value = [];
    balances.value = [];
    next.value = "";
  }
  try {
    const p = await payments.list(order(), customer(), more ? next.value : "");
    if (token !== sequence) return;
    rows.value = more ? [...rows.value, ...p.items] : p.items;
    next.value = p.nextCursor;
    if (!more && (order() || customer())) {
      const b = await payments.balances(order() || customer(), !order());
      if (token === sequence) balances.value = b;
    }
  } catch (e) {
    if (token === sequence) error.value = message(e);
  } finally {
    if (token === sequence) busy.value = false;
  }
}
watch([order, customer], () => load(), { immediate: true });
function clear() {
  void router.replace({ path: "/payments" });
}
function saved() {
  dialog.value = false;
  selected.value = undefined;
  void load();
}
function action(kind: string) {
  const labels: Record<string, string> = {
    allocate: t("payments.allocation"),
    release: t("payments.allocation_released"),
    refund: t("payments.refund"),
    reverse: t("payments.reversal"),
  };
  return labels[kind] || kind;
}
function method(kind: string) {
  return (
    (
      {
        cash: t("common.cash"),
        card: t("common.card"),
        bank: t("common.bank_transfer"),
      } as Record<string, string>
    )[kind] || kind
  );
}
</script>
<template>
  <article class="commerce">
    <div class="heading">
      <div>
        <h1>{{ t("common.payments") }}</h1>
        <p>
          {{ t("payments.record_received_amounts_allocate_them_within") }}
        </p>
      </div>
      <button
        v-if="can('payments.manage')"
        class="primary"
        @click="dialog = true"
      >
        {{ t("payments.new_simulated_payment") }}
      </button>
    </div>
    <p>{{ t("payments.simulation_no_money_is_charged") }}</p>
    <p class="field-help">
      {{ t("payments.each_payment_belongs_to_one_order") }}
    </p>
    <div v-if="order() || customer()" class="payment-filter-context">
      <div>
        <small>{{
          order()
            ? t("payments.order_payments")
            : t("payments.customer_payments")
        }}</small><strong>{{ filterLabel }}</strong>
      </div>
      <button @click="clear">{{ t("payments.show_all_payments") }}</button>
    </div>
    <section v-if="balances.length" class="sheet payment-balances">
      <h2>{{ t("payments.balance") }}</h2>
      <div v-for="b in balances" :key="b.currency + ':' + b.scale">
        <p>
          {{ t("payments.order_total") }} ·
          {{ formatAmount(b.total, b.scale, b.currency) }}
        </p>
        <p>
          {{ t("common.received") }} ·
          {{ formatAmount(b.received, b.scale, b.currency) }}
        </p>
        <p>
          {{ t("payments.allocated") }} ·
          {{ formatAmount(b.allocated, b.scale, b.currency) }}
        </p>
        <p>
          {{ t("payments.outstanding") }} ·
          {{ formatAmount(b.outstanding, b.scale, b.currency) }}
        </p>
      </div>
    </section>
    <p v-if="error" role="alert">{{ error }}</p>
    <p v-if="busy">{{ t("common.loading") }}</p>
    <div v-if="!busy && !rows.length && !error" class="empty sheet">
      {{ t("payments.no_payments_yet") }}
    </div>
    <section v-for="p in rows" :key="p.id" class="sheet payment-balances">
      <div class="heading">
        <div>
          <h2>{{ p.orderNumber }} · {{ p.customer }}</h2>
          <p>
            {{ new Date(p.created).toLocaleString(languageTag()) }} ·
            {{ method(p.method) }}
          </p>
        </div>
        <button v-if="can('payments.manage')" @click="selected = p">
          {{ t("payments.payment_actions") }}
        </button>
      </div>
      <p>
        {{ t("common.received") }} ·
        {{ formatAmount(p.amount, p.scale, p.currency) }}
      </p>
      <p>
        {{ t("payments.refunded") }} ·
        {{ formatAmount(p.refunded, p.scale, p.currency) }}
      </p>
      <p>
        {{ t("payments.allocated") }} ·
        {{ formatAmount(p.allocated, p.scale, p.currency) }}
      </p>
      <p>
        {{ t("payments.available") }} ·
        {{ formatAmount(p.available, p.scale, p.currency) }}
      </p>
      <p class="field-help">
        {{ t("payments.available_for_allocation_or_refund") }}
      </p>
      <details v-if="p.events.length">
        <summary>{{ t("payments.transaction_history") }}</summary>
        <ul>
          <li v-for="e in p.events" :key="e.id">
            {{ action(e.kind) }} ·
            {{ formatAmount(e.amount, p.scale, p.currency) }} · {{ e.actor }} ·
            {{ new Date(e.created).toLocaleString(languageTag()) }}
            <span v-if="e.kind === 'allocate'">
              · {{ targetLabel(e.target) }} · {{ e.targetLabel }}</span
            >
            {{ e.reason }}
          </li>
        </ul>
      </details>
    </section>
    <button v-if="next && !busy" @click="load(true)">
      {{ t("common.show_more") }}
    </button>
    <PaymentDialog
      v-if="dialog || selected"
      :payment="selected"
      :order-id="order()"
      @close="
        dialog = false;
        selected = undefined;
      "
      @saved="saved"
    />
  </article>
</template>
<style scoped>
.payment-balances {
  padding: 20px;
  margin-block: 14px;
}
.payment-filter-context {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px;
  padding: 14px;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: #e8f1ed;
}
.payment-filter-context strong {
  display: block;
}
</style>
