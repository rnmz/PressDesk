<script setup lang="ts">
import { t } from "../i18n";

import { ref, watch } from "vue";
import { message, type Schema } from "../api";
import {
  planning,
  dateLabel,
  today,
  type Schedule,
  type Publication,
} from "./service";
import Modal from "../Modal.vue";
const props = defineProps<{
  pub: Publication;
  rule: Schedule;
  first: string;
  last: string;
}>();
const emit = defineEmits<{ close: []; saved: [result: Schema["Generated"]] }>();
const min = [today(props.pub.timezone), props.rule.start].sort().at(-1)!;
const from = ref(props.first > min ? props.first : min),
  to = ref(props.last < from.value ? from.value : props.last);
const preview = ref<Schema["Generated"]>(),
  busy = ref(false),
  error = ref("");
watch([from, to], () => {
  preview.value = undefined;
  error.value = "";
});
async function run() {
  if (preview.value && !preview.value.dates.length) {
    emit("close");
    return;
  }
  busy.value = true;
  error.value = "";
  try {
    const result = await planning.generate(props.pub.id, {
      version: props.rule.version,
      from: from.value,
      to: to.value,
      preview: !preview.value,
    });
    if (preview.value) emit("saved", result);
    else preview.value = result;
  } catch (e) {
    error.value = message(e);
  } finally {
    busy.value = false;
  }
}
</script>
<template>
  <Modal
    :title="t('audit.action.issues_generate')"
    :submit-label="
      !preview
        ? t('issues.show_dates')
        : preview.dates.length
          ? t('issues.create_issues')
          : t('common.done')
    "
    :busy="busy"
    :error="error"
    @save="run"
    @close="emit('close')"
  >
    <p>{{ pub.name }} {{ t("issues.up_to_366_days_inclusive") }}</p>
    <p class="field-help">
      {{ t("issues.review_the_scheduled_dates_first_existing") }}
    </p>
    <div class="grid">
      <label
        >{{ t("issues.from_date")
        }}<input type="date" required :min="min" v-model="from" /></label
      ><label
        >{{ t("issues.through_date")
        }}<input type="date" required :min="from" v-model="to"
      /></label>
    </div>
    <template v-if="preview"
      ><h3>{{ t("issues.new_issues") }} {{ preview.dates.length }}</h3>
      <p>{{ t("issues.already_occupied_dates") }} {{ preview.skipped }}</p>
      <div class="preview">
        <span class="chip" v-for="d in preview.dates" :key="d">{{
          dateLabel(d)
        }}</span>
      </div></template
    >
  </Modal>
</template>
