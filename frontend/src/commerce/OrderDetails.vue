<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useRouter } from "vue-router";
import { can, call, message, type Schema } from "../api";
import AdFilePicker from "./AdFilePicker.vue";
import { uploadAttachment } from "./attachments";
import { t, languageTag } from "../i18n";
import DetailDialog from "../DetailDialog.vue";
import Modal from "../Modal.vue";
import { dateLabel, stages } from "../issues/service";
import {
  formatAmount,
  payments as paymentService,
  type Balance,
} from "../payments/service";
import {
  orderStatus,
  appearanceStatus,
  orderAction,
  orderEffect,
  appearanceAction,
  appearanceEffect,
  appearanceHint,
  nextAppearance,
} from "./workflow";

type Order = Schema["OrderCard"];
type Issue = Schema["OrderIssue"];
type OrderStatus = Order["status"];
type AppearanceStatus = Issue["status"];
type Pending =
  | { kind: "order"; status: OrderStatus }
  | {
      kind: "appearance";
      status: AppearanceStatus;
      issue: Issue;
      headline: string;
    };
const props = defineProps<{ detail: Schema["OrderDetail"] }>();
const emit = defineEmits<{
  close: [];
  updated: [id: string];
  edit: [order: Order, protectedAds: string[]];
}>();
const router = useRouter();
const files = ref<Record<string, Schema["AdAttachment"][]>>({});
const pending = ref<Pending>();
const reason = ref(""),
  error = ref(""),
  actionError = ref(""),
  busy = ref(false),
  uploading = ref("");
const filesError = ref(""),
  loadingFiles = ref(false);
