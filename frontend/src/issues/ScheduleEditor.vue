<script setup lang="ts">
import { t } from "../i18n";

import { ref } from "vue";
import { message } from "../api";
import {
  days,
  frequencies,
  planning,
  steps,
  dateLabel,
  type Schedule,
  type Publication,
} from "./service";
import Modal from "../Modal.vue";
const props = defineProps<{
  pub: Publication;
  rule: Schedule;
  manage: boolean;
}>();
const emit = defineEmits<{ close: []; saved: [value: Schedule] }>();
const form = ref<Schedule>(JSON.parse(JSON.stringify(props.rule)));
const dates = ref({ skip: "", extra: "" }),
  busy = ref(false),
  error = ref("");
const exceptions = {
  skip: t("issues.skip_dates"),
  extra: t("issues.additional_issues"),
};
function add(k: keyof typeof exceptions) {
  const date = dates.value[k];
  if (!date) return;
  if (form.value.skip.includes(date) || form.value.extra.includes(date)) {
    error.value = t("issues.this_date_is_already_listed_in");
    return;
  }
  form.value[k].push(date);
  form.value[k].sort();
  dates.value[k] = "";
  error.value = "";
}
async function save() {
  if (form.value.frequency === "weekly" && !form.value.weekdays.length) {
    error.value = t("issues.select_weekdays");
    return;
  }
  for (const key of ["skip", "extra"] as const) {
    if (dates.value[key]) {
      error.value = t("issues.add_the_selected_date_or_clear");
      return;
    }
    if (
      form.value[key].some(
        (d) => d < form.value.start || (form.value.end && d > form.value.end),
      )
    ) {
      error.value = t("issues.exception_dates_must_fall_within_the");
      return;
    }
  }
  busy.value = true;
  try {
    emit("saved", await planning.saveSchedule(props.pub.id, form.value));
  } catch (e) {
    error.value = message(e) + t("issues.check_the_deadline_order");
  } finally {
    busy.value = false;
  }
}
</script>
<template>
  <Modal
    :title="t('issues.release_schedule')"
    :readonly="!manage"
    :busy="busy"
    :error="error"
    @close="emit('close')"
    @save="save"
  >
    <p>{{ pub.name }} · {{ pub.timezone }}</p>
    <label
      >{{ t("issues.frequency")
      }}<select v-model="form.frequency">
        <option v-for="(label, key) in frequencies" :key="key" :value="key">
          {{ label }}
        </option>
      </select></label
    >
    <div v-if="form.frequency === 'weekly'" class="weekpick">
      <label v-for="(d, i) in days" :key="d"
        ><input type="checkbox" v-model="form.weekdays" :value="i + 1" />{{
          d
        }}</label
      >
    </div>
    <label v-if="form.frequency === 'monthly'"
      >{{ t("issues.day_of_month")
      }}<input
        type="number"
        min="1"
        max="31"
        required
        v-model.number="form.day"
      /><span>{{
        t("issues.months_without_that_day_are_skipped")
      }}</span></label
    >
    <div class="grid">
      <label
        >{{ t("issues.start")
        }}<input type="date" required v-model="form.start" /></label
      ><label
        >{{ t("issues.end")
        }}<input type="date" :min="form.start" v-model="form.end"
      /></label>
    </div>
    <h3>{{ t("issues.deadlines") }}</h3>
    <p>
      {{ t("issues.days_before_release_and_local_time") }}
    </p>
    <div v-for="(label, key) in steps" :key="key" class="cutoff">
      <b v-if="key === 'intake'">{{ label }}</b>
      <label v-else class="choice"
        ><input
          type="checkbox"
          :checked="!!form[key]"
          @change="
            form[key] = form[key]
              ? null
              : { days: 0, clock: key === 'proof' ? '15:00' : '10:00' }
          "
        />{{ label }}</label
      >
      <template v-if="form[key]"
        ><input
          type="number"
          :aria-label="label + t('issues.days')"
          min="0"
          max="365"
          required
          v-model.number="form[key]!.days" /><input
          type="time"
          :aria-label="label + t('issues.time')"
          required
          v-model="form[key]!.clock"
      /></template>
    </div>
    <h3>{{ t("issues.exceptions") }}</h3>
    <div v-for="(label, key) in exceptions" :key="key">
      <div class="dateadd">
        <label>{{ label }}<input type="date" v-model="dates[key]" /></label
        ><button type="button" @click="add(key)" :disabled="!dates[key]">
          {{ t("issues.add") }}
        </button>
      </div>
      <button
        class="chip"
        type="button"
        v-for="d in form[key]"
        :key="d"
        @click="form[key] = form[key].filter((x) => x !== d)"
      >
        {{ dateLabel(d) }} ×
      </button>
    </div>
    <p>{{ t("issues.changes_will_not_affect_issues_already") }}</p>
  </Modal>
</template>
