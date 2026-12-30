<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import { useRoute } from "vue-router";
import Desk from "./Desk.vue";
import { finance, price } from "./finance";
import Finance from "./Finance.vue";
import { can, message, type Schema } from "../api";
import { day, money, type Sheet, type Entry } from "./exportCells";
import { t, locale } from "../i18n";
import { formatAmount } from "../payments/service";
import {
  planning,
  stages,
  dateLabel,
  today,
  reportMonth,
  timing,
  summarize,
  type Publication,
  type MonthlyIssue,
  type Sale,
} from "./service";
const props = defineProps<{ reports: boolean }>();
const route = useRoute();
const overview = computed(() =>
  ["dashboard", "notifications"].includes(String(route.params.section)),
);
const debts = ref<Schema["OrderDebt"][]>([]);
const pubs = ref<Publication[]>([]),
  pub = ref(""),
  month = ref(""),
  issues = ref<MonthlyIssue[]>([]),
  sales = ref<Sale[]>([]),
  selected = ref(""),
  busy = ref(true),
  error = ref("");
const commercial = computed(
  () =>
    (props.reports || overview.value) &&
    (can("orders.read") || can("orders.manage")),
);
onMounted(async () => {
  try {
    pubs.value = await planning.publications();
    const first =
      pubs.value.find((p) => p.id === route.query.pub) ||
      pubs.value.find((p) => p.active) ||
      pubs.value[0];
    if (!first) {
      busy.value = false;
      return;
    }
    pub.value = first.id;
    month.value = /^\d{4}-(0[1-9]|1[012])$/.test(String(route.query.month))
      ? String(route.query.month)
      : today(first.timezone).slice(0, 7);
  } catch (e) {
    error.value = message(e);
    busy.value = false;
  }
});
const periodFilter = ref<ReturnType<typeof timing> | "total">("total");
const matching = computed(() =>
  issues.value.filter(
    (i) => periodFilter.value === "total" || timing(i) === periodFilter.value,
  ),
);
const visible = computed(() =>
  matching.value.filter((i) => !selected.value || selected.value === i.id),
);
function filterTiming(value: typeof periodFilter.value) {
  periodFilter.value = value;
  selected.value = "";
}
let seq = 0;
async function load(background = false) {
  const token = ++seq;
  error.value = "";
  if (!background) {
    issues.value = [];
    sales.value = [];
    debts.value = [];
  }
  if (!pub.value || !month.value) {
    busy.value = false;
    return;
  }
  busy.value = !background;
  try {
    const result = await reportMonth(pub.value, month.value);
    if (token === seq) {
      issues.value = result.issues;
      sales.value = result.sales;
      debts.value = result.debts;
      if (!matching.value.some((i) => i.id === selected.value))
        selected.value = "";
    }
  } catch (e) {
    if (token === seq) error.value = message(e);
  } finally {
    if (token === seq) busy.value = false;
  }
}
watch([pub, month], () => {
  filterTiming("total");
  void load();
});
const counts = computed(() =>
  (
    [
      "total",
      "onTime",
      "late",
      "overdue",
      "pending",
      "cancelled",
      "unknown",
    ] as const
  )
    .map((key) => ({
      key,
      n:
        key === "total"
          ? issues.value.length
          : issues.value.filter((i) => timing(i) === key).length,
    }))
    .filter((x) => x.key !== "unknown" || x.n),
);
const display = (v: Entry) => (typeof v === "object" ? v.text : v);
const date = (iso: string) => day(dateLabel(iso), iso, locale.value);
function exportTotals({
  paid,
  free,
  sums,
}: ReturnType<typeof summarize>): Entry[] {
  const text =
    sums
      .map((s) => formatAmount(String(s.amount), s.scale, s.currency))
      .join(" + ") || "—";
  const s = sums[0];
  return [
    paid,
    free,
    sums.length === 1 ? money(text, s.amount, s.scale, s.currency) : text,
  ];
}
function totals(rows: Sale[]) {
  return exportTotals(summarize(rows)).map(display);
}
const metrics = computed(() => [
  t("reports.paid"),
  t("reports.free"),
  t("reports.amount"),
]);
const rows = computed(() =>
  visible.value.map((i) => {
    const entries: Entry[] = [
      i.prefix + i.number,
      date(i.date),
      stages[i.status],
      i.pages,
    ];
    if (props.reports)
      entries.push(
        i.released ? date(i.released) : "—",
        t(`reports.${timing(i)}` as const),
      );
    if (commercial.value)
      entries.push(
        ...exportTotals(summarize(sales.value.filter((s) => s.issue === i.id))),
      );
    return { id: i.id, entries, cells: entries.map(display) };
  }),
);
const headers = computed(() => [
  t("reports.issue"),
  t("reports.plan"),
  t("reports.status"),
  t("reports.pages"),
  ...(props.reports ? [t("reports.actual"), t("reports.timing")] : []),
  ...(commercial.value ? metrics.value : []),
]);
const subset = computed(() =>
  sales.value.filter((s) => visible.value.some((i) => s.issue === i.id)),
);
const groups = computed(() =>
  (["seller", "block"] as const).map((field) => {
    const map = new Map<string, Sale[]>();
    for (const s of subset.value) {
      const key = field === "seller" ? s.actor : s.block;
      const items = map.get(key) ?? [];
      items.push(s);
      map.set(key, items);
    }
    const entries = [...map.values()].map((items) => [
      items[0][field],
      ...exportTotals(summarize(items)),
    ]);
    return {
      entries,
      title: field === "seller" ? t("reports.bySeller") : t("reports.byBlock"),
      headers: [t(`reports.${field}` as const), ...metrics.value],
      rows: entries.map((row) => row.map(display)),
    };
  }),
);
const exporting = ref(false),
  exportError = ref("");
