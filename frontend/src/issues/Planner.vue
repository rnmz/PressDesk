<script setup lang="ts">
import { languageTag } from "../i18n";

import { t } from "../i18n";

import { computed, nextTick, onMounted, onUnmounted, ref, watch } from "vue";
import { useRoute } from "vue-router";
import {
  CalendarDays,
  List,
  ChevronLeft,
  ChevronRight,
  Settings2,
  Plus,
  RefreshCw,
  Clock3,
} from "@lucide/vue";
import { can, message, type Schema } from "../api";
import {
  planning,
  stages,
  days,
  dayKey,
  today,
  deadline,
  stamp,
  dateLabel,
  frequencies,
  type Issue,
  type Schedule,
  type Publication,
} from "./service";
import ScheduleEditor from "./ScheduleEditor.vue";
import Agenda from "./Agenda.vue";
import Generate from "./Generate.vue";
import IssueDialog from "./IssueDialog.vue";
import "./planning.css";
const pubs = ref<Publication[]>([]),
  id = ref(""),
  pub = computed(() => pubs.value.find((p) => p.id === id.value));
const route = useRoute();
const manage = computed(() => !!can("issues.manage") && !!pub.value?.active);
const items = ref<Issue[]>([]),
  rule = ref<Schedule>(),
  month = ref(""),
  status = ref(""),
  view = ref<"calendar" | "list" | "agenda">(
    window.matchMedia("(max-width: 650px)").matches ? "list" : "calendar",
  );
const busy = ref(true),
  error = ref(""),
  notice = ref(""),
  modal = ref(""),
  date = ref(""),
  detail = ref<Schema["IssueDetail"]>();
const now = ref(Date.now()),
  timer = setInterval(() => (now.value = Date.now()), 30000);
const agendaRevision = ref(0);
onUnmounted(() => clearInterval(timer));
const localDay = computed(() => {
  void now.value;
  return today(pub.value?.timezone || "UTC");
});
const monthNames = Array.from({ length: 12 }, (_, i) =>
  new Date(2028, i, 1).toLocaleString(languageTag(), { month: "long" }),
);
const first = computed(() => month.value + "-01");
const start = computed(() => new Date(first.value + "T00:00:00Z"));
const last = computed(() => {
  const d = new Date(start.value);
  d.setUTCMonth(d.getUTCMonth() + 1, 0);
  return dayKey(d);
});
const cells = computed(() => {
  const n = Number(last.value.slice(-2));
  const offset = (start.value.getUTCDay() + 6) % 7;
  return Array.from({ length: Math.ceil((n + offset) / 7) * 7 }, (_, i) =>
    i < offset || i >= n + offset
      ? ""
      : month.value + "-" + String(i - offset + 1).padStart(2, "0"),
  );
});
const visible = computed(() =>
  items.value.filter((i) => !status.value || i.status === status.value),
);
const calendar = computed(() => new Map(visible.value.map((i) => [i.date, i])));
const late = (i: Issue) =>
  !!deadline(i) && Date.parse(deadline(i)!) < now.value;
