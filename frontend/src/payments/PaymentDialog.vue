<script setup lang="ts">
import { ref, watch, computed, onMounted } from "vue";
import { can, message, type Schema } from "../api";
import { t } from "../i18n";
import Modal from "../Modal.vue";
import SearchPicker, { type Choice } from "../SearchPicker.vue";
import {
  payments,
  allocationLimit,
  formatAmount,
  decimalAmount,
  parseMinorAmount,
  requestID as newRequestID,
  targetLabel,
  type Payment,
  type Balance,
  type Order,
  type Target,
} from "./service";
const props = defineProps<{ payment?: Payment; orderId?: string }>();
const emit = defineEmits<{ close: []; saved: [] }>();
const busy = ref(false),
  error = ref(""),
  orderLabel = ref(""),
  resolving = ref(!props.payment && !!props.orderId),
  loadingBalance = ref(false),
  eligible = ref(!props.orderId);
const order = ref(props.orderId || ""),
  balances = ref<Balance[]>([]),
  currency = ref("");
const method = ref<Schema["ReceiptInput"]["method"]>("cash");
const kind = ref<Schema["PaymentCommand"]["kind"]>("allocate");
const target = ref(""),
  targetChoice = ref<Target>(),
  targetLabelText = ref(""),
  showTargets = ref(false),
  amount = ref(""),
  reason = ref("");