async function download(kind: "csv" | "xlsx") {
  if (exporting.value) return;
  exporting.value = true;
  exportError.value = "";
  try {
    const filename = "PressDesk-" + pub.value + "-" + month.value + "." + kind;
    const metadata = [
      [
        t("reports.publication"),
        pubs.value.find((p) => p.id === pub.value)?.name || "",
        t("reports.month"),
        month.value,
      ],
      [
        t("reports.timing"),
        t(`reports.${periodFilter.value}` as const),
        t("reports.total"),
        rows.value.length,
      ],
    ];
    const context = selected.value
      ? (rows.value[0]?.cells[0] ?? "")
      : metadata[1][1];

    const sheets: Sheet[] = [
      {
        title: t("common.issues"),
        headers: headers.value,
        rows: rows.value.map((r) => r.entries),
      },
    ];
    if (commercial.value) {
      sheets.push({
        title: t("reports.sales"),
        headers: [t("reports.sales"), ...metrics.value],
        rows: [[context, ...exportTotals(summarize(subset.value))]],
      });
      for (const g of groups.value)
        sheets.push({
          csvHeading: [g.title, context],
          title: g.title,
          headers: g.headers,
          rows: g.entries,
        });
      if (can("payments.read") || can("payments.manage")) {
        sheets.push({
          csvHeading: [t("desk.money")],
          title: t("desk.money"),
          headers: [
            t("reports.issue"),
            t("reports.plan"),
            t("reports.amount"),
            t("desk.cost"),
            t("desk.profit"),
          ],
          rows: finance(visible.value, subset.value).map((r) => {
            const amount = (n: bigint) =>
              money(price(n, r.scale, r.currency), n, r.scale, r.currency);
            return [
              r.i.prefix + r.i.number,
              date(r.i.date),
              amount(r.amount),
              r.cost ? amount(BigInt(r.cost.amount)) : "—",
              r.profit === undefined ? "—" : amount(r.profit),
            ];
          }),
        });
      }
    }
    let blob: Blob;
    if (kind === "xlsx") {
      const { workbook } = await import("./workbook");
      blob = new Blob([await workbook(sheets, metadata.flat().join(" · "))], {
        type: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
      });
    } else {
      const data: Entry[][] = [...metadata];
      for (const s of sheets) {
        data.push([]);
        if (s.csvHeading) data.push(s.csvHeading);
        data.push(s.headers, ...s.rows);
      }
      const csv = data
        .map((row) =>
          row
            .map(
              (v) =>
                '"' +
                String(display(v))
                  .replace(/^(?=\s*[=+@-])/, "'")
                  .replaceAll('"', '""') +
                '"',
            )
            .join(";"),
        )
        .join("\r\n");
      blob = new Blob(["\ufeff", csv], { type: "text/csv;charset=utf-8" });
    }
    const a = document.createElement("a");
    a.href = URL.createObjectURL(blob);
    a.download = filename;
    a.click();
    setTimeout(() => URL.revokeObjectURL(a.href), 1000);
  } catch {
    exportError.value = t("reports.exportError");
  } finally {
    exporting.value = false;
  }
}
</script>
<template>
  <article class="commerce monthly">
    <div class="heading">
      <h1>
        {{
          overview
            ? route.params.section === "dashboard"
              ? t("desk.home")
              : t("desk.inbox")
            : reports
              ? t("reports.title")
              : t("common.layout_and_pdf")
        }}
      </h1>
      <div v-if="reports && rows.length" class="downloads">
        <button :disabled="exporting" @click="download('csv')">
          {{ t("reports.csv") }}
        </button>
        <button :disabled="exporting" @click="download('xlsx')">
          {{ t("reports.xlsx") }}
        </button>
      </div>
    </div>
    <p v-if="exportError" role="alert">{{ exportError }}</p>
    <div class="filters filter-panel">
      <label
        >{{ t("reports.publication")
        }}<select v-model="pub">
          <option v-for="p in pubs" :key="p.id" :value="p.id">
            {{ p.name }}
          </option>
        </select></label
      >
      <label
        >{{ t("reports.month")
        }}<input :disabled="!pub" type="month" v-model="month" required
      /></label>
      <button :disabled="busy || !month" @click="load()">
        {{ t("reports.refresh") }}
      </button>
    </div>
    <p v-if="error" role="alert">{{ error }}</p>
    <p v-else-if="busy">{{ t("reports.loading") }}</p>
    <p v-else-if="!pub">{{ t("reports.none") }}</p>
    <Desk
      v-else-if="month && overview"
      :key="pub + month"
      :pub="pub"
      :zone="pubs.find((p) => p.id === pub)?.timezone"
      :month="month"
      :issues="issues"
      :sales="sales"
      :commercial="!!commercial"
      :debts="debts"
      :inbox="route.params.section === 'notifications'"
      @reload="load(true)"
    />
    <template v-else-if="month">
      <template v-if="reports">
        <p>{{ t("reports.basis") }}</p>
        <div class="stats">
          <button
            type="button"
            v-for="c in counts"
            :key="c.key"
            :class="c.key"
            :aria-pressed="periodFilter === c.key"
            @click="filterTiming(c.key)"
          >
            {{ t(`reports.${c.key}` as const) }}<strong>{{ c.n }}</strong>
          </button>
        </div>
      </template>
      <div v-if="reports && matching.length" class="filters">
        <label
          >{{ t("reports.issue")
          }}<select v-model="selected" :aria-label="t('reports.issue')">
            <option value="">{{ t("reports.all") }}</option>
            <option v-for="i in matching" :key="i.id" :value="i.id">
              {{ i.prefix }}{{ i.number }} · {{ dateLabel(i.date) }}
            </option>
          </select></label
        >
      </div>
      <p v-if="!rows.length">
        {{ issues.length ? t("reports.noMatch") : t("reports.empty") }}
      </p>
      <div v-else class="sheet scroll">
        <table>
          <thead>
            <tr>
              <th v-for="h in headers" :key="h">{{ h }}</th>
              <th v-if="!reports"></th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="r in rows" :key="r.id">
              <td v-for="(v, j) in r.cells" :key="j" :data-label="headers[j]">
                {{ v }}
              </td>
              <td v-if="!reports">
                <RouterLink
                  class="action-link"
                  :to="{ path: '/layout', query: { issue: r.id, pub, month } }"
                  >{{ t("reports.open") }} →</RouterLink
                >
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <Finance
        v-if="
          commercial &&
          (can('payments.read') || can('payments.manage')) &&
          rows.length
        "
        :issues="visible"
        :sales="subset"
        @reload="load"
      />
      <section v-if="commercial && rows.length">
        <div class="filters">
          <h2>{{ t("reports.sales") }}</h2>
        </div>
        <p>{{ t("reports.note") }}</p>
        <div class="stats">
          <div v-for="(v, k) in totals(subset)" :key="k">
            {{ metrics[k] }}<strong>{{ v }}</strong>
          </div>
        </div>
        <p v-if="!subset.length">{{ t("reports.nosales") }}</p>
        <template v-else
          ><div v-for="g in groups" :key="g.title">
            <h3>{{ g.title }}</h3>
            <div class="sheet scroll">
              <table>
                <thead>
                  <tr>
                    <th v-for="h in g.headers" :key="h">{{ h }}</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="(row, k) in g.rows" :key="k">
                    <td
                      v-for="(v, j) in row"
                      :key="j"
                      :data-label="g.headers[j]"
                    >
                      {{ v }}
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div></template
        >
      </section>
    </template>
  </article>
