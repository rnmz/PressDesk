<script setup lang="ts">
import { t } from "../i18n";

import { ref, computed, onMounted } from "vue";
import Modal from "../Modal.vue";
import { can, message, type Schema } from "../api";
import { today, dateLabel, stamp } from "../issues/service";
import {
  commerce,
  useList,
  money,
  type Block,
  type Publication,
  type Price,
} from "./service";
const props = defineProps<{
  block: Block | null;
  pub: Publication;
  date: string;
}>();
const emit = defineEmits<{ close: []; saved: [text: string] }>();
const { block, pub } = props;
const mode = ref<"card" | "edit" | "price">(block ? "card" : "edit");
const current = today(pub.timezone);
const start = props.date > current ? props.date : current;
const form = ref<Schema["BlockInput"]>({
  version: block?.version || 0,
  code: block?.code || "",
  name: block?.name || "",
  width: block?.width || Math.min(80, pub.width - pub.margin * 2),
  height: block?.height || Math.min(60, pub.height - pub.margin * 2),
  description: block?.description || "",
  start: block?.start || start,
  end: block?.end || "",
  active: block?.active ?? true,
});
const withPrice = ref(!!can("tariffs.manage"));
const pricing = computed(
  () =>
    mode.value === "price" || (!block && withPrice.value && form.value.active),
);
const earliest = computed(() =>
  form.value.start > current ? form.value.start : current,
);
const price = ref<Price>({
  currency: pub.currency,
  effective: earliest.value > start ? earliest.value : start,
  amount: "",
  reason: block ? "" : t("catalog.initial_tariff"),
});
const busy = ref(false),
  error = ref("");