const balances = ref<Balance[]>([]);
const balanceState = ref<"idle" | "loading" | "ready" | "error">("idle");
const canReadPayments = computed(
  () => can("payments.read") || can("payments.manage"),
);
const hasReceived = computed(() =>
  balances.value.some((b) => /[1-9]/.test(b.received)),
);
const active = computed(() =>
  props.detail.order.ads
    .flatMap((a) => a.issues)
    .filter((i) => !["moved", "cancelled"].includes(i.status)),
);
const published = computed(
  () => active.value.filter((i) => i.status === "published").length,
);
const hasPublished = computed(() =>
  props.detail.order.ads.some((ad) =>
    ad.issues.some((issue) => issue.status === "published"),
  ),
);
function lockedIssue(issue: Issue) {
  return ["approved_for_print", "exported", "published", "archived"].includes(
    issue.issueStatus,
  );
}
const hasLocked = computed(() =>
  props.detail.order.ads.some((ad) =>
    ad.issues.some(
      (issue) =>
        !["cancelled", "moved"].includes(issue.status) && lockedIssue(issue),
    ),
  ),
);
const cancelBlocked = computed(
  () =>
    hasReceived.value ||
    (canReadPayments.value && balanceState.value !== "ready"),
);
let balanceSequence = 0;
async function loadBalances() {
  const token = ++balanceSequence;
  balances.value = [];
  if (!canReadPayments.value) {
    balanceState.value = "idle";
    return;
  }
  balanceState.value = "loading";
  try {
    const result = await paymentService.balances(props.detail.order.id);
    if (token === balanceSequence) {
      balances.value = result;
      balanceState.value = "ready";
    }
  } catch {
    if (token === balanceSequence) balanceState.value = "error";
  }
}
watch(
  () => [
    props.detail.order.id,
    props.detail.order.version,
    canReadPayments.value,
  ],
  () => void loadBalances(),
  { immediate: true },
);
let sequence = 0;
watch(
  () => props.detail,
  (detail) => {
    sequence++;
    files.value = { ...detail.attachments };
    filesError.value = "";
    loadingFiles.value = false;
  },
  { immediate: true },
);
async function loadFiles() {
  const token = ++sequence;
  loadingFiles.value = true;
  filesError.value = "";
  try {
    const detail = await call<Schema["OrderDetail"]>(
      "orders/" + props.detail.order.id,
    );
    if (token === sequence) files.value = detail.attachments;
  } catch (e) {
    if (token === sequence) filesError.value = message(e);
  } finally {
    if (token === sequence) loadingFiles.value = false;
  }
}
async function attach(adId: string, selected: File[]) {
  if (!selected.length) return;
  uploading.value = adId;
  actionError.value = "";
  try {
    for (const file of selected)
      await uploadAttachment(props.detail.order.id, adId, file);
  } catch (e) {
    actionError.value = message(e);
  } finally {
    await loadFiles();
    uploading.value = "";
  }
}
function askOrder(status: OrderStatus) {
  reason.value = "";
  error.value = "";
  pending.value = { kind: "order", status };
}
function askAppearance(
  issue: Issue,
  headline: string,
  status: AppearanceStatus,
) {
  reason.value = "";
  error.value = "";
  pending.value = { kind: "appearance", issue, headline, status };
}
async function confirm() {
  const action = pending.value;
  if (
    !action ||
    busy.value ||
    (action.status === "cancelled" && !reason.value.trim())
  )
    return;
  busy.value = true;
  error.value = "";
  try {
    const order = props.detail.order;
    if (action.kind === "order") {
      await call(`orders/${order.id}/status`, {
        version: order.version,
        status: action.status,
        reason: action.status === "cancelled" ? reason.value.trim() : "",
      });
    } else {
      await call(
        `orders/${order.id}/appearances/${action.issue.appearanceId}/status`,
        {
          version: action.issue.version,
          status: action.status,
          reason: action.status === "cancelled" ? reason.value.trim() : "",
        },
      );
    }
    pending.value = undefined;
    emit("updated", order.id);
  } catch (e) {
    error.value = message(e);
  } finally {
    busy.value = false;
  }
}
function edit() {
  emit(
    "edit",
    props.detail.order,
    Object.entries(files.value)
      .filter(([, f]) => f.length)
      .map(([id]) => id),
  );
}
function payments() {
  void router.push({
    path: "/payments",
    query: { orderId: props.detail.order.id },
  });
}
function availableNext(issue: Issue) {
  const next = nextAppearance(issue.status);
  return next === "published" && !issue.issuePublished ? undefined : next;
}
</script>
<template>
  <DetailDialog
    :label="t('orders.order') + detail.order.number"
    @close="emit('close')"
  >
    <div class="heading order-heading">
      <div>
        <p class="eyebrow">
          {{ t("orders.order_details") }} · {{ detail.order.number }}
        </p>
        <h2>{{ detail.order.customer }}</h2>
        <p>{{ t("orders.assigned_operator") }} · {{ detail.order.operator }}</p>
      </div>
      <button type="button" @click="emit('close')">
        {{ t("common.close") }}
      </button>
    </div>
    <section
      class="workflow-summary"
      :aria-label="t('orders.order_information')"
    >
      <div>
        <span>{{ t("orders.commercial_status") }}</span>
        <strong>{{ orderStatus(detail.order.status) }}</strong>
      </div>
      <div>
        <span>{{ t("orders.order_total") }}</span>
        <strong>{{
          detail.order.currencyTotals
            .map((t) => formatAmount(t.amount, t.scale, t.currency))
            .join(" + ") || t("orders.no_active_placements")
        }}</strong>
      </div>
      <div>
        <span>{{ t("orders.publishedCount") }}</span><strong
          >{{ published }} / {{ active.length }}</strong
        >
      </div>
    </section>
    <div v-if="detail.order.notes" class="order-notes">
      <strong>{{ t("orders.order_notes") }}</strong>
      <p>{{ detail.order.notes }}</p>
    </div>
    <section
      class="workflow-actions"
      v-if="can('orders.manage') && detail.next.length"
    >
      <h3>{{ t("orders.order_actions") }}</h3>
      <p>{{ t("orders.these_actions_apply_to_the_entire") }}</p>
      <div class="detail-actions">
        <button
          v-for="s in detail.next.filter((s) => s !== 'cancelled')"
          :key="s"
          class="primary"
          type="button"
          @click="askOrder(s)"
        >
          {{ orderAction(s) }}
        </button>
        <button
          v-if="detail.next.includes('cancelled')"
          class="danger-button"
          type="button"
          :disabled="cancelBlocked || hasPublished || hasLocked"
          @click="askOrder('cancelled')"
        >
          {{ orderAction("cancelled") }}
        </button>
      </div>
      <p v-if="hasPublished && detail.next.includes('cancelled')" class="hint">
        {{ t("orders.this_order_cannot_be_cancelled_because") }}
      </p>
      <p
        v-else-if="hasLocked && detail.next.includes('cancelled')"
        class="hint"
      >
        {{ t("common.the_placement_belongs_to_an_approved") }}
      </p>
    </section>
    <div
      v-if="can('orders.manage') && detail.order.status === 'draft'"
      class="detail-actions"
    >
      <button
        v-if="can('orders.manage') && detail.order.status === 'draft'"
        :disabled="loadingFiles || !!filesError || !!uploading"
        type="button"
        @click="edit"
      >
        {{ t("orders.edit_draft_2") }}
      </button>
    </div>
    <section class="payment-summary">
      <h3>{{ t("orders.order_payment") }}</h3>
      <p v-if="detail.order.status === 'draft'">
        {{ t("orders.submit_the_draft_for_confirmation_before") }}
      </p>
      <template v-else-if="canReadPayments">
        <p v-if="balanceState === 'loading'" role="status">
          {{ t("orders.loading_balance") }}
        </p>
        <p v-else-if="balanceState === 'error'" role="alert">
          {{ t("orders.the_order_balance_could_not_be") }}
          <button type="button" @click="loadBalances">
            {{ t("common.retry") }}
          </button>
        </p>
        <template v-else-if="balanceState === 'ready'">
          <div
            v-for="balance in balances"
            :key="balance.currency + ':' + balance.scale"
            class="balance-line"
          >
            <span
              >{{ t("common.received") }}
              <strong>{{
                formatAmount(balance.received, balance.scale, balance.currency)
              }}</strong></span
            >
            <span
              >{{ t("orders.outstanding") }}
              <strong>{{
                formatAmount(
                  balance.outstanding,
                  balance.scale,
                  balance.currency,
                )
              }}</strong></span
            >
          </div>
          <p v-if="!balances.length" class="hint">
            {{ t("orders.there_are_no_active_paid_placements") }}
          </p>
        </template>
        <p v-if="hasReceived && can('orders.manage')" class="notice">
          {{ t("orders.the_order_and_its_placements_cannot") }}
        </p>
        <button
          v-if="detail.order.status !== 'cancelled' || hasReceived"
          type="button"
          @click="payments"
        >
          {{ t("orders.open_order_payments") }}
        </button>
      </template>
      <p v-else class="hint">
        {{ t("orders.payment_access_is_required_to_view") }}
      </p>
    </section>
    <section class="advertisements">
      <h3>{{ t("orders.advertisements") }} · {{ detail.order.ads.length }}</h3>
      <p class="hint">
        {{ t("orders.an_advertisement_can_appear_in_several") }}
      </p>
      <details
        v-for="(ad, index) in detail.order.ads"
        :key="ad.adId"
        class="ad-builder"
        :open="index === 0"
      >
        <summary>
          <h3>
            {{ ad.headline }} ·
            {{ ad.kind === "paid" ? t("orders.paid") : t("orders.free") }}
          </h3>
          <span class="hint"
            >{{ ad.publication }} · {{ ad.block }} · {{ ad.width }} ×
            {{ ad.height }} {{ t("common.mm") }}</span
          >
        </summary>
        <div class="ad-content">
          <h4>{{ t("orders.advertisement_materials") }}</h4>
          <p v-if="ad.body">{{ ad.body }}</p>
          <p v-if="ad.contacts">
            {{ t("orders.advertisement_contacts") }} · {{ ad.contacts }}
          </p>
          <p v-if="ad.kind === 'free'">
            {{ t("common.reason") }} · {{ ad.freeReason }}
          </p>
          <div
            v-if="files[ad.adId]?.length || detail.order.status === 'draft'"
            class="attachment-list"
          >
            <h4>{{ t("orders.attachments") }}</h4>
            <a
              v-for="file in files[ad.adId] || []"
              :key="file.id"
              :href="file.downloadUrl"
              >{{ file.fileName }} · {{ Math.ceil(file.size / 1024) }}
              {{ t("orders.kb") }}</a
            >
            <AdFilePicker
              v-if="can('orders.manage') && detail.order.status === 'draft'"
              :model-value="[]"
              :disabled="!!uploading"
              @update:model-value="attach(ad.adId, $event)"
            />
          </div>
          <div class="appearance-list">
            <h4>
              {{ t("orders.placements_in_issues") }} · {{ ad.issues.length }}
            </h4>
            <div
              v-for="issue in ad.issues"
              :key="issue.id"
              class="appearance-row"
            >
              <div class="appearance-info">
                <strong
                  >{{ issue.prefix }}{{ issue.number }} ·
                  {{ dateLabel(issue.date) }}</strong
                >
                <span
                  >{{ t("orders.placement_price") }} ·
                  {{
                    formatAmount(issue.amount, issue.scale, issue.currency)
                  }}</span
                >
                <span class="status-pill">{{
                  appearanceStatus(issue.status)
                }}</span>
                <small
                  >{{ t("reports.issue") }} ·
                  {{ stages[issue.issueStatus] }}</small
                >
                <RouterLink
                  class="action-link"
                  v-if="
                    !['cancelled', 'moved'].includes(issue.status) &&
                    !['draft', 'awaiting_confirmation', 'cancelled'].includes(
                      detail.order.status,
                    ) &&
                    (can('issues.manage') ||
                      can('publications.read') ||
                      can('publications.manage'))
                  "
                  :to="{
                    path: '/layout',
                    query: {
                      issue: issue.id,
                      pub: ad.publicationId,
                      month: issue.date.slice(0, 7),
                      appearance: issue.appearanceId,
                    },
                  }"
                  >{{ t("reports.open") }}</RouterLink
                >
                <small v-if="issue.tariffRevision"
                  >{{ t("orders.tariff_no") }}{{ issue.tariffRevision }} ·
                  {{ dateLabel(issue.tariffEffective) }}</small
                >
              </div>
              <p class="hint">
                {{
                  detail.order.status === "awaiting_confirmation" &&
                  issue.status === "planned"
                    ? t("errors.order_unconfirmed")
                    : appearanceHint(issue.status)
                }}
              </p>
              <div
                v-if="
                  can('orders.manage') &&
                  !['draft', 'cancelled'].includes(detail.order.status)
                "
                class="detail-actions"
              >
                <button
                  v-if="
                    detail.order.status !== 'awaiting_confirmation' &&
                    availableNext(issue)
                  "
                  type="button"
                  @click="
                    askAppearance(issue, ad.headline, availableNext(issue)!)
                  "
                >
                  {{ appearanceAction(issue.status) }}
                </button>
                <button
                  v-if="
                    ['planned', 'prepared', 'placed', 'proofed'].includes(
                      issue.status,
                    )
                  "
                  type="button"
                  class="danger-button"
                  :disabled="cancelBlocked || lockedIssue(issue)"
                  @click="askAppearance(issue, ad.headline, 'cancelled')"
                >
                  {{ t("orders.cancel_placement") }}
                </button>
              </div>
              <p v-if="lockedIssue(issue)" class="hint">
                {{ t("common.the_placement_belongs_to_an_approved") }}
              </p>
              <p v-if="issue.status === 'proofed' && !issue.issuePublished">
                {{ t("orders.publication_can_be_confirmed_after_the") }}
              </p>
            </div>
          </div>
        </div>
      </details>
    </section>
    <p v-if="filesError" role="alert">
      {{ filesError }}
      <button type="button" @click="loadFiles">{{ t("common.retry") }}</button>
    </p>
    <p v-if="actionError" role="alert">{{ actionError }}</p>
    <details class="order-history">
      <summary>{{ t("orders.order_history") }}</summary>
      <ul class="history-list">
        <li v-for="(event, index) in detail.order.history" :key="index">
          {{ new Date(event.created).toLocaleString(languageTag()) }} ·
          {{ event.actor }} ·
          {{
            event.previous
              ? orderStatus(event.previous as OrderStatus) + " → "
              : ""
          }}{{ orderStatus(event.next) }}
          <span v-if="event.reason">· {{ event.reason }}</span>
        </li>
      </ul>
    </details>
  </DetailDialog>
  <Modal
    v-if="pending"
    :title="
      pending.kind === 'order'
        ? orderAction(pending.status)
        : pending.status === 'cancelled'
          ? t('orders.cancel_placement')
          : appearanceAction(pending.issue.status)
    "
    :busy="busy"
    :error="error"
    :submit-label="t('orders.confirm_action')"
    @close="pending = undefined"
    @save="confirm"
  >
    <p v-if="pending.kind === 'order'">
      {{ detail.order.number }} · {{ detail.order.customer }}
    </p>
    <p v-else>
      {{ pending.headline }} · {{ pending.issue.prefix
      }}{{ pending.issue.number }} · {{ dateLabel(pending.issue.date) }}
    </p>
    <p>
      {{
        pending.kind === "order"
          ? orderEffect(pending.status)
          : appearanceEffect(
              pending.status === "cancelled"
                ? "cancelled"
                : pending.issue.status,
            )
      }}
    </p>
    <p v-if="pending.status === 'cancelled' && !canReadPayments" class="notice">
      {{ t("orders.if_funds_have_been_received_cancellation") }}
    </p>
    <label v-if="pending.status === 'cancelled'"
      >{{ t("common.cancellation_reason") }}
      <textarea v-model.trim="reason" required maxlength="500" rows="3" />
    </label>
  </Modal>
