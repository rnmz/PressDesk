<script setup lang="ts">
import { onBeforeRouteUpdate, onBeforeRouteLeave } from "vue-router";
import { requestID } from "../payments/service";
import { locale, t } from "../i18n";

import { ref, computed, nextTick, onMounted, onUnmounted, watch } from "vue";
import { api, call, message, type Schema } from "../api";
import SearchPicker, { type Choice } from "../SearchPicker.vue";
import {
  intakeOpen,
  planning,
  today,
  dateLabel,
  type Issue,
} from "../issues/service";
import { commerce, type Block } from "./service";
import Modal from "../Modal.vue";
import AdFields from "./AdFields.vue";
import AdFilePicker from "./AdFilePicker.vue";
import { uploadAttachment } from "./attachments";
type Draft = {
  adId?: string;
  kind: "paid" | "free";
  headline: string;
  body: string;
  contacts: string;
  category: string;
  freeReason: string;
  notes: string;
  publicationId: string;
  blockId: string;
  issues: string[];
};
function issueCount(count: number) {
  if (locale.value === "en")
    return `${count} ${count === 1 ? t("orders.issue_one") : t("orders.issue_other")}`;
  const form = new Intl.PluralRules("ru").select(count);
  return `${count} ${form === "one" ? t("orders.issue_one") : form === "few" ? t("orders.issue_few") : t("orders.issue_many")}`;
}
const props = defineProps<{
  order?: Schema["OrderCard"];
  protectedAds?: string[];
}>();
const emit = defineEmits<{ close: []; saved: [] }>();
const blocks = ref<Block[]>([]),
  issues = ref<Issue[]>([]);
const customerLabel = ref(""),
  publicationLabel = ref(""),
  issueQuery = ref("");
const issueMonths = new Map<string, string>();
const publicationNames = ref<Record<string, string>>({});
async function findCustomers(q: string, cursor: string) {
  const p = await commerce.customers({ q, state: "active", cursor });
  return {
    items: p.items.map((c) => ({ id: c.id, label: c.name })),
    nextCursor: p.nextCursor,
  };
}
async function findPublications(q: string, cursor: string) {
  const p = await api.list<Schema["Publication"]>(
    "publications",
    q,
    cursor,
    "active",
  );
  return {
    items: p.items.map((c) => ({ id: c.id, label: c.name })),
    nextCursor: p.nextCursor,
  };
}
function choosePublication(c: Choice) {
  publicationLabel.value = c.label;
  publicationNames.value[c.id] = c.label;
}
function chooseCustomer(c: Choice) {
  customerLabel.value = c.label;
}
const now = ref(Date.now());
let timer: number;
onMounted(() => {
  timer = window.setInterval(() => {
    now.value = Date.now();
  }, 1000);
});
onUnmounted(() => window.clearInterval(timer));
const filteredIssues = computed(() => {
  const q = issueQuery.value.trim().toLocaleLowerCase();
  return issues.value.filter(
    (i) =>
      intakeOpen(i, now.value) &&
      (!q ||
        `${i.date} ${dateLabel(i.date)} ${i.prefix}${i.number}`
          .toLocaleLowerCase()
          .includes(q)),
  );
});
function shiftMonth(delta: number) {
  if (!month.value) return;
  const d = new Date(month.value + "-01T00:00:00Z");
  d.setUTCMonth(d.getUTCMonth() + delta);
  month.value = d.toISOString().slice(0, 7);
}
const customerId = ref(""),
  pubId = ref(""),
  blockId = ref(""),
  month = ref(today("UTC").slice(0, 7)),
  notes = ref("");
const version = ref(0);
const ads = ref<Draft[]>([]),
  busy = ref(false),
  loading = ref(true),
  loadingOptions = ref(false),
  error = ref("");
