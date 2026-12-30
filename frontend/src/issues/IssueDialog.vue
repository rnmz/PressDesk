<script setup lang="ts">
import { t } from "../i18n";

import { computed, ref, watch } from "vue";
import { useRouter } from "vue-router";
import { can, message, type Schema } from "../api";
import {
  dateLabel,
  planning,
  stages,
  steps,
  stamp,
  shift,
  wall,
  deadlineProblem,
  type Publication,
  type Schedule,
  type Issue,
  type Stage,
} from "./service";
import Modal from "../Modal.vue";
const props = defineProps<{
  pub: Publication;
  rule: Schedule;
  detail?: Schema["IssueDetail"];
  date: string;
  manage: boolean;
}>();
const emit = defineEmits<{ close: []; saved: [issue: Issue] }>();
const router = useRouter();
const issue = props.detail?.issue;
const zone = issue?.timezone || props.pub.timezone;
const mode = ref<"view" | "edit" | "transition">(issue ? "view" : "edit");
const target = ref<Stage>("planned"),
  reason = ref(""),
  error = ref(""),
  busy = ref(false);
const stageActions: Partial<Record<Stage, string>> = {
  accepting_ads: t("issues.open_advertising_intake"),
  layout_in_progress: t("issues.start_layout"),
  proofing: t("issues.send_for_proofing"),
  approved_for_print: t("issues.approve_for_print"),
  exported: t("issues.mark_export_complete"),
  published: t("issues.confirm_issue_publication"),
  cancelled: t("issues.cancel_issue"),
  archived: t("issues.archive_issue"),
};
function stageAction(stage: Stage) {
  return stageActions[stage] || stages[stage];
}
const form = ref<Schema["IssueInput"]>({
  publicationId: props.pub.id,
  version: issue?.version || 0,
  number: issue?.number || 0,
  pages: issue?.pages || props.pub.pages,
  date: props.date,
  intake: wall(issue?.intake || null, zone),
  layout: wall(issue?.layout || null, zone),
  proof: wall(issue?.proof || null, zone),
});
const attempted = ref(false);
const problem = computed(() =>
  attempted.value ? deadlineProblem(form.value.date, form.value) : null,
);
const deadlineMessage = computed(() => {
  const p = problem.value;
  if (!p) return "";
  return p.previous
    ? t("issues.the_field_deadline_must_be_at")
        .replace("{field}", steps[p.field])
        .replace("{previous}", steps[p.previous])
    : t("issues.the_field_deadline_must_be_on").replace(
        "{field}",
        steps[p.field],
      );
});
function applyRule() {
  if (!form.value.date) return;
  for (const k of ["intake", "layout", "proof"] as const) {
    const c = props.rule[k];
    form.value[k] = c ? shift(form.value.date, -c.days) + "T" + c.clock : "";
  }
}
if (!issue) applyRule();
watch(
  () => form.value.date,
  () => {
    if (!issue) applyRule();
  },
);
const title = computed(() =>
  issue
    ? issue.prefix + issue.number + " · " + dateLabel(issue.date)
    : t("issues.new_issue"),
);
function transition(to: Stage) {
  target.value = to;
  mode.value = "transition";
  reason.value = "";
}
async function save() {
  error.value = "";
  if (!props.manage || mode.value === "view") return;
  busy.value = true;
  try {
    if (mode.value === "transition" && issue) {
      emit(
        "saved",
        await planning.change(issue.id, {
          status: target.value,
          version: issue.version,
          reason: reason.value,
        }),
      );
      return;
    }
    attempted.value = true;
    if (problem.value) return;
    emit("saved", await planning.save(issue?.id || "", form.value));
  } catch (e) {
    error.value = message(e);
  } finally {
    busy.value = false;
  }
}
</script>
<template>
  <Modal
    :title="mode === 'transition' ? stageAction(target) : title"
    :readonly="mode === 'view'"
    :interactive="true"
    :busy="busy"
    :error="error"
    :submit-label="
      mode === 'transition' ? t('issues.confirm') : t('common.save')
    "
    @close="emit('close')"
    @save="save"
  >
    <p>{{ pub.name }} · {{ zone }}</p>
    <template v-if="mode === 'view' && issue && detail">
      <div class="issue-summary">
        <em :class="issue.status">{{ stages[issue.status] }}</em><span
          >{{
            issue.generated ? t("issues.by_schedule") : t("issues.manual")
          }}
          · {{ issue.pages }} {{ t("issues.pages") }}</span
        >
      </div>
      <h3>{{ t("issues.production_deadlines") }}</h3>
      <div class="deadline" v-for="(label, k) in steps" :key="k">
        <span>{{ label }}</span><b>{{
          issue[k] ? stamp(issue[k]!, zone) : t("issues.not_set")
        }}</b>
      </div>
      <p>{{ t("issues.page_count") }} · {{ issue.pages }}</p>
      <button
        type="button"
        @click="
          router.push({
            path: '/layout',
            query: {
              issue: issue.id,
              pub: issue.publicationId,
              month: issue.date.slice(0, 7),
            },
          })
        "
      >
        {{ t("issues.open_layout_and_pdf") }}
      </button>
      <button
        type="button"
        v-if="can('orders.read') || can('orders.manage')"
        @click="
          router.push({
            path: '/orders',
            query: {
              issueId: issue.id,
              label:
                issue.prefix + issue.number + ' · ' + dateLabel(issue.date),
            },
          })
        "
      >
        {{ t("orders.issueScope") }}
      </button>
      <section
        v-if="detail.printReadiness.pendingPlacements"
        class="readiness-notice"
        role="status"
      >
        <strong>{{ t("issues.issue_is_not_ready_for_print") }}</strong>
        <p>
          {{ t("issues.placements_awaiting_confirmation_or_proofing") }} ·
          {{ detail.printReadiness.pendingPlacements }}
        </p>
        <p v-if="detail.printReadiness.unconfirmedPlacements">
          {{ t("issues.of_these_in_unconfirmed_orders") }} ·
          {{ detail.printReadiness.unconfirmedPlacements }}
        </p>
        <p>
          {{ t("issues.confirm_the_orders_then_mark_placements") }}
        </p>
      </section>
      <div v-if="manage" class="commands">
        <p class="field-help">
          {{ t("issues.the_actions_below_record_production_progress") }}
        </p>
        <button type="button" v-if="detail.editable" @click="mode = 'edit'">
          {{ t("common.edit") }}
        </button>
        <button
          type="button"
          v-for="stage in detail.next"
          :key="stage"
          :class="stage === 'cancelled' ? 'danger' : 'primary'"
          :disabled="
            detail.printReadiness.pendingPlacements > 0 &&
            ['approved_for_print', 'exported', 'published'].includes(stage)
          "
          @click="transition(stage)"
        >
          {{ stageAction(stage) }}
        </button>
      </div>
      <h3>{{ t("issues.status_history") }}</h3>
      <div class="history" v-for="h in detail.history" :key="h.status + h.time">
        <b>{{ stages[h.status] }}</b>
        <p>{{ h.actor }} · {{ stamp(h.time, zone) }}</p>
        <div v-if="h.reason">
          {{
            h.reason === "Layout revised" && h.status === "proofing"
              ? t("issues.layout_revised")
              : h.reason
          }}
        </div>
      </div>
    </template>
    <template v-else-if="mode === 'transition' && issue">
      <h3>{{ stages[issue.status] }} → {{ stages[target] }}</h3>
      <p v-if="target === 'accepting_ads'">
        {{ t("issues.the_issue_will_be_available_for") }}
      </p>
      <p v-if="target === 'layout_in_progress'">
        {{ t("issues.the_issue_will_move_to_layout") }}
      </p>
      <p v-if="target === 'proofing'">
        {{ t("issues.mark_the_issue_as_ready_for") }}
      </p>
      <p v-if="target === 'approved_for_print'">
        {{ t("issues.confirm_that_proofing_is_complete_and") }}
      </p>
      <p v-if="target === 'archived'">
        {{ t("issues.the_issue_will_be_archived_and") }}
      </p>
      <p v-if="target === 'published'">
        {{ t("issues.confirm_the_actual_release_of_the") }}
      </p>
      <p v-if="target === 'exported'">
        {{ t("issues.confirm_the_export_this_only_records") }}
      </p>
      <p v-if="target === 'cancelled'">
        {{ t("issues.cancellation_is_irreversible_the_number_and") }}
      </p>
      <label
        >{{
          target === "cancelled"
            ? t("common.cancellation_reason")
            : t("issues.comment")
        }}<textarea
          v-model.trim="reason"
          maxlength="500"
          :required="target === 'cancelled'"
        ></textarea>
      </label>
    </template>
    <template v-else>
      <label
        >{{ t("issues.release_date")
        }}<input type="date" required v-model="form.date"
      /></label>
      <div class="grid">
        <label
          >{{ t("issues.issue_number")
          }}<input
            type="number"
            min="0"
            max="2147483647"
            required
            v-model.number="form.number"
        /></label>
        <label
          >{{ t("issues.page_count")
          }}<input
            type="number"
            min="1"
            max="1000"
            required
            v-model.number="form.pages"
        /></label>
      </div>
      <p v-if="!issue">
        {{ t("issues.0_next_available_number_after_the") }}
      </p>
      <h3>{{ t("issues.production_deadlines") }}</h3>
      <label v-for="(label, key) in steps" :key="key"
        >{{ label
        }}<input
          type="datetime-local"
          :required="key === 'intake'"
          v-model="form[key]"
          :aria-invalid="problem?.field === key ? 'true' : undefined"
      /></label>
      <p v-if="deadlineMessage" class="deadline-error" role="alert">
        {{ deadlineMessage }}
      </p>
      <p class="field-help">
        {{ t("issues.advertising_intake_closes_first_followed_by") }}
      </p>
      <button type="button" class="chip" @click="applyRule">
        {{ t("issues.calculate_schedule") }}
      </button>
    </template>
  </Modal>
</template>
<style scoped>
.deadline-error {
  color: #a32919;
  margin: 8px 0;
}
input[aria-invalid="true"] {
  border-color: #b83c28;
}
.readiness-notice {
  margin: 16px 0;
  padding: 14px 16px;
  border: 1px solid #e6c889;
  border-radius: 10px;
  background: #fff3dc;
  color: #704b16;
}
.readiness-notice p {
  margin: 6px 0 0;
}
</style>