</template>
<style scoped>
.monthly {
  min-width: 0;
  padding-bottom: 40px;
}
.filters,
.stats {
  display: flex;
  flex-wrap: wrap;
  gap: 14px;
  align-items: end;
  margin: 22px 0;
}
.filters label {
  display: grid;
  gap: 5px;
  max-width: 100%;
}
.filters select {
  max-width: 100%;
}
.filters h2 {
  margin-right: auto;
}
.stats {
  align-items: stretch;
  gap: 1px;
  background: var(--line);
  border: 1px solid var(--line);
  border-radius: 12px;
  overflow: hidden;
}
.stats button {
  border: 0;
  border-radius: 0;
  display: block;
  text-align: left;
  font-weight: 400;
}
.stats button[aria-pressed="true"] {
  background: var(--selected);
  box-shadow: inset 0 -3px var(--accent);
}
.stats button:hover {
  background: var(--soft);
}
.stats button,
.stats div {
  flex: 1 1 124px;
  padding: 14px;
  background: white;
  font-size: 13px;
  color: var(--muted);
}
strong {
  display: block;
  color: var(--ink);
  font-size: 23px;
}
.late strong,
.overdue strong,
[role="alert"] {
  color: #a63d22;
}
.onTime strong,
a {
  color: var(--accent);
}
.scroll {
  overflow: auto;
  max-width: 100%;
}
table {
  width: 100%;
  border-collapse: collapse;
  text-align: left;
  white-space: nowrap;
}
th,
td {
  padding: 14px;
  border-bottom: 1px solid var(--line);
}
th {
  background: var(--soft);
  color: var(--ink);
  font-size: 13px;
}
tbody tr:last-child td {
  border-bottom: 0;
}
tbody tr:hover {
  background: #f5faf7;
}
p {
  color: var(--muted);
}
@media (max-width: 650px) {
  .scroll {
    background: none;
    border: 0;
    box-shadow: none;
    overflow: visible;
  }
  table,
  tbody,
  tr,
  td {
    display: block;
    white-space: normal;
  }
  thead {
    position: absolute;
    width: 1px;
    height: 1px;
    clip-path: inset(50%);
    overflow: hidden;
  }
  tr {
    background: white;
    border: 1px solid var(--line);
    border-radius: var(--card-radius);
    padding: 10px 14px;
    margin-bottom: 12px;
  }
  td {
    border: 0;
    padding: 5px 0;
    overflow-wrap: anywhere;
  }
  td[data-label] {
    display: flex;
    justify-content: space-between;
    gap: 12px;
    text-align: right;
  }
  td[data-label]::before {
    content: attr(data-label);
    color: var(--muted);
    text-align: left;
    font-size: 14px;
  }
  td:first-child {
    font-weight: 700;
    border-bottom: 1px solid var(--line);
    margin-bottom: 5px;
  }
  .action-link {
    width: 100%;
    background: var(--soft);
  }
}
</style>

<style scoped>
.downloads {
  display: flex;
  flex-wrap: wrap;
  gap: 0.6rem;
}
</style>