function emptyAd(): Draft {
  return {
    kind: "paid",
    headline: "",
    body: "",
    contacts: "",
    category: "",
    freeReason: "",
    notes: "",
    publicationId: "",
    blockId: "",
    issues: [],
  };
}
const newAd = ref<Draft>(emptyAd());
const newFiles = ref<File[]>([]);
const fileQueues = ref<File[][]>([]);
const savedOrder = ref<{ id: string; adIds: string[] }>();
const builder = ref<HTMLElement>();
const editingContent = ref<number>();
const showBuilder = ref(!props.order?.ads.length);
const hasPendingAd = computed(
  () =>
    placement.value === undefined &&
    (selected.value.length > 0 ||
      newFiles.value.length > 0 ||
      newAd.value.kind === "free" ||
      [
        newAd.value.headline,
        newAd.value.body,
        newAd.value.contacts,
        newAd.value.category,
        newAd.value.freeReason,
        newAd.value.notes,
      ].some((value) => !!value.trim())),
);
const canAdd = computed(
  () =>
    !!block.value &&
    selected.value.length > 0 &&
    !!newAd.value.headline.trim() &&
    (newAd.value.kind !== "free" || !!newAd.value.freeReason.trim()),
);
const block = computed(() => blocks.value.find((b) => b.id === blockId.value));
const selected = ref<string[]>([]);
const placement = ref<number>();
const issueNames = ref<Record<string, string>>({});
const snapshot = () =>
  JSON.stringify([customerId.value, notes.value, ads.value]);
