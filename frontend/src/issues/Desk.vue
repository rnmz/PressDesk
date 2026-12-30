<script setup lang="ts">
import { computed, ref, onUnmounted } from "vue";
import { user, type Schema, can } from "../api";
import { t, languageTag } from "../i18n";
import {
  stages,
  timing,
  summarize,
  dateLabel,
  type MonthlyIssue,
  type Sale,
} from "./service";
import { formatAmount } from "../payments/service";
import Finance from "./Finance.vue";

const props = defineProps<{
  issues: MonthlyIssue[];
  debts: Schema["OrderDebt"][];
  sales: Sale[];
  pub: string;
  month: string;
  zone?: string;
  inbox: boolean;
  commercial: boolean;
}>();
const emit = defineEmits(["reload"]);
const now = ref(Date.now()),
  show = ref(false);
const timer = setInterval(() => {
  now.value = Date.now();
  if (props.inbox && document.visibilityState === "visible") emit("reload");
}, 60000);
onUnmounted(() => clearInterval(timer));
const key =
  "pressdesk.read." + user.value?.id + "." + props.pub + "." + props.month;
function restore() {
  try {
    return new Set<string>(JSON.parse(localStorage.getItem(key) || "[]"));
  } catch {
    return new Set<string>();
  }
}
const seen = ref(restore());
function mark(id: string) {
  seen.value.add(id);
  try {
    localStorage.setItem(key, JSON.stringify([...seen.value].slice(-500)));
  } catch {}
}
const active = computed(() =>
  props.issues.filter((i) => ["pending", "overdue"].includes(timing(i))),
);
const alerts = computed(() =>
  active.value.flatMap((i) => {
    const list: { i: MonthlyIssue; id: string; text: string }[] = [];
    function add(k: "late" | "soon" | "materials" | "overdue", detail: string) {
      list.push({
        i,
        id: [
          i.id,
          k,
          i.status,
          k === "materials" ? i.pending : k === "overdue" ? i.date : i.deadline,
        ].join("/"),
        text: t(`desk.${k}`) + " · " + detail,
      });
    }
    if (timing(i) === "overdue") add("overdue", dateLabel(i.date));
    if (i.pending) add("materials", String(i.pending));
    if (i.deadline && Date.parse(i.deadline) - now.value <= 48 * 3600000)
      add(
        Date.parse(i.deadline) <= now.value ? "late" : "soon",
        new Date(i.deadline).toLocaleString(languageTag(), {
          timeZone: props.zone,
        }),
      );
    return list;
  }),
);
const due = computed(() =>
  props.debts.map((d) => ({
    ...d,
    key: [d.id, d.currency, d.amount].join("/"),
  })),
);
const openDue = computed(() => due.value.filter((d) => !seen.value.has(d.key)));
const unread = computed(() =>
  alerts.value.filter((x) => !seen.value.has(x.id)),
);
const count = computed(() => unread.value.length + openDue.value.length);
const totals = computed(() => summarize(props.sales));
</script>
<template>
  <div v-if="!inbox" class="summary">
    <RouterLink class="sheet" :to="{ path: '/reports', query: { pub, month } }"
      >{{ t("reports.total") }}<b>{{ issues.length }}</b></RouterLink
    >
    <RouterLink class="sheet" :to="{ path: '/layout', query: { pub, month } }"
      >{{ t("desk.next") }}<b>{{ active.length }}</b></RouterLink
    >
    <RouterLink
      class="sheet"
      :to="{ path: '/notifications', query: { pub, month } }"
      >{{ t("desk.new") }}<b>{{ count }}</b></RouterLink
    >
    <div class="sheet" v-if="commercial">
      {{ t("reports.amount")
      }}<b>{{
        totals.sums
          .map((s) => formatAmount(String(s.amount), s.scale, s.currency))
          .join(" + ") || "—"
      }}</b>
    </div>
  </div>
  <h2>{{ t("desk.new") }} · {{ count }}</h2>
  <label v-if="inbox"
    ><input type="checkbox" v-model="show" />{{ t("desk.all") }}</label
  >
  <p v-if="!(show ? alerts.length + due.length : count)">
    {{ t("desk.clear") }}
  </p>
  <div
    v-for="a in (show ? alerts : unread).slice(0, inbox ? undefined : 4)"
    :key="a.id"
    class="sheet item"
  >
    <div>
      <strong
        >{{ a.i.prefix }}{{ a.i.number }} · {{ stages[a.i.status] }}</strong
      >
      <p>{{ a.text }}</p>
    </div>
    <RouterLink
      v-if="commercial && a.i.pending"
      class="action-link"
      :to="{
        path: '/orders',
        query: { issueId: a.i.id, label: a.i.prefix + a.i.number },
      }"
      >{{ t("orders.issueScope") }}</RouterLink
    >
    <RouterLink
      class="action-link"
      :to="{ path: '/issues', query: { issue: a.i.id } }"
      >{{ t("desk.open") }}</RouterLink
    >
    <button v-if="!seen.has(a.id)" @click="mark(a.id)">
      {{ t("desk.read") }}
    </button>
  </div>
  <template v-if="(show ? due : openDue).length">
    <h3>{{ t("desk.balance") }}</h3>
    <p>{{ t("desk.balanceHint") }}</p>
    <div v-for="d in show ? due : openDue" :key="d.key" class="sheet item">
      <div>
        <strong>{{ d.number }}</strong> ·
        {{ formatAmount(d.amount, d.scale, d.currency) }}
      </div>
      <RouterLink
        class="action-link"
        :to="{ path: '/payments', query: { orderId: d.id } }"
        >{{ t("common.payments") }}</RouterLink
      >
      <button v-if="!seen.has(d.key)" @click="mark(d.key)">
        {{ t("desk.read") }}
      </button>
    </div></template
  >
  <template v-if="!inbox">
    <h2>{{ t("desk.next") }}</h2>
    <p v-if="!active.length">{{ t("desk.noActive") }}</p>
    <div class="sheet item" v-for="i in active" :key="i.id">
      <div>
        <strong>{{ i.prefix }}{{ i.number }} · {{ dateLabel(i.date) }}</strong>
        <p>
          {{ stages[i.status] }}
          {{
            i.deadline
              ? " · " +
                new Date(i.deadline).toLocaleString(languageTag(), {
                  timeZone: zone,
                })
              : ""
          }}
        </p>
      </div>
      <RouterLink
        class="action-link"
        :to="{ path: '/issues', query: { issue: i.id } }"
        >{{ t("desk.open") }}</RouterLink
      >
      <RouterLink
        class="action-link"
        :to="{ path: '/layout', query: { issue: i.id, pub, month } }"
        >{{ t("reports.open") }}</RouterLink
      >
    </div>
    <Finance
      v-if="
        commercial &&
        (can('payments.read') || can('payments.manage')) &&
        issues.length
      "
      :issues="issues"
      :sales="sales"
      @reload="emit('reload')"
    />
  </template>
</template>
<style scoped>
.summary {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(185px, 100%), 1fr));
  gap: 12px;
}
.summary > * {
  padding: 18px;
  text-decoration: none;
  color: var(--muted);
}
.summary a:hover {
  background: var(--selected);
}
b {
  font-size: 24px;
  display: block;
  color: var(--ink);
  overflow-wrap: anywhere;
}
h2 {
  margin-top: 24px;
}
.item {
  margin: 10px 0;
  padding: 14px 18px;
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}
.item > div {
  flex: 1 1 200px;
}
p {
  margin: 4px 0;
}
</style>