const {
  rows,
  next,
  load,
  busy: loading,
  error: loadError,
} = useList((cursor) => commerce.history(pub.id, block!.id, cursor));
onMounted(() => {
  if (block) load();
});
function setPrice() {
  price.value.effective =
    block?.end && price.value.effective > block.end
      ? earliest.value
      : price.value.effective;
  mode.value = "price";
}
const correction = computed(() =>
  rows.value.some(
    (t) => t.effective === price.value.effective && t.currency === pub.currency,
  ),
);
async function save() {
  if (mode.value === "card") return;
  busy.value = true;
  error.value = "";
  try {
    const clean = {
      ...price.value,
      amount: price.value.amount.trim().replace(",", "."),
    };
    if (mode.value === "price" && block) {
      const tariff = await commerce.price(pub.id, block.id, {
        ...clean,
        version: block.version,
      });
      emit(
        "saved",
        block.code +
          " · " +
          money(tariff) +
          t("catalog.from") +
          dateLabel(tariff.effective),
      );
      return;
    }
    const result = await commerce.saveBlock(pub.id, block?.id || "", {
      ...form.value,
      initial: pricing.value ? clean : undefined,
    });
    if (result.id)
      emit(
        "saved",
        form.value.name +
          (form.value.active ? t("catalog.block_saved") : t("common.archived")),
      );
  } catch (e) {
    error.value = message(e);
  } finally {
    busy.value = false;
  }
}
</script>
<template>
  <Modal
    :title="
      mode === 'card'
        ? block!.name
        : mode === 'price'
          ? t('catalog.new_tariff')
          : block
            ? t('catalog.block_settings')
            : t('catalog.new_block')
    "
    :busy="busy"
    :error="error"
    :readonly="mode === 'card'"
    interactive
    @close="emit('close')"
    @save="save"
  >
    <p>{{ pub.name }} · {{ pub.timezone }}</p>
    <template v-if="mode === 'card' && block">
      <div class="rate-head">
        <b
          >{{ block.code }} · {{ block.width }} × {{ block.height }}
          {{ t("common.mm") }}</b
        ><span>{{
          block.active ? t("common.active") : t("common.archived_2")
        }}</span>
      </div>
      <p>{{ block.description }}</p>
      <p>
        {{ t("catalog.booking_period_from") }} {{ dateLabel(block.start)
        }}{{
          block.end
            ? t("catalog.to") + dateLabel(block.end)
            : t("catalog.no_limit")
        }}
      </p>
      <div class="price-summary">
        <span>{{ t("catalog.price_on") }} {{ dateLabel(date) }}</span>
        <h2>
          {{ block.tariff ? money(block.tariff) : t("catalog.no_tariff_2") }}
        </h2>
        <p v-if="!block.available">
          {{ t("catalog.the_block_is_unavailable_on_this") }}
        </p>
        <p v-if="block.nextTariff">
          {{ t("catalog.next_price_from") }}
          {{ dateLabel(block.nextTariff.effective) }} ·
          {{ money(block.nextTariff) }}
        </p>
      </div>
      <div class="commands" v-if="pub.active">
        <button
          v-if="can('blocks.manage')"
          type="button"
          @click="mode = 'edit'"
        >
          {{ t("catalog.edit_block") }}
        </button>
        <button
          v-if="
            can('tariffs.manage') &&
            block.active &&
            (!block.end || block.end >= current)
          "
          type="button"
          class="primary"
          @click="setPrice"
        >
          {{ t("catalog.set_tariff") }}
        </button>
      </div>
      <h3>{{ t("catalog.price_history") }}</h3>
      <p v-if="loadError" role="alert">
        {{ loadError }}
        <button type="button" @click="load()">{{ t("common.retry") }}</button>
      </p>
      <p v-else-if="!loading && !rows.length">
        {{ t("catalog.no_tariffs_have_been_assigned_yet") }}
      </p>
      <div v-for="tariff in rows" :key="tariff.id" class="revision">
        <div class="rate-head">
          <b>{{ money(tariff) }}</b><strong
            >{{ t("catalog.from_3") }} {{ dateLabel(tariff.effective)
            }}{{
              tariff.through ? t("catalog.to") + dateLabel(tariff.through) : ""
            }}</strong
          >
        </div>
        <em v-if="block.tariff?.id === tariff.id">{{
          t("catalog.on_selected_date")
        }}</em>
        <em v-else-if="tariff.superseded" class="off">{{
          t("catalog.replaced")
        }}</em>
        <em
          v-else-if="
            tariff.effective > current && tariff.currency === pub.currency
          "
          class="off"
          >{{ t("common.planned") }}</em
        >
        <p>{{ tariff.reason }}</p>
        <span
          >{{ tariff.code }} · {{ tariff.name }} · {{ tariff.width }} ×
          {{ tariff.height }} {{ t("common.mm") }}</span
        >
        <span
          >{{ t("common.editorial") }} {{ tariff.revision }} ·
          {{ tariff.author }} · {{ stamp(tariff.created, pub.timezone) }}</span
        >
      </div>
      <button v-if="next && !loading" type="button" @click="load(true)">
        {{ t("catalog.more_changes") }}
      </button>
    </template>
    <template v-if="mode === 'edit'">
      <p class="field-help">
        {{ t("catalog.a_block_defines_the_advertising_format") }}
      </p>
      <label
        >{{ t("catalog.block_name")
        }}<input required maxlength="120" v-model="form.name"
      /></label>
      <div class="grid">
        <label
          >{{ t("common.block_code")
          }}<input
            required
            maxlength="32"
            placeholder="A-01"
            v-model.trim="form.code"
        /></label>
        <label
          >{{ t("common.status")
          }}<select v-model="form.active">
            <option :value="true">{{ t("common.active") }}</option>
            <option :value="false">{{ t("common.archived_2") }}</option>
          </select></label
        >
      </div>
      <p>
        {{ t("catalog.codes_may_contain_letters_digits_and") }}
      </p>
      <div class="grid">
        <label
          >{{ t("common.width_mm")
          }}<input
            type="number"
            required
            min="1"
            :max="form.active ? pub.width - 2 * pub.margin : 2000"
            v-model.number="form.width"
        /></label>
        <label
          >{{ t("common.height_mm")
          }}<input
            type="number"
            required
            min="1"
            :max="form.active ? pub.height - 2 * pub.margin : 2000"
            v-model.number="form.height"
        /></label>
        <label
          >{{ t("catalog.block_available_from")
          }}<input
            type="date"
            required
            v-model="form.start"
            @change="!block && (price.effective = earliest)"
        /></label>
        <label
          >{{ t("catalog.block_available_until")
          }}<input type="date" :min="form.start" v-model="form.end"
        /></label>
      </div>
      <p class="field-help">
        {{ t("catalog.leave_the_end_date_empty_for") }}
      </p>
      <label
        >{{ t("common.description")
        }}<textarea
          rows="2"
          maxlength="1500"
          v-model="form.description"
        ></textarea>
      </label>
      <label
        class="choice"
        v-if="!block && can('tariffs.manage') && form.active"
        ><input type="checkbox" v-model="withPrice" />{{
          t("catalog.set_initial_tariff")
        }}</label
      >
      <p v-if="!block && !pricing">
        {{ t("catalog.a_block_without_a_tariff_cannot") }}
      </p>
    </template>
    <template v-if="pricing">
      <p v-if="block">
        <b>{{ block.code }} · {{ block.name }}</b> · {{ block.width }} ×
        {{ block.height }} {{ t("common.mm") }}
      </p>
      <div class="grid">
        <label
          >{{ t("catalog.price") }} {{ pub.currency
          }}<input
            required
            inputmode="decimal"
            maxlength="26"
            placeholder="0"
            v-model="price.amount"
        /></label>
        <label
          >{{ t("common.effective_from")
          }}<input
            type="date"
            required
            :min="earliest"
            :max="form.end || undefined"
            v-model="price.effective"
        /></label>
      </div>
      <label
        >{{ t("common.reason")
        }}<textarea
          required
          maxlength="500"
          v-model.trim="price.reason"
          rows="2"
        ></textarea>
      </label>
      <p v-if="correction" role="status">
        {{ t("catalog.a_tariff_already_exists_for_this") }}
      </p>
      <p v-else>
        {{ t("catalog.price_applies_until_the_next_tariff") }}
      </p>
    </template>
  </Modal>
</template>