let initial = snapshot();
function unsaved() {
  if (savedOrder.value)
    return fileQueues.value.some((queue) => queue.length > 0);
  return (
    snapshot() !== initial ||
    hasPendingAd.value ||
    placement.value !== undefined ||
    fileQueues.value.some((queue) => queue.length > 0)
  );
}
function allowClose() {
  if (busy.value) return false;
  return (
    !unsaved() ||
    window.confirm(
      t(savedOrder.value ? "orders.pendingUploads" : "orders.discardDraft"),
    )
  );
}
function warn(e: BeforeUnloadEvent) {
  if (unsaved() || busy.value) {
    e.preventDefault();
    e.returnValue = "";
  }
}
onBeforeRouteUpdate((to) => to.params.section === "orders" || allowClose());
onBeforeRouteLeave(allowClose);
onMounted(() => window.addEventListener("beforeunload", warn));
onUnmounted(() => window.removeEventListener("beforeunload", warn));
let hydrating = false;
let optionsVersion = 0;
async function init() {
  try {
    if (props.order) {
      hydrating = true;
      customerId.value = props.order.customerId;
      customerLabel.value = props.order.customer;
      notes.value = props.order.notes;
      version.value = props.order.version;
      ads.value = props.order.ads.map((a) => ({
        adId: a.adId,
        kind: a.kind,
        headline: a.headline,
        body: a.body,
        contacts: a.contacts,
        category: a.category,
        freeReason: a.freeReason,
        notes: a.notes,
        publicationId: a.publicationId,
        blockId: a.blockId,
        issues: a.issues.map((i) => i.id),
      }));
      initial = snapshot();
      fileQueues.value = ads.value.map(() => []);
      for (const ad of props.order.ads)
        for (const issue of ad.issues)
          issueNames.value[issue.id] =
            `${dateLabel(issue.date)} · ${issue.prefix}${issue.number}`;
      pubId.value = props.order.ads[0]?.publicationId || "";
      publicationLabel.value = props.order.ads[0]?.publication || "";
      for (const ad of props.order.ads)
        publicationNames.value[ad.publicationId] = ad.publication;
      const date = props.order.ads[0]?.issues[0]?.date;
      if (date) month.value = date.slice(0, 7);
      await nextTick();
      if (pubId.value) await options();
      hydrating = false;
    } else {
      const p = await findPublications("", "");
      if (p.items.length === 1 && !p.nextCursor) {
        pubId.value = p.items[0].id;
        choosePublication(p.items[0]);
      }
    }
  } catch (e) {
    error.value = message(e);
  } finally {
    loading.value = false;
  }
}
onMounted(init);
async function options() {
  if (!pubId.value || !month.value) return;
  const token = ++optionsVersion,
    publication = pubId.value,
    selectedMonth = month.value;
  try {
    loadingOptions.value = true;
    issues.value = [];
    issueQuery.value = "";
    blocks.value = [];
    const items: Block[] = [];
    let cursor = "";
    do {
      const page = await commerce.blocks(publication, {
        date: selectedMonth + "-01",
        state: "active",
        cursor,
      });
      items.push(...page.items);
      cursor = page.nextCursor;
    } while (cursor && token === optionsVersion);
    if (token !== optionsVersion) return;
    blocks.value = items;
    if (!items.some((b) => b.id === blockId.value)) blockId.value = "";
    await loadIssues(publication, selectedMonth, token);
  } catch (e) {
    if (token === optionsVersion) error.value = message(e);
  } finally {
    if (token === optionsVersion) loadingOptions.value = false;
  }
}
async function loadIssues(
  publication: string,
  selectedMonth: string,
  token: number,
) {
  const from = selectedMonth + "-01",
    d = new Date(from + "T00:00:00Z");
  d.setUTCMonth(d.getUTCMonth() + 1, 0);
  try {
    const result = await planning.month(
      publication,
      from,
      d.toISOString().slice(0, 10),
    );
    if (token !== optionsVersion) return;
    issues.value = result.items;
    for (const i of issues.value) issueMonths.set(i.id, i.date.slice(0, 7));
    for (const i of issues.value)
      issueNames.value[i.id] = `${dateLabel(i.date)} · ${i.prefix}${i.number}`;
  } catch (e) {
    if (token === optionsVersion) error.value = message(e);
  }
}
watch(pubId, () => {
  if (!hydrating) {
    selected.value = [];
    issues.value = [];
    blocks.value = [];
    if (!pubId.value) {
      ++optionsVersion;
      loadingOptions.value = false;
      blockId.value = "";
    }
    void options();
  }
});
watch(month, () => {
  if (!hydrating && pubId.value) {
    if (month.value) void options();
    else {
      ++optionsVersion;
      loadingOptions.value = false;
      issues.value = [];
    }
  }
});
async function editPlacement(index: number) {
  const ad = ads.value[index];
  if (!ad) return;
  placement.value = index;
  showBuilder.value = true;
  editingContent.value = undefined;
  hydrating = true;
  pubId.value = ad.publicationId;
  publicationLabel.value = publicationNames.value[ad.publicationId] || "";
  const first = ad.issues[0];
  const original = props.order?.ads
    .flatMap((a) => a.issues)
    .find((i) => i.id === first);
  month.value =
    original?.date.slice(0, 7) || issueMonths.get(first) || month.value;
  await nextTick();
  await options();
  blockId.value = ad.blockId;
  await nextTick();
  selected.value = [...ad.issues];
  hydrating = false;
  builder.value?.scrollIntoView({ block: "start", behavior: "smooth" });
}
function removeAd(index: number) {
  ads.value.splice(index, 1);
  fileQueues.value.splice(index, 1);
  const editing = editingContent.value;
  if (editing === index) editingContent.value = undefined;
  else if (editing !== undefined && editing > index)
    editingContent.value = editing - 1;
}
function cancelPlacement() {
  placement.value = undefined;
  selected.value = [];
  showBuilder.value = false;
}
function add() {
  if (!block.value || !selected.value.length) {
    error.value = t("orders.select_a_block_and_at_least");
    return;
  }
  if (placement.value !== undefined) {
    const ad = ads.value[placement.value];
    if (ad) {
      ad.publicationId = pubId.value;
      ad.blockId = blockId.value;
      ad.issues = [...selected.value];
    }
    placement.value = undefined;
  } else {
    if (!canAdd.value) return;
    ads.value.push({
      ...newAd.value,
      publicationId: pubId.value,
      blockId: blockId.value,
      issues: [...selected.value],
    });
    fileQueues.value.push([...newFiles.value]);
    newFiles.value = [];
    newAd.value = emptyAd();
  }
  selected.value = [];
  showBuilder.value = false;
  error.value = "";
}
const createRequest = requestID();
async function save() {
  if (
    busy.value ||
    loading.value ||
    hasPendingAd.value ||
    editingContent.value !== undefined
  )
    return;
  if (savedOrder.value) {
    await sendFiles();
    return;
  }
  if (placement.value !== undefined) {
    error.value = t("orders.apply_or_cancel_placement_changes");
    return;
  }
  if (!customerId.value || !ads.value.length) {
    error.value = t("orders.select_a_customer_and_add_an");
    return;
  }
  const invalid = ads.value.findIndex((a) => !a.headline.trim());
  if (invalid >= 0) {
    editingContent.value = invalid;
    error.value = t("orders.enter_a_title_for_every_advertisement");
    return;
  }
  if (ads.value.some((a) => a.kind === "free" && !a.freeReason.trim())) {
    error.value = t("orders.provide_a_reason_for_the_free");
    return;
  }
  busy.value = true;
  try {
    const result = await call<Schema["SavedOrder"]>(
      props.order ? "orders/" + props.order.id : "orders",
      {
        requestId: props.order ? undefined : createRequest,
        version: props.order ? version.value : 0,
        customerId: customerId.value,
        notes: notes.value,
        ads: ads.value,
      },
      props.order ? "PUT" : "POST",
    );
    savedOrder.value = { id: result.id, adIds: result.inputAdIds };
    await sendFiles();
  } catch (e) {
    error.value = message(e);
  } finally {
    busy.value = false;
  }
}
async function sendFiles() {
  if (!savedOrder.value) return;
  busy.value = true;
  error.value = "";
  try {
    if (savedOrder.value.adIds.length !== ads.value.length)
      throw Error(t("orders.could_not_identify_the_saved_advertisements"));
    for (let i = 0; i < fileQueues.value.length; i++) {
      const queue = fileQueues.value[i];
      while (queue.length) {
        await uploadAttachment(
          savedOrder.value.id,
          savedOrder.value.adIds[i],
          queue[0],
        );
        queue.shift();
      }
    }
    emit("saved");
  } catch (e) {
    error.value = message(e);
  } finally {
    busy.value = false;
  }
}
function closeEditor() {
  if (!allowClose()) return;
  if (savedOrder.value) emit("saved");
  else emit("close");
}
</script>
<template>
  <Modal
    wide
    :title="
      savedOrder
        ? t('orders.uploading_attachments')
        : props.order
          ? t('orders.edit_draft')
          : t('orders.new_order')
    "
    :busy="busy || loading"
    :submit-disabled="
      !savedOrder &&
      (!customerId ||
        !ads.length ||
        placement !== undefined ||
        hasPendingAd ||
        editingContent !== undefined)
    "
    :error="error"
    :submit-label="
      savedOrder
        ? t('orders.retry_upload')
        : props.order
          ? t('orders.save_draft')
          : t('orders.create_order')
    "
    @close="closeEditor"
    @save="save"
  >
    <template v-if="savedOrder">
      <p role="status">
        {{ t("orders.the_draft_is_saved_retry_the") }}
      </p>
      <template v-for="(queue, i) in fileQueues" :key="i">
        <div v-if="queue.length">
          <strong>{{ ads[i].headline }}</strong>
          <ul>
            <li v-for="(file, j) in queue" :key="j">{{ file.name }}</li>
          </ul>
        </div>
      </template>
    </template>
    <template v-else>
      <SearchPicker
        v-model="customerId"
        :fixed="!!props.order"
        :selected-label="customerLabel"
        :label="t('orders.customer')"
        :placeholder="t('orders.name_phone_or_email')"
        :load="findCustomers"
        @select="chooseCustomer"
      />
      <button
        v-if="!showBuilder && editingContent === undefined"
        type="button"
        @click="showBuilder = true"
      >
        {{
          ads.length
            ? t("orders.add_another_advertisement")
            : t("orders.add_advertisement")
        }}
      </button>
      <section
        v-if="showBuilder && editingContent === undefined"
        ref="builder"
        class="ad-builder"
      >
        <h3>
          {{
            placement === undefined
              ? t("orders.add_an_advertisement_to_the_order")
              : t("orders.change_placements")
          }}
        </h3>
        <p class="field-help">
          {{ t("orders.choose_a_publication_format_and_issues") }}
        </p>
        <SearchPicker
          v-model="pubId"
          :selected-label="publicationLabel"
          :label="t('common.publication')"
          :placeholder="t('orders.publication_name')"
          :load="findPublications"
          @select="choosePublication"
        />
        <template v-if="pubId">
          <div class="month-controls">
            <button
              type="button"
              @click="shiftMonth(-1)"
              :aria-label="t('common.previous_month')"
            >
              ‹
            </button>
            <label
              >{{ t("orders.issue_month")
              }}<input type="month" v-model="month" required
            /></label>
            <button
              type="button"
              @click="shiftMonth(1)"
              :aria-label="t('common.next_month')"
            >
              ›
            </button>
          </div>
          <label
            >{{ t("orders.advertising_block")
            }}<select
              v-model="blockId"
              :aria-label="t('orders.advertising_block')"
            >
              <option value="">{{ t("orders.select_a_block_format") }}</option>
              <option v-for="b in blocks" :key="b.id" :value="b.id">
                {{ b.code }} · {{ b.name }} · {{ b.width }}×{{ b.height }}
                {{ t("common.mm") }}
              </option>
            </select></label
          >
          <p v-if="!loadingOptions && !blocks.length">
            {{ t("orders.this_publication_has_no_active_advertising") }}
          </p>
          <p>
            {{ t("orders.the_tariff_on_each_selected_issue") }}
          </p>
          <label
            >{{ t("orders.search_issues_in_this_month")
            }}<input
              type="search"
              v-model="issueQuery"
              @keydown.enter.prevent
              :placeholder="t('orders.date_or_issue_number')"
          /></label>
          <p v-if="loadingOptions" role="status">{{ t("common.loading") }}</p>
          <div
            v-else
            class="issue-select"
            :aria-label="t('orders.available_issues')"
          >
            <label v-for="i in filteredIssues" :key="i.id" class="choice"
              ><input type="checkbox" v-model="selected" :value="i.id" />{{
                dateLabel(i.date)
              }}
              · {{ i.prefix }}{{ i.number }}</label
            >
          </div>
          <p class="hint">
            {{ t("orders.only_issues_with_open_intake_and") }}
          </p>
          <p v-if="!loadingOptions && !filteredIssues.length">
            {{ t("orders.no_available_issues_in_this_month") }}
          </p>
          <p>
            {{ t("orders.you_can_select_issues_across_months") }}
          </p>
          <div v-if="selected.length" class="selected-issues">
            <strong
              >{{ t("orders.selected_issues") }} · {{ selected.length }}</strong
            >
            <div class="issue-select">
              <button
                v-for="id in selected"
                :key="id"
                type="button"
                @click="selected = selected.filter((x) => x !== id)"
              >
                {{ issueNames[id] || t("orders.issue") }} ×
              </button>
            </div>
          </div>
          <template v-if="placement === undefined">
            <h4>{{ t("orders.advertisement_content") }}</h4>
            <AdFields v-model="newAd" />
            <AdFilePicker v-model="newFiles" />
            <p class="field-help">
              {{ t("orders.files_will_upload_after_the_draft") }}
            </p>
          </template>
          <button
            type="button"
            @click="add"
            :disabled="
              loadingOptions ||
              !selected.length ||
              !blockId ||
              (placement === undefined && !canAdd)
            "
          >
            {{
              placement === undefined
                ? t("orders.add_advertisement")
                : t("orders.apply_placements")
            }}
            · {{ issueCount(selected.length) }}
          </button>
          <button
            v-if="hasPendingAd && placement === undefined"
            type="button"
            @click="
              newAd = emptyAd();
              newFiles = [];
              selected = [];
            "
          >
            {{ t("orders.clear_new_advertisement") }}
          </button>
          <button
            v-if="placement !== undefined"
            type="button"
            @click="cancelPlacement"
          >
            {{ t("common.cancel") }}
          </button>
        </template>
      </section>
      <p v-if="ads.length && hasPendingAd" class="field-help" role="status">
        {{ t("orders.add_the_new_advertisement_to_the") }}
      </p>
      <h3 v-if="ads.length">
        {{ t("orders.advertisements_in_this_order") }} · {{ ads.length }}
      </h3>
      <section v-for="(ad, index) in ads" :key="index" class="ad-builder">
        <div class="heading">
          <h3>
            {{ ad.headline }} ·
            {{ ad.kind === "paid" ? t("orders.paid") : t("orders.free") }} ·
            {{ issueCount(ad.issues.length) }}
          </h3>
          <button
            type="button"
            :disabled="hasPendingAd || placement !== undefined"
            @click="editPlacement(index)"
          >
            {{ t("orders.edit_placements") }}
          </button>
          <button
            v-if="placement === undefined"
            type="button"
            :disabled="!!ad.adId && !!props.protectedAds?.includes(ad.adId)"
            @click="removeAd(index)"
          >
            {{ t("orders.remove") }}
          </button>
        </div>
        <p class="field-help">
          {{
            ad.issues
              .map((id) => issueNames[id] || t("orders.issue"))
              .join(" · ")
          }}
        </p>
        <button
          type="button"
          @click="editingContent = editingContent === index ? undefined : index"
        >
          {{
            editingContent === index
              ? t("common.done")
              : t("orders.edit_advertisement")
          }}
        </button>
        <template v-if="editingContent === index">
          <AdFields v-model="ads[index]" />
          <AdFilePicker v-model="fileQueues[index]" />
        </template>
      </section>
      <label
        >{{ t("orders.order_notes")
        }}<textarea rows="2" maxlength="4000" v-model="notes" />
      </label>
      <p>
        {{ t("orders.the_total_will_be_calculated_when") }}
      </p>
    </template>
  </Modal>
</template>
<style scoped>
.month-controls {
  display: flex;
  align-items: flex-end;
  gap: 8px;
  margin: 14px 0;
}
.month-controls label {
  flex: 1;
  margin: 0;
}
.selected-issues {
  padding: 12px;
  border: 1px solid var(--line);
  border-radius: 10px;
  margin: 12px 0;
  background: white;
}
</style>
