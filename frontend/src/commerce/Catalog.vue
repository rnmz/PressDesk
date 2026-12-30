<script setup lang="ts">
import { t } from "../i18n";

import { computed, onMounted, ref, watch } from "vue";
import {
  Plus,
  PanelsTopLeft,
  Search,
  RefreshCw,
  History,
  ChevronRight,
} from "@lucide/vue";
import { can, message } from "../api";
import { planning, dateLabel, today } from "../issues/service";
import {
  commerce,
  useList,
  money,
  type Publication,
  type Block,
} from "./service";
import BlockDialog from "./BlockDialog.vue";
const pubs = ref<Publication[]>([]),
  id = ref(""),
  pub = computed(() => pubs.value.find((p) => p.id === id.value));
const date = ref(""),
  q = ref(""),
  search = ref(""),
  state = ref(""),
  notice = ref(""),
  initError = ref(""),
  initializing = ref(true);
const editing = ref<Block | null>();
const { rows, next, load, busy, error } = useList((cursor) =>
  commerce.blocks(id.value, {
    date: date.value,
    q: q.value,
    cursor,
    state: state.value === "available" ? "" : state.value,
    available: state.value === "available" ? "true" : "",
  }),
);
async function init() {
  initializing.value = true;
  initError.value = "";
  try {
    pubs.value = await planning.publications();
    id.value = (pubs.value.find((p) => p.active) || pubs.value[0])?.id || "";
  } catch (e) {
    initError.value = message(e);
  } finally {
    initializing.value = false;
  }
}
onMounted(init);
watch(id, () => {
  if (pub.value) date.value = today(pub.value.timezone);
  state.value = "";
  q.value = "";
  search.value = "";
  notice.value = "";
});
watch([id, date, state, q], () => {
  if (id.value && date.value) load();
});
function find() {
  notice.value = "";
  if (search.value.trim() === q.value) load();
  else q.value = search.value.trim();
}
function saved(text: string) {
  editing.value = undefined;
  notice.value = text;
  q.value = "";
  search.value = "";
  state.value = "";
  load();
}
const status = (b: Block) => {
  if (!b.active) return t("common.archived_2");
  if (!pub.value?.active) return t("catalog.publication_archived");
  if (date.value < b.start) return t("catalog.before_start");
  if (b.end && date.value > b.end) return t("common.deadline_passed");
  if (!b.tariff) return t("catalog.no_tariff");
  return b.available ? t("catalog.available") : t("catalog.does_not_fit");
};
</script>
<template>
  <article class="commerce">
    <div class="heading">
      <div>
        <h1>{{ t("common.blocks_and_tariffs") }}</h1>
        <p>
          {{ t("catalog.a_block_defines_an_advertising_format") }}
        </p>
      </div>
      <button
        class="primary"
        v-if="can('blocks.manage') && pub?.active"
        @click="editing = null"
      >
        <Plus />{{ t("catalog.add_block") }}
      </button>
    </div>
    <p role="alert" v-if="initError">
      {{ initError }} <button @click="init">{{ t("common.retry") }}</button>
    </p>
    <div v-if="!pub && !initializing && !initError" class="empty sheet">
      <PanelsTopLeft />
      <h2>{{ t("catalog.no_publications") }}</h2>
      <RouterLink
        class="action-link"
        v-if="can('publications.manage')"
        to="/publications"
        >{{ t("common.to_publications") }}</RouterLink
      >
    </div>
    <template v-if="pub">
      <div class="catalog-context filter-panel">
        <label
          >{{ t("common.publication")
          }}<select v-model="id">
            <option v-for="p in pubs" :key="p.id" :value="p.id">
              {{ p.name }}{{ p.active ? "" : t("common.archive") }}
            </option>
          </select></label
        >
        <label
          >{{ t("catalog.price_on_date")
          }}<input
            type="date"
            required
            v-model="date"
            @blur="date ||= today(pub.timezone)"
        /></label>
        <button @click="date = today(pub.timezone)">
          {{ t("common.today") }}
        </button>
        <div>
          <b>{{ pub.currency }} · {{ pub.timezone }}</b
          ><span
            >{{ t("catalog.print_area") }} {{ pub.width - 2 * pub.margin }} ×
            {{ pub.height - 2 * pub.margin }} {{ t("common.mm") }}</span
          >
        </div>
      </div>
      <p class="field-help">
        {{ t("catalog.the_date_only_changes_the_price") }}
      </p>
      <div class="tools">
        <form class="field" @submit.prevent="find">
          <input
            type="search"
            :aria-label="t('catalog.search_blocks')"
            :placeholder="t('catalog.code_name_or_description')"
            v-model="search"
            @search="find"
          /><button><Search />{{ t("common.find") }}</button>
        </form>
        <select :aria-label="t('catalog.availability')" v-model="state">
          <option value="">{{ t("catalog.all_blocks") }}</option>
          <option value="available">
            {{ t("catalog.available_on_date") }}
          </option>
          <option value="active">{{ t("common.active_3") }}</option>
          <option value="inactive">{{ t("common.archive_2") }}</option>
        </select>
        <button class="icon" :aria-label="t('common.refresh')" @click="find">
          <RefreshCw />
        </button>
      </div>
      <p role="status" v-if="notice">{{ notice }}</p>
      <p role="alert" v-if="error">{{ error }}</p>
      <p v-if="busy">{{ t("common.loading") }}</p>
      <div class="empty sheet" v-if="!rows.length && !busy && !error">
        <PanelsTopLeft />
        <h2>
          {{
            q || state
              ? t("catalog.no_matching_blocks")
              : t("catalog.no_blocks_yet")
          }}
        </h2>
        <p v-if="can('blocks.manage') && pub.active">
          {{ t("catalog.add_a_format_and_enter_its") }}
        </p>
      </div>
      <div class="block-list" v-if="date">
        <button
          class="block-card"
          v-for="b in rows"
          :key="b.id"
          @click="editing = b"
        >
          <div class="block-top">
            <strong>{{ b.code }}</strong><em :class="{ off: !b.available }">{{
              status(b)
            }}</em>
          </div>
          <div class="block-body">
            <div
              class="format"
              :style="{ aspectRatio: pub.width + '/' + pub.height }"
            >
              <i
                :style="{
                  width: (b.width / pub.width) * 100 + '%',
                  height: (b.height / pub.height) * 100 + '%',
                  top: (pub.margin / pub.height) * 100 + '%',
                  left: (pub.margin / pub.width) * 100 + '%',
                }"
              />
            </div>
            <div>
              <h2>{{ b.name }}</h2>
              <span>{{ b.width }} × {{ b.height }} {{ t("common.mm") }}</span>
              <p>
                {{ dateLabel(b.start) }} —
                {{ b.end ? dateLabel(b.end) : t("catalog.open_ended") }}
              </p>
            </div>
          </div>
          <div class="block-bottom">
            <div>
              <strong>{{
                b.tariff ? money(b.tariff) : t("catalog.price_not_set")
              }}</strong><span v-if="b.nextTariff"
                >{{ t("catalog.from_2") }}
                {{ dateLabel(b.nextTariff.effective) }} ·
                {{ money(b.nextTariff) }}</span
              >
            </div>
            <History /><ChevronRight />
          </div>
        </button>
      </div>
      <button v-if="next && !busy" @click="load(true)">
        {{ t("common.show_more") }}
      </button>
      <BlockDialog
        v-if="editing !== undefined"
        :block="editing"
        :pub="pub"
        :date="date"
        @close="editing = undefined"
        @saved="saved"
      />
    </template>
  </article>
</template>