const overdue = computed(() => items.value.filter(late).length);
const active = computed(() =>
  items.value.filter(
    (i) => !["cancelled", "archived", "published"].includes(i.status),
  ),
);
const soon = computed(
  () =>
    active.value
      .filter((i) => deadline(i))
      .sort((a, b) => Date.parse(deadline(a)!) - Date.parse(deadline(b)!))[0],
);
let seq = 0;
async function init() {
  busy.value = true;
  error.value = "";
  try {
    pubs.value = await planning.publications();
    const target = String(route.query.issue || "");
    if (target) {
      const selected = await planning.detail(target);
      id.value = selected.issue.publicationId;
      await nextTick();
      month.value = selected.issue.date.slice(0, 7);
      await load();
      detail.value = selected;
      date.value = selected.issue.date;
      modal.value = "issue";
      return;
    }
    id.value = (pubs.value.find((p) => p.active) || pubs.value[0])?.id || "";
  } catch (e) {
    error.value = message(e);
  } finally {
    busy.value = false;
  }
}
onMounted(init);
watch(id, () => {
  month.value = localDay.value.slice(0, 7);
  status.value = "";
  notice.value = "";
  rule.value = undefined;
  load();
});
async function load() {
  if (!id.value || !month.value) return;
  const token = ++seq;
  busy.value = true;
  error.value = "";
  items.value = [];
  try {
    const [data, settings] = await Promise.all([
      planning.month(id.value, first.value, last.value),
      planning.schedule(id.value),
    ]);
    if (seq !== token) return;
    items.value = data.items;
    rule.value = settings;
  } catch (e) {
    if (token === seq) error.value = message(e);
  } finally {
    if (token === seq) busy.value = false;
  }
}
async function refresh() {
  await load();
  agendaRevision.value++;
}
function move(n: number) {
  const d = new Date(start.value);
  d.setUTCMonth(d.getUTCMonth() + n);
  go(n ? dayKey(d).slice(0, 7) : localDay.value.slice(0, 7));
}
function go(m: string) {
  if (!/^\d{4}-\d{2}$/.test(m) || m < "1900-01" || m > "9998-12") return;
  month.value = m;
  notice.value = "";
  load();
}
const free = computed(
  () =>
    cells.value.find(
      (d) => d >= localDay.value && !items.value.some((i) => i.date === d),
    ) || cells.value.find((d) => d && !items.value.some((i) => i.date === d)),
);
async function open(day: string, selected?: Issue) {
  if (busy.value || !rule.value) return;
  const i = selected ?? items.value.find((item) => item.date === day);
  if (!i && !manage.value) return;
  detail.value = undefined;
  date.value = day;
  error.value = "";
  notice.value = "";
  const token = seq;
  try {
    if (i) {
      busy.value = true;
      const res = await planning.detail(i.id);
      if (seq !== token) return;
      detail.value = res;
      date.value = res.issue.date;
    }
    modal.value = "issue";
  } catch (e) {
    error.value = message(e);
  } finally {
    if (seq === token) busy.value = false;
  }
}
function saved(i: Issue) {
  modal.value = "";
  if (view.value !== "agenda" || !detail.value) {
    month.value = i.date.slice(0, 7);
    if (view.value === "agenda") view.value = "calendar";
  }
  status.value = "";
  notice.value = t("issues.issue") + i.prefix + i.number + t("issues.saved");
  load();
  agendaRevision.value++;
}
function generated(result: Schema["Generated"]) {
  modal.value = "";
  notice.value =
    t("issues.issues_created") +
    result.created +
    t("issues.occupied_dates") +
    result.skipped;
  view.value = "calendar";
  if (result.dates.length) month.value = result.dates[0].slice(0, 7);
  status.value = "";
  load();
  agendaRevision.value++;
}
</script>
<template>
  <article class="planner">
    <div class="heading">
      <div>
        <h1>{{ t("common.issues") }}</h1>
        <p>
          {{ t("issues.the_publication_calendar_choose_a_publication") }}
        </p>
      </div>
      <div class="commands" v-if="pub && rule">
        <button @click="modal = 'rule'" :disabled="busy">
          <Settings2 />{{
            manage ? t("issues.configure_schedule") : t("issues.view_schedule")
          }}
        </button>
        <button
          v-if="manage && rule.version"
          :disabled="busy"
          @click="modal = 'generate'"
        >
          {{ t("issues.create_from_schedule") }}
        </button>
        <button
          v-if="manage"
          class="primary"
          :disabled="busy || !free"
          @click="open(free!)"
        >
          <Plus />{{ t("issues.new_issue") }}
        </button>
      </div>
    </div>
    <p role="alert" v-if="error">
      {{ error }}
      <button @click="pub ? load() : init()">{{ t("common.retry") }}</button>
    </p>
    <p role="status" v-if="notice">{{ notice }}</p>
    <div v-if="!pub && !busy && !error" class="empty sheet">
      <CalendarDays />
      <h2>{{ t("issues.add_a_publication_first") }}</h2>
      <RouterLink
        class="action-link"
        v-if="can('publications.manage')"
        to="/publications"
        >{{ t("common.to_publications") }}</RouterLink
      >
    </div>
    <template v-if="pub && month">
      <div class="pubselect filter-panel">
        <select
          v-model="id"
          :aria-label="t('common.publication')"
          :disabled="busy"
        >
          <option v-for="p in pubs" :key="p.id" :value="p.id">
            {{ p.name }}{{ p.active ? "" : t("common.archive") }}
          </option>
        </select>
        <span
          >{{ pub.timezone }} ·
          {{ rule ? frequencies[rule.frequency] : "" }}</span
        >
        <button
          class="icon"
          :aria-label="t('issues.refresh_issues')"
          :disabled="busy"
          @click="refresh"
        >
          <RefreshCw />
        </button>
      </div>
      <div class="metrics" v-if="view !== 'agenda'">
        <div>
          <small>{{ t("issues.for_the_month") }}</small><strong>{{
            items.length
          }}</strong>
        </div>
        <div>
          <small>{{ t("common.in_progress") }}</small><strong>{{
            active.length
          }}</strong>
        </div>
        <div :class="{ late: overdue }">
          <small>{{ t("issues.overdue") }}</small><strong>{{ overdue }}</strong>
        </div>
        <button
          v-if="soon"
          type="button"
          @click="open(soon.date)"
          :class="{ late: late(soon) }"
        >
          <Clock3 />
          <div>
            <small
              >{{ t("issues.first_deadline") }} {{ soon.prefix
              }}{{ soon.number }}</small
            ><b>{{ stamp(deadline(soon)!, soon.timezone) }}</b>
          </div>
        </button>
      </div>
      <div class="tools">
        <div class="commands">
          <button
            class="icon"
            :aria-label="t('common.previous_month')"
            @click="move(-1)"
          >
            <ChevronLeft />
          </button>
          <select
            :aria-label="t('issues.month')"
            :value="month.slice(5)"
            @change="
              go(month.slice(0, 5) + ($event.target as HTMLSelectElement).value)
            "
          >
            <option
              v-for="(label, index) in monthNames"
              :key="index"
              :value="String(index + 1).padStart(2, '0')"
            >
              {{ label.charAt(0).toUpperCase() + label.slice(1) }}
            </option>
          </select>
          <input
            type="number"
            :aria-label="t('issues.year')"
            min="1900"
            max="9998"
            :value="month.slice(0, 4)"
            @change="
              go(($event.target as HTMLInputElement).value + month.slice(4));
              ($event.target as HTMLInputElement).value = month.slice(0, 4);
            "
          />
          <button
            class="icon"
            :aria-label="t('common.next_month')"
            @click="move(1)"
          >
            <ChevronRight />
          </button>
          <button @click="move(0)">{{ t("common.today") }}</button>
        </div>
        <select :aria-label="t('issues.issue_status')" v-model="status">
          <option value="">{{ t("common.all_statuses") }}</option>
          <option v-for="(label, k) in stages" :key="k" :value="k">
            {{ label }}
          </option>
        </select>
        <div class="commands">
          <button
            :aria-pressed="view === 'calendar'"
            @click="view = 'calendar'"
          >
            <CalendarDays />{{ t("issues.calendar") }}</button
          ><button :aria-pressed="view === 'list'" @click="view = 'list'">
            <List />{{ t("issues.list") }}
          </button>
          <button :aria-pressed="view === 'agenda'" @click="view = 'agenda'">
            <Clock3 />{{ t("issues.deadlines") }}
          </button>
        </div>
      </div>
      <p v-if="busy">{{ t("common.loading") }}</p>
      <template v-else-if="!error">
        <div class="sheet" v-if="view === 'calendar'">
          <div class="monthgrid">
            <b v-for="d in days" :key="d">{{ d }}</b>
            <div
              v-for="(d, index) in cells"
              :key="index"
              class="cell"
              :class="{ today: d === localDay }"
            >
              <template v-if="d"
                ><button
                  v-if="calendar.has(d)"
                  class="entry"
                  :aria-label="
                    dateLabel(d) +
                    ' ' +
                    calendar.get(d)!.prefix +
                    calendar.get(d)!.number
                  "
                  @click="open(d)"
                >
                  <span>{{ Number(d.slice(-2)) }}</span>
                  <b
                    >{{ calendar.get(d)!.prefix
                    }}{{ calendar.get(d)!.number }}</b
                  >
                  <em :class="calendar.get(d)!.status">{{
                    stages[calendar.get(d)!.status]
                  }}</em>
                  <small v-if="late(calendar.get(d)!)" class="late">{{
                    t("common.deadline_passed")
                  }}</small>
                </button>
                <button
                  v-else-if="manage && !items.some((i) => i.date === d)"
                  :aria-label="t('issues.create') + dateLabel(d)"
                  class="addday"
                  @click="open(d)"
                >
                  {{ Number(d.slice(-2)) }}<Plus />
                </button>
                <span v-else>{{ Number(d.slice(-2)) }}</span></template
              >
            </div>
          </div>
        </div>
        <Agenda
          v-else-if="view === 'agenda'"
          :publication="id"
          :from="first"
          :to="last"
          :status="status"
          :now="now"
          :revision="agendaRevision"
          @open="(i) => open(i.date, i)"
        />
        <div class="sheet" v-else>
          <button
            class="line"
            v-for="i in visible"
            :key="i.id"
            @click="open(i.date)"
          >
            <div>
              <b>{{ i.prefix }}{{ i.number }} · {{ dateLabel(i.date) }}</b
              ><span
                >{{ i.pages }} {{ t("issues.pages_2") }}
                {{
                  i.generated ? t("issues.by_schedule") : t("issues.manual")
                }}</span
              >
            </div>
            <div v-if="deadline(i)" :class="{ late: late(i) }">
              {{ stamp(deadline(i)!, i.timezone)
              }}<span>{{
                late(i)
                  ? t("common.deadline_passed")
                  : t("issues.next_deadline")
              }}</span>
            </div>
            <em :class="i.status">{{ stages[i.status] }}</em><ChevronRight />
          </button>
        </div>
        <p v-if="view !== 'agenda' && !visible.length" class="noissues">
          {{
            status
              ? t("issues.no_issues_with_the_selected_status")
              : manage
                ? t("issues.no_issues_this_month_select_a")
                : t("issues.no_issues_this_month")
          }}
        </p>
      </template>
      <template v-if="rule">
        <ScheduleEditor
          v-if="modal === 'rule'"
          :pub="pub"
          :rule="rule"
          :manage="manage"
          @close="modal = ''"
          @saved="
            (v) => {
              rule = v;
              modal = '';
              notice = t('issues.schedule_saved_select_by_schedule_to');
            }
          "
        />
        <Generate
          v-if="modal === 'generate'"
          :pub="pub"
          :rule="rule"
          :first="first"
          :last="last"
          @close="modal = ''"
          @saved="generated"
        />
        <IssueDialog
          v-if="modal === 'issue'"
          :pub="pub"
          :manage="manage"
          :rule="rule"
          :detail="detail"
          :date="date"
          @close="modal = ''"
          @saved="saved"
        />
      </template>
    </template>
  </article>
</template>
