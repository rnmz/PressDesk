<script setup lang="ts">
import { t } from "../i18n";

import { computed, ref, watch } from "vue";
import { message } from "../api";
import {
  planning,
  stages,
  steps,
  stamp,
  wall,
  dateLabel,
  type Issue,
} from "./service";
const props = defineProps<{
  publication: string;
  from: string;
  to: string;
  status: string;
  now: number;
  revision: number;
}>();
defineEmits<{ open: [issue: Issue] }>();
const rows = ref<Issue[]>([]),
  busy = ref(false),
  error = ref(""),
  pending = ref(false);
let sequence = 0;
async function load() {
  const token = ++sequence;
  busy.value = true;
  error.value = "";
  try {
    const result = await planning.deadlines(
      props.publication,
      props.from,
      props.to,
    );
    if (token === sequence) rows.value = result;
  } catch (e) {
    if (token === sequence) error.value = message(e);
  } finally {
    if (token === sequence) busy.value = false;
  }
}
watch(() => [props.publication, props.from, props.to, props.revision], load, {
  immediate: true,
});
const agenda = computed(() => {
  const events = [];
  for (const issue of rows.value) {
    if (props.status && props.status !== issue.status) continue;
    for (const key of ["intake", "layout", "proof"] as const) {
      const time = issue[key];
      if (!time) continue;
      const date = wall(time, issue.timezone).slice(0, 10);
      if (date < props.from || date > props.to) continue;
      const open =
        issue.status === "planned" ||
        issue.status === "accepting_ads" ||
        (key !== "intake" && issue.status === "layout_in_progress") ||
        (key === "proof" && issue.status === "proofing");
      if (pending.value && !open) continue;
      events.push({
        issue,
        time,
        key,
        open,
        late: open && Date.parse(time) < props.now,
      });
    }
  }
  return events.sort((a, b) => Date.parse(a.time) - Date.parse(b.time));
});
</script>
<template>
  <label class="choice"
    ><input type="checkbox" v-model="pending" />{{
      t("issues.unfinished_stages_only")
    }}</label
  >
  <p v-if="error" role="alert">
    {{ error }} <button @click="load">{{ t("common.retry") }}</button>
  </p>
  <p v-else-if="busy">{{ t("issues.loading_deadlines") }}</p>
  <div v-else class="sheet">
    <p v-if="!agenda.length" class="noissues">
      {{ t("issues.no_deadlines_in_the_selected_month") }}
    </p>
    <button
      v-for="e in agenda"
      :key="e.issue.id + e.key"
      class="line"
      @click="$emit('open', e.issue)"
    >
      <div :class="{ late: e.late }">
        <b>{{ stamp(e.time, e.issue.timezone) }}</b><span
          >{{ steps[e.key] }}
          {{ e.late ? t("issues.deadline_passed") : "" }}</span
        >
      </div>
      <div>
        {{ e.issue.prefix }}{{ e.issue.number }} · {{ dateLabel(e.issue.date)
        }}<span>{{ e.issue.timezone }}</span>
      </div>
      <em :class="e.issue.status">{{ stages[e.issue.status] }}</em>
    </button>
  </div>
</template>