const requestId = newRequestID();
const operationLabels = {
  allocate: t("payments.allocate_amount"),
  release: t("payments.release_allocation"),
  refund: t("payments.record_refund"),
  reverse: t("payments.reverse_payment"),
};
function operationAvailable(operation: Schema["PaymentCommand"]["kind"]) {
  if (!props.payment) return false;
  const p = props.payment;
  if (operation === "release") return BigInt(p.allocated) > 0n;
  if (operation === "reverse")
    return (
      BigInt(p.refunded) === 0n &&
      BigInt(p.allocated) === 0n &&
      BigInt(p.available) === BigInt(p.amount)
    );
  return BigInt(p.available) > 0n;
}
const hasOperations = computed(() =>
  (Object.keys(operationLabels) as Schema["PaymentCommand"]["kind"][]).some(
    operationAvailable,
  ),
);
if (props.payment && !operationAvailable("allocate")) kind.value = "release";
function choice(o: Order): Choice {
  return { id: o.id, label: o.number, description: o.customer };
}
async function findOrders(q: string, cursor: string) {
  const p = await payments.orders(q, cursor);
  return { items: p.items.map(choice), nextCursor: p.nextCursor };
}
function selectedOrder(item: Choice) {
  orderLabel.value = item.label + " · " + item.description;
  eligible.value = true;
}
watch(
  order,
  async (id) => {
    balances.value = [];
    currency.value = "";
    amount.value = "";
    error.value = "";
    if (props.payment || !id) {
      loadingBalance.value = false;
      return;
    }
    loadingBalance.value = true;
    try {
      const b = await payments.balances(id);
      if (order.value !== id) return;
      balances.value = b;
      currency.value = b[0]?.currency || "";
      if (b[0] && BigInt(b[0].outstanding) > 0n)
        amount.value = decimalAmount(b[0].outstanding, b[0].scale);
    } catch (e) {
      if (order.value === id) error.value = message(e);
    } finally {
      if (order.value === id) loadingBalance.value = false;
    }
  },
  { immediate: true },
);
watch(currency, (code) => {
  const b = balances.value.find((x) => x.currency === code);
  if (b)
    amount.value =
      BigInt(b.outstanding) > 0n ? decimalAmount(b.outstanding, b.scale) : "";
});
watch(kind, () => {
  target.value = "";
  targetChoice.value = undefined;
  targetLabelText.value = "";
  showTargets.value = false;
});
watch(target, (value) => {
  if (!value) {
    targetChoice.value = undefined;
    targetLabelText.value = "";
  }
});
async function findTargets(q: string, cursor: string) {
  if (!props.payment) return { items: [], nextCursor: "" };
  const p = await payments.targets(
    props.payment.orderId,
    props.payment.currency,
    q,
    cursor,
  );
  const payment = props.payment;
  return {
    items: p.items.map((t) => ({
      id: t.kind + ":" + t.id,
      label: t.label,
      capacity: t.capacity,
      description:
        targetLabel(t.kind) +
        " · " +
        formatAmount(
          allocationLimit(payment.available, t.capacity).toString(),
          payment.scale,
          payment.currency,
        ),
    })),
    nextCursor: p.nextCursor,
  };
}
function selectTarget(c: Choice) {
  const separator = c.id.indexOf(":");
  targetChoice.value = {
    kind: c.id.slice(0, separator) as Target["kind"],
    id: c.id.slice(separator + 1),
    label: c.label,
    capacity: c.capacity ?? null,
  };
  targetLabelText.value = c.description + " · " + c.label;
  if (!amount.value && props.payment)
    amount.value = decimalAmount(
      allocationLimit(props.payment.available, c.capacity).toString(),
      props.payment.scale,
    );
}
onMounted(async () => {
  if (!props.payment) {
    if (order.value) {
      try {
        const o = await payments.order(order.value);
        selectedOrder(choice(o));
        eligible.value = o.eligible;
      } catch (e) {
        error.value = message(e);
      } finally {
        resolving.value = false;
      }
    }
  }
});
function releaseOptions() {
  if (!props.payment) return [];
  return props.payment.events
    .filter((e) => e.kind === "allocate")
    .map((e) => ({
      ...e,
      remaining:
        BigInt(e.amount) -
        props
          .payment!.events.filter(
            (r) => r.kind === "release" && r.targetId === e.id,
          )
          .reduce((a, r) => a + BigInt(r.amount), 0n),
    }))
    .filter((e) => e.remaining > 0n);
}
const operationLimit = computed(() => {
  if (!props.payment) return undefined;
  if (kind.value === "release")
    return releaseOptions().find((e) => e.id === target.value)?.remaining;
  if (kind.value === "reverse") return BigInt(props.payment.amount);
  if (kind.value === "allocate")
    return allocationLimit(
      props.payment.available,
      targetChoice.value?.capacity,
    );
  return BigInt(props.payment.available);
});
const operationAmount = computed(() =>
  props.payment
    ? parseMinorAmount(amount.value, props.payment.scale)
    : undefined,
);
const receiptError = computed(() => {
  if (props.payment || !amount.value.trim() || !currency.value) return "";
  const balance = balances.value.find((b) => b.currency === currency.value);
  if (!balance) return "";
  const minor = parseMinorAmount(amount.value, balance.scale);
  if (minor === undefined)
    return t("payments.enter_a_positive_amount_within_the");
  if (minor > BigInt(balance.outstanding))
    return t("payments.the_amount_exceeds_the_outstanding_balance");
  return "";
});
const amountError = computed(() => {
  if (!props.payment || !amount.value.trim()) return "";
  if (operationAmount.value === undefined)
    return t("payments.enter_a_positive_amount_within_the");
  if (
    operationLimit.value !== undefined &&
    operationAmount.value > operationLimit.value
  )
    return t("payments.the_amount_exceeds_the_available_balance");
  return "";
});
const operationReady = computed(() => {
  if (!props.payment) return true;
  if (
    !operationAmount.value ||
    amountError.value ||
    operationLimit.value === undefined
  )
    return false;
  if (
    kind.value === "allocate" &&
    (showTargets.value || target.value) &&
    !targetChoice.value
  )
    return false;
  if (kind.value !== "allocate" && !reason.value.trim()) return false;
  if (
    kind.value === "reverse" &&
    (operationAmount.value !== BigInt(props.payment.amount) ||
      BigInt(props.payment.refunded) !== 0n ||
      BigInt(props.payment.allocated) !== 0n)
  )
    return false;
  return true;
});
watch([amount, target, kind, reason], () => {
  error.value = "";
});
function releaseSelected() {
  if (!props.payment) return;
  const selected = releaseOptions().find((e) => e.id === target.value);
  amount.value = selected
    ? decimalAmount(selected.remaining.toString(), props.payment.scale)
    : "";
}
async function save() {
  error.value = "";
  if (
    busy.value ||
    !can("payments.manage") ||
    receiptError.value ||
    loadingBalance.value ||
    resolving.value
  )
    return;
  busy.value = true;
  try {
    if (!props.payment) {
      if (!order.value || !eligible.value || !currency.value || !amount.value) {
        error.value = t("payments.complete_the_required_fields");
        return;
      }
      await payments.receive({
        requestId,
        orderId: order.value,
        currency: currency.value,
        amount: amount.value.replace(",", "."),
        method: method.value,
      });
    } else {
      if (!operationReady.value) return;
      const selected = targetChoice.value;
      if (
        !amount.value ||
        (kind.value === "release" && !target.value) ||
        (kind.value !== "allocate" && !reason.value.trim())
      ) {
        error.value = t("payments.complete_the_required_fields");
        return;
      }
      await payments.apply(props.payment.id, {
        requestId,
        kind: kind.value,
        amount: amount.value.replace(",", "."),
        target: kind.value === "allocate" ? (selected?.kind ?? "order") : "",
        targetId:
          kind.value === "allocate"
            ? (selected?.id ?? props.payment.orderId)
            : kind.value === "release"
              ? target.value
              : "",
        reason: reason.value.trim(),
      });
    }
    emit("saved");
  } catch (e) {
    error.value = message(e);
  } finally {
    busy.value = false;
  }
}
function actionChanged() {
  target.value = "";
  amount.value = "";
  if (kind.value === "reverse" && props.payment)
    amount.value = decimalAmount(props.payment.amount, props.payment.scale);
  if (
    kind.value === "refund" &&
    props.payment &&
    BigInt(props.payment.available) > 0n
  )
    amount.value = decimalAmount(props.payment.available, props.payment.scale);
}
</script>
<template>
  <Modal
    :title="
      payment
        ? t('payments.payment_actions')
        : t('payments.new_simulated_payment')
    "
    :busy="busy"
    :submit-disabled="
      payment
        ? !operationReady
        : !order ||
          !eligible ||
          !currency ||
          !amount ||
          !!receiptError ||
          loadingBalance
    "
    :error="error"
    :submit-label="
      payment ? operationLabels[kind] : t('payments.record_payment')
    "
    @close="emit('close')"
    @save="save"
  >
    <p>{{ t("payments.simulation_no_money_is_charged") }}</p>
    <template v-if="!payment">
      <SearchPicker
        v-model="order"
        :selected-label="resolving ? t('common.loading') : orderLabel"
        :label="t('payments.order')"
        :placeholder="t('payments.order_number_or_customer')"
        :load="findOrders"
        @select="selectedOrder"
      />
      <p v-if="order && !eligible && !resolving && !error" role="alert">
        {{ t("common.this_order_cannot_be_paid_draft") }}
      </p>
      <p v-if="loadingBalance" role="status">{{ t("common.loading") }}</p>
      <p
        v-if="
          order && eligible && !loadingBalance && !balances.length && !error
        "
        class="field-help"
      >
        {{ t("payments.this_order_has_no_active_placements") }}
      </p>
      <p
        v-if="
          order &&
          eligible &&
          balances.length &&
          balances.every((b) => BigInt(b.outstanding) === 0n)
        "
      >
        {{ t("payments.this_order_has_no_outstanding_balance") }}
      </p>
      <label v-if="eligible && balances.length"
        >{{ t("payments.payment_currency")
        }}<select v-model="currency" required>
          <option v-for="b in balances" :key="b.currency" :value="b.currency">
            {{ b.currency }}
          </option>
        </select></label
      >
      <p v-if="currency">
        {{ t("payments.outstanding") }} ·
        {{
          formatAmount(
            balances.find((b) => b.currency === currency)?.outstanding || "0",
            balances.find((b) => b.currency === currency)?.scale || 0,
            currency,
          )
        }}
      </p>
      <label v-if="eligible && balances.length"
        >{{ t("common.payment_method")
        }}<select v-model="method">
          <option value="cash">{{ t("common.cash") }}</option>
          <option value="card">{{ t("common.card") }}</option>
          <option value="bank">{{ t("common.bank_transfer") }}</option>
        </select></label
      >
    </template>
    <template v-else>
      <p>
        {{ payment.orderNumber }} · {{ payment.customer }} ·
        {{ payment.currency }}
      </p>
      <div class="payment-available">
        <p>
          {{ t("common.received") }} ·
          {{ formatAmount(payment.amount, payment.scale, payment.currency) }}
        </p>
        <p>
          {{ t("payments.allocated") }} ·
          {{ formatAmount(payment.allocated, payment.scale, payment.currency) }}
        </p>
        <strong
          >{{ t("payments.available_to_allocate_or_refund") }} ·
          {{
            formatAmount(payment.available, payment.scale, payment.currency)
          }}</strong
        >
      </div>
      <label
        >{{ t("payments.action")
        }}<select
          v-model="kind"
          :disabled="!hasOperations"
          @change="actionChanged"
        >
          <option
            v-for="(label, operation) in operationLabels"
            :key="operation"
            :value="operation"
            :disabled="!operationAvailable(operation)"
          >
            {{ label }}
          </option>
        </select></label
      >
      <p v-if="!hasOperations" class="field-help">
        {{ t("payments.no_further_operations_are_available_for") }}
      </p>
      <p class="field-help">
        <template v-if="kind === 'allocate'">{{
          t("payments.assign_part_of_the_received_payment")
        }}</template>
        <template v-else-if="kind === 'release'">{{
          t("payments.release_an_earlier_allocation_to_make")
        }}</template>
        <template v-else-if="kind === 'refund'">{{
          t("payments.record_a_refund_of_the_available")
        }}</template>
        <template v-else>{{
          t("payments.reversal_cancels_an_erroneous_payment_record")
        }}</template>
      </p>
      <div v-if="kind === 'allocate'" class="target-default">
        <p>
          <span>{{ t("payments.allocation_target") }}</span>
          <strong>{{
            targetChoice
              ? targetLabelText
              : showTargets
                ? t("payments.choose_specific_target")
                : t("payments.whole_order") + " " + payment.orderNumber
          }}</strong>
        </p>
        <button type="button" @click="showTargets = !showTargets">
          {{
            showTargets
              ? targetChoice
                ? t("payments.hide")
                : t("payments.whole_order")
              : t("payments.choose_specific_target")
          }}
        </button>
        <template v-if="showTargets">
          <p class="field-help">
            {{ t("payments.by_default_the_payment_is_allocated") }}
          </p>
          <SearchPicker
            v-model="target"
            :selected-label="targetLabelText"
            :label="t('payments.allocation_target')"
            :placeholder="t('payments.order_number_or_advertisement_text')"
            :load="findTargets"
            @select="selectTarget"
          />
        </template>
      </div>
      <label v-if="kind === 'release'"
        >{{ t("payments.allocation")
        }}<select v-model="target" required @change="releaseSelected">
          <option value="">{{ t("payments.select_an_allocation") }}</option>
          <option v-for="e in releaseOptions()" :key="e.id" :value="e.id">
            {{ targetLabel(e.target) }}
            <template v-if="e.targetLabel">· {{ e.targetLabel }}</template>
            ·
            {{
              formatAmount(
                e.remaining.toString(),
                payment.scale,
                payment.currency,
              )
            }}
          </option>
        </select></label
      >
      <label v-if="kind !== 'allocate'"
        >{{ t("common.reason")
        }}<input v-model="reason" maxlength="500" required
      /></label>
    </template>
    <label v-if="payment || (eligible && currency)"
      >{{ t("payments.amount")
      }}<input
        v-model="amount"
        :disabled="!payment && (!eligible || !currency)"
        inputmode="decimal"
        placeholder="0.00"
        required
    /></label>
    <p v-if="payment && kind === 'release' && operationLimit !== undefined">
      {{ t("payments.remaining_allocation") }} ·
      {{
        formatAmount(operationLimit.toString(), payment.scale, payment.currency)
      }}
    </p>
    <p v-if="amountError" role="alert" class="amount-error">
      {{ amountError }}
    </p>
    <p v-if="receiptError" role="alert" class="amount-error">
      {{ receiptError }}
    </p>
    <p
      v-if="
        payment &&
        kind === 'reverse' &&
        (BigInt(payment.refunded) !== 0n || BigInt(payment.allocated) !== 0n)
      "
      role="alert"
      class="amount-error"
    >
      {{ t("common.a_reversal_requires_the_full_payment") }}
    </p>
  </Modal>
</template>
<style scoped>
.payment-available {
  padding: 10px 12px;
  background: #e8f4ee;
  border-radius: 8px;
  font-weight: 600;
}
.target-default {
  border: 1px solid var(--line);
  border-radius: 10px;
  padding: 12px;
  margin: 14px 0;
  background: white;
}
.target-default p {
  margin: 0 0 8px;
}
.target-default span,
.target-default strong {
  display: block;
}
.target-default span {
  color: var(--muted);
  font-size: 14px;
}
.amount-error {
  color: #a53117;
  background: #f9e9e3;
  padding: 10px 12px;
  border-radius: 8px;
}
</style>