</template>
<style scoped>
.eyebrow {
  text-transform: uppercase;
  letter-spacing: 0.08em;
  font-size: 11px;
  font-weight: 700;
}
.order-heading h2 {
  margin: 4px 0;
}
.workflow-summary {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
  gap: 12px;
  margin: 18px 0;
}
.workflow-summary > div,
.workflow-actions {
  background: #edf5f1;
  border: 1px solid var(--line);
  border-radius: 12px;
  padding: 14px;
}
.payment-summary {
  border: 1px solid var(--line);
  border-radius: 12px;
  padding: 16px;
  margin: 18px 0;
}
.payment-summary h3,
.advertisements > h3 {
  margin: 0 0 8px;
}
.balance-line {
  display: flex;
  flex-wrap: wrap;
  gap: 8px 24px;
  margin: 10px 0;
}
.balance-line strong {
  display: block;
}
.notice {
  background: #fff3dc;
  color: #704b16;
  padding: 10px 12px;
  border-radius: 8px;
}
.hint,
.order-notes p {
  color: var(--muted);
  font-size: 14px;
}
.order-notes {
  margin: 14px 0;
}
.order-notes p {
  margin: 4px 0;
  white-space: pre-wrap;
}
.ad-builder summary {
  cursor: pointer;
}
.ad-builder summary h3 {
  display: inline;
}
.ad-builder summary .hint {
  display: block;
  margin: 6px 0 0 18px;
}
.ad-content {
  border-top: 1px solid var(--line);
  margin-top: 14px;
  padding-top: 4px;
}
.ad-content h4 {
  margin: 14px 0 6px;
}
.appearance-row {
  background: white;
  border: 1px solid var(--line);
  border-radius: 10px;
  padding: 16px;
  margin-top: 12px;
}
.appearance-info .status-pill {
  display: inline-block;
  background: #e4f1eb;
  color: #245747;
  padding: 3px 9px;
  border-radius: 20px;
  font-size: 13px;
}
.appearance-row .detail-actions {
  margin-bottom: 0;
}
.danger-button:disabled {
  opacity: 0.55;
}
.workflow-summary span,
.workflow-summary strong,
.appearance-info span {
  display: block;
}
.workflow-summary span,
.appearance-info span {
  color: var(--muted);
  font-size: 14px;
  margin-bottom: 4px;
}
.workflow-actions h3 {
  margin-top: 0;
}
.appearance-info {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px 12px;
}
.appearance-info strong,
.appearance-info > span:not(.status-pill) {
  flex-basis: 100%;
}
.appearance-list,
.attachment-list {
  margin-top: 20px;
}
.attachment-list > a {
  display: block;
  margin: 8px 0;
  overflow-wrap: anywhere;
}
.ad-content > p {
  margin: 8px 0;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}
.ad-builder summary h3 {
  overflow-wrap: anywhere;
}
.appearance-info small {
  text-transform: none;
  letter-spacing: 0;
  color: var(--muted);
  font-weight: 400;
}
.danger-button {
  color: #983b26;
  border-color: #e0b3a5;
}
.order-history {
  border-top: 1px solid var(--line);
  padding-top: 14px;
}
</style>
