<script setup lang="ts">
import { useRoute, useRouter } from "vue-router";
import { ref, watch, computed } from "vue";
import {
  Plus,
  RefreshCw,
  Search,
  ChevronRight,
  ShoppingBag,
} from "@lucide/vue";
import { call, can, type Schema } from "../api";
import { t, languageTag } from "../i18n";
import { formatAmount } from "../payments/service";
import { useList } from "./service";
import { orderStatus } from "./workflow";
import OrderEditor from "./OrderEditor.vue";
import OrderDetails from "./OrderDetails.vue";
type Order = Schema["OrderCard"];
const route = useRoute(),
  router = useRouter();
const issueId = computed(() =>
  typeof route.query.issueId === "string" ? route.query.issueId : "",
);
const status = ref("");
const statuses: Order["status"][] = [
  "draft",
  "awaiting_confirmation",
  "confirmed",
  "in_progress",
  "completed",
  "cancelled",
];
const filtered = computed(() => !!(issueId.value || status.value || q.value));
function reset() {
  search.value = q.value = status.value = "";
  if (issueId.value) void router.replace("/orders");
}
const search = ref(""),
  q = ref(""),
  dialog = ref(false),
  error = ref("");
const detail = ref<Schema["OrderDetail"]>(),
  editing = ref<Order>();
const protectedAds = ref<string[]>([]);
const {
  rows,
  next,
  load,
  busy,
  error: listError,
} = useList((cursor) =>
  call<{ items: Order[]; nextCursor: string }>(
    "orders?" +
      new URLSearchParams({
        q: q.value,
        cursor,
        status: status.value,
        issueId: issueId.value,
      }),
  ),
);
watch([q, status, issueId], () => void load(), { immediate: true });
function find() {
  const value = search.value.trim();
  if (q.value === value) void load();
  else q.value = value;
}
let sequence = 0;
const opening = ref("");
async function open(id: string) {
  const token = ++sequence;
  opening.value = id;
  error.value = "";
  try {
    const result = await call<Schema["OrderDetail"]>("orders/" + id);
    if (token === sequence) detail.value = result;
  } catch (e) {
    if (token === sequence) {
      detail.value = undefined;
      error.value =
        e instanceof Error ? e.message : t("common.connection_error");
    }
  } finally {
    if (token === sequence) opening.value = "";
  }
}
function edit(order: Order, protectedIds: string[]) {
  editing.value = order;
  protectedAds.value = protectedIds;
  detail.value = undefined;
}
async function updated(id: string) {
  await open(id);
  await load();
}
function saved() {
  dialog.value = false;
  editing.value = undefined;
  void load();
}
</script>
<template>
  <article class="commerce">
    <div class="heading">
      <div>
        <h1>{{ t("common.orders") }}</h1>
        <p>
          {{ t("orders.an_order_groups_one_customer_s") }}
        </p>
      </div>
      <button
        v-if="can('orders.manage')"
        class="primary"
        @click="dialog = true"
      >
        <Plus />{{ t("orders.new_order") }}
      </button>
    </div>
    <p v-if="issueId" class="field-help">
      {{ t("orders.issueScope") }} {{ route.query.label }} ·
      {{ t("orders.wholeTotals") }}
    </p>
    <div v-if="issueId" class="action-links">
      <RouterLink
        class="action-link"
        :to="{ path: '/issues', query: { issue: issueId } }"
        >{{ t("layout.back_to_issues") }}</RouterLink
      >
      <RouterLink class="action-link" to="/orders">{{
        t("orders.allOrders")
      }}</RouterLink>
    </div>
    <div class="tools">
      <form class="field" @submit.prevent="find">
        <input
          type="search"
          v-model="search"
          @search="find"
          :aria-label="t('orders.search_orders')"
          :placeholder="t('orders.number_or_customer')"
        />
        <button><Search />{{ t("common.find") }}</button>
      </form>
      <select v-model="status" :aria-label="t('orders.commercial_status')">
        <option value="">{{ t("orders.allStatuses") }}</option>
        <option v-for="s in statuses" :key="s" :value="s">
          {{ orderStatus(s) }}
        </option>
      </select>
      <button class="icon" :aria-label="t('common.refresh')" @click="load()">
        <RefreshCw />
      </button>
    </div>
    <p v-if="listError || error" role="alert">{{ listError || error }}</p>
    <p v-if="busy || opening" role="status">{{ t("common.loading") }}</p>
    <div v-if="!rows.length && !busy && !listError" class="empty sheet">
      <ShoppingBag />
      <h2>
        {{ filtered ? t("common.no_matches") : t("orders.no_orders_yet") }}
      </h2>
      <p>
        {{
          filtered
            ? t("orders.change_the_query_or_reset_the")
            : t("orders.create_an_order_and_add_paid")
        }}
      </p>
      <button v-if="filtered" @click="reset">
        {{ t("common.clear_filters") }}
      </button>
    </div>
    <div v-if="rows.length" class="sheet">
      <button class="line" v-for="o in rows" :key="o.id" @click="open(o.id)">
        <div>
          <b>{{ o.number }} · {{ o.customer }}</b
          ><span>{{ new Date(o.created).toLocaleString(languageTag()) }}</span>
        </div>
        <div>
          {{ t("orders.advertisements") }} · {{ o.ads.length
          }}<span>{{ orderStatus(o.status) }}</span>
          <span>{{
            o.currencyTotals
              .map((t) => formatAmount(t.amount, t.scale, t.currency))
              .join(" + ") || t("orders.no_active_placements")
          }}</span>
        </div>
        <ChevronRight />
      </button>
    </div>
    <button v-if="next && !busy" @click="load(true)">
      {{ t("common.show_more") }}
    </button>
    <OrderEditor
      v-if="dialog || editing"
      :order="editing"
      :protected-ads="protectedAds"
      @close="
        dialog = false;
        editing = undefined;
      "
      @saved="saved"
    />
    <OrderDetails
      v-if="detail"
      :detail="detail"
      @close="detail = undefined"
      @updated="updated"
      @edit="edit"
    />
  </article>
</template>
