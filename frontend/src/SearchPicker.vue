<script setup lang="ts">
import { ref, watch, onMounted, onBeforeUnmount } from "vue";
import { t } from "./i18n";
import { message } from "./api";
export type Choice = {
  id: string;
  label: string;
  description?: string;
  capacity?: string | null;
};
const props = defineProps<{
  modelValue: string;
  selectedLabel?: string;
  fixed?: boolean;
  label: string;
  placeholder: string;
  load: (
    query: string,
    cursor: string,
  ) => Promise<{ items: Choice[]; nextCursor: string }>;
}>();
const emit = defineEmits<{ "update:modelValue": [string]; select: [Choice] }>();
const query = ref(""),
  items = ref<Choice[]>([]),
  next = ref(""),
  busy = ref(false),
  error = ref("");
let sequence = 0;
let timer: ReturnType<typeof setTimeout> | undefined;
async function find(more = false) {
  const token = ++sequence;
  busy.value = true;
  error.value = "";
  if (!more) {
    items.value = [];
    next.value = "";
  }
  try {
    const result = await props.load(query.value.trim(), more ? next.value : "");
    if (token !== sequence) return;
    items.value = more ? [...items.value, ...result.items] : result.items;
    next.value = result.nextCursor;
  } catch (e) {
    if (token === sequence) error.value = message(e);
  } finally {
    if (token === sequence) busy.value = false;
  }
}
watch(query, () => {
  clearTimeout(timer);
  ++sequence;
  items.value = [];
  next.value = "";
  error.value = "";
  busy.value = true;
  timer = setTimeout(() => void find(), 250);
});
function choose(item: Choice) {
  clearTimeout(timer);
  ++sequence;
  busy.value = false;
  emit("update:modelValue", item.id);
  emit("select", item);
}
function change() {
  emit("update:modelValue", "");
  if (query.value) query.value = "";
  else void find();
}
onMounted(() => {
  if (!props.modelValue) void find();
});
onBeforeUnmount(() => {
  clearTimeout(timer);
  ++sequence;
});
</script>
<template>
  <section
    class="search-picker"
    :class="{ 'is-selected': modelValue }"
    :aria-label="label"
  >
    <h3>{{ label }}</h3>
    <div v-if="modelValue" class="picker-selected">
      <strong>{{ selectedLabel || t("common.selected") }}</strong>
      <button v-if="!fixed" type="button" @click="change">
        {{ t("common.edit") }}
      </button>
    </div>
    <template v-else>
      <label
        >{{ t("common.search")
        }}<input
          v-model="query"
          type="search"
          :placeholder="placeholder"
          @keydown.enter.prevent="find()"
      /></label>
      <p v-if="busy" role="status">{{ t("common.loading") }}</p>
      <p v-else-if="error" role="alert">
        {{ error }}
        <button type="button" @click="find()">{{ t("common.retry") }}</button>
      </p>
      <p v-else-if="!items.length">{{ t("common.no_results_found") }}</p>
      <ul v-if="items.length" class="picker-results">
        <li v-for="item in items" :key="item.id">
          <button type="button" @click="choose(item)">
            <strong>{{ item.label }}</strong><small v-if="item.description">{{
              item.description
            }}</small>
          </button>
        </li>
      </ul>
      <button v-if="next" type="button" :disabled="busy" @click="find(true)">
        {{ t("common.show_more") }}
      </button>
    </template>
  </section>
</template>
<style scoped>
.search-picker {
  border: 1px solid var(--line);
  border-radius: 12px;
  padding: 14px;
  margin: 14px 0;
  background: #f7faf8;
}
.search-picker h3 {
  margin: 0 0 8px;
}
.search-picker.is-selected {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}
.search-picker.is-selected h3 {
  margin: 0;
}
.search-picker.is-selected .picker-selected {
  flex: 1;
}
.search-picker label {
  margin: 8px 0;
}
.picker-selected {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  overflow-wrap: anywhere;
}
.picker-results {
  list-style: none;
  padding: 0;
  margin: 8px 0;
  max-height: 210px;
  overflow: auto;
}
.picker-results button {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 3px;
  width: 100%;
  text-align: left;
  margin-bottom: 4px;
  overflow-wrap: anywhere;
}
.picker-results small {
  color: var(--muted);
  font-weight: 400;
}
@media (max-width: 550px) {
  .search-picker.is-selected {
    flex-wrap: wrap;
  }
  .search-picker.is-selected .picker-selected {
    flex-basis: 100%;
  }
}
</style>
