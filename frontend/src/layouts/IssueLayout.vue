<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from "vue";
import { onBeforeRouteLeave, onBeforeRouteUpdate, useRoute } from "vue-router";
import { call, can, message, type Schema } from "../api";
import { t } from "../i18n";
import { requestID } from "../payments/service";

type State = Schema["LayoutState"];
type Document = Schema["LayoutDocument"];
type Element = Schema["LayoutElement"];
const route = useRoute();
const issue = String(route.query.issue || "");
const state = ref<State>();
const doc = ref<Document>();
const page = ref(0);
const selected = ref("");
const busy = ref(false);
const error = ref("");
const notice = ref("");
const dirty = computed(
  () =>
    !!doc.value &&
    JSON.stringify(doc.value) !== JSON.stringify(state.value?.document),
);
const undo = ref<Document[]>([]);
const redo = ref<Document[]>([]);
const editable = computed(
  () => !!state.value?.editable && can("issues.manage"),
);
const current = computed(() => doc.value?.pages[page.value]);
const element = computed(() =>
  current.value?.elements.find((e) => e.id === selected.value),
);
const placed = computed(
  () =>
    new Set(
      doc.value?.pages.flatMap((p) =>
        p.elements.filter((e) => e.kind === "ad").map((e) => e.appearanceId),
      ),
    ),
);
const ad = (id?: string) => state.value?.ads.find((a) => a.id === id);
const clone = (d: Document): Document =>
  JSON.parse(JSON.stringify(d)) as Document;
function checkpoint() {
  if (!doc.value) return;
  record(clone(doc.value));
}
function record(snapshot: Document) {
  undo.value.push(snapshot);
  if (undo.value.length > 50) undo.value.shift();
  redo.value = [];
  notice.value = "";
}
function history(back: boolean) {
  if (!doc.value || busy.value) return;
  notice.value = "";
  const from = back ? undo.value : redo.value;
  const to = back ? redo.value : undo.value;
  const next = from.pop();
  if (!next) return;
  to.push(clone(doc.value));
  doc.value = next;
  selected.value = "";
}
async function load() {
  if (!issue) return;
  busy.value = true;
  error.value = "";
  try {
    state.value = await call<State>(
      `issues/${encodeURIComponent(issue)}/layout`,
    );
    doc.value = clone(state.value.document);
    page.value = 0;
    selected.value = "";
    undo.value = [];
    redo.value = [];
  } catch (e) {
    error.value = message(e);
  } finally {
    busy.value = false;
  }
}
onMounted(load);
function warnBeforeUnload(event: BeforeUnloadEvent) {
  if (dirty.value) {
    event.preventDefault();
    event.returnValue = "";
  }
}
onMounted(() => window.addEventListener("beforeunload", warnBeforeUnload));
onUnmounted(() => window.removeEventListener("beforeunload", warnBeforeUnload));
function canLeave() {
  return (
    !dirty.value ||
    window.confirm(t("layout.leave_without_saving_your_changes"))
  );
}
onBeforeRouteLeave(canLeave);
onBeforeRouteUpdate(
  (to) =>
    (to.params.section === "layout" && to.query.issue === issue) || canLeave(),
);
defineExpose({ canLeave });
function add(kind: Element["kind"], adId?: string) {
  if (!editable.value || !doc.value || !current.value) return;
  const d = doc.value;
  const a = ad(adId);
  const width = a?.width || Math.min(80, d.width - 2 * d.margin);
  const height =
    a?.height || (kind === "line" ? 1 : Math.min(30, d.height - 2 * d.margin));
  if (width > d.width || height > d.height) {
    error.value = t("layout.the_block_does_not_fit_on");
    return;
  }
  checkpoint();
  const e: Element = {
    id: requestID(),
    kind,
    x: Math.min(d.margin, d.width - width),
    y: Math.min(d.margin, d.height - height),
    width,
    height,
  };
  if (kind === "text") {
    e.text = t("layout.new_text");
    e.fontSize = 14;
  }
  if (kind === "ad") e.appearanceId = adId;
  current.value.elements.push(e);
  selected.value = e.id;
  error.value = "";
}
function remove() {
  if (!editable.value || !current.value || !element.value) return;
  checkpoint();
  current.value.elements = current.value.elements.filter(
    (e) => e.id !== selected.value,
  );
  selected.value = "";
}
const surface = ref<HTMLElement>();
let drag:
  | {
      changed: boolean;
      pointer: number;
      x: number;
      y: number;
      original: Element;
      resize: boolean;
    }
  | undefined;
function start(event: PointerEvent, e: Element, resize = false) {
  selected.value = e.id;
  if (!editable.value || !surface.value || event.button !== 0) return;
  event.preventDefault();
  drag = {
    changed: false,
    pointer: event.pointerId,
    x: event.clientX,
    y: event.clientY,
    original: { ...e },
    resize,
  };
  surface.value.setPointerCapture(event.pointerId);
}
function move(event: PointerEvent) {
  if (
    !drag ||
    drag.pointer !== event.pointerId ||
    !surface.value ||
    !doc.value ||
    !element.value
  )
    return;
  const box = surface.value.getBoundingClientRect();
  const dx = Math.round(
    ((event.clientX - drag.x) * doc.value.width) / box.width,
  );
  const dy = Math.round(
    ((event.clientY - drag.y) * doc.value.height) / box.height,
  );
  const e = element.value,
    o = drag.original,
    d = doc.value;
  const clamp = (n: number, min: number, max: number) =>
    Math.max(min, Math.min(n, max));
  const next = { ...e };
  if (drag.resize && e.kind !== "ad") {
    next.width = clamp(o.width + dx, 1, d.width - o.x);
    next.height = clamp(o.height + dy, 1, d.height - o.y);
  } else {
    next.x = clamp(o.x + dx, 0, d.width - o.width);
    next.y = clamp(o.y + dy, 0, d.height - o.height);
  }
  if (
    next.x === e.x &&
    next.y === e.y &&
    next.width === e.width &&
    next.height === e.height
  )
    return;
  if (!drag.changed) {
    checkpoint();
    drag.changed = true;
  }
  Object.assign(e, next);
}
let beforeEdit: Document | undefined;
function rememberField() {
  beforeEdit = doc.value && clone(doc.value);
}
function recordField() {
  if (beforeEdit && JSON.stringify(beforeEdit) !== JSON.stringify(doc.value)) {
    record(beforeEdit);
    beforeEdit = undefined;
  }
}
function end() {
  drag = undefined;
}
function style(e: Element) {
  const d = doc.value!;
  return {
    left: (e.x / d.width) * 100 + "%",
    top: (e.y / d.height) * 100 + "%",
    width: (e.width / d.width) * 100 + "%",
    height: (e.height / d.height) * 100 + "%",
    fontSize: (((e.fontSize || 10) * 25.4) / 72 / d.width) * 100 + "cqw",
  };
}
function image(e: Element) {
  return ad(e.appearanceId)?.attachments.find((f) => f.id === e.attachmentId)
    ?.downloadUrl;
}
function label(e: Element) {
  const a = ad(e.appearanceId);
  return e.kind === "ad"
    ? [a?.headline, a?.body, a?.contacts].filter(Boolean).join("\n")
    : e.text;
}
function clampInspector() {
  if (!element.value || !doc.value) return;
  const e = element.value,
    d = doc.value;
  const clamp = (value: number, min: number, max: number) =>
    Number.isFinite(value)
      ? Math.max(min, Math.min(Math.round(value), max))
      : min;
  e.width = clamp(e.width, 1, d.width);
  e.height = clamp(e.height, 1, d.height);
  e.x = clamp(e.x, 0, d.width - e.width);
  e.y = clamp(e.y, 0, d.height - e.height);
}
async function save() {
  if (!state.value || !doc.value) return;
  busy.value = true;
  error.value = "";
  notice.value = "";
  try {
    state.value = await call<State>(
      `issues/${issue}/layout`,
      { version: state.value.version, document: doc.value },
      "PUT",
    );
    doc.value = clone(state.value.document);
    undo.value = [];
    redo.value = [];
    notice.value = t("layout.layout_version_saved");
  } catch (e) {
    error.value = message(e);
  } finally {
    busy.value = false;
  }
}
async function exportPdf() {
  if (!state.value || dirty.value) return;
  busy.value = true;
  error.value = "";
  notice.value = "";
  try {
    await call<Schema["LayoutExport"]>(
      `issues/${issue}/exports`,
      { version: state.value.version },
      "POST",
      100000,
    );
    await load();
    notice.value = t("layout.pdf_created_and_saved");
  } catch (e) {
    error.value = message(e);
  } finally {
    busy.value = false;
  }
}
const problemText: Record<string, string> = {
  NO_LAYOUT: t("layout.save_a_layout_first"),
  EMPTY_PAGE: t("layout.some_pages_are_empty"),
  AD_MISSING: t("layout.some_advertisements_are_not_placed"),
  AD_SIZE: t("layout.an_advertisement_differs_from_its_booked"),
  OVERLAP: t("layout.objects_overlap"),
  AD_UNAVAILABLE: t("layout.the_layout_contains_a_cancelled_advertisement"),
};
function changePage(delta: number) {
  if (!doc.value) return;
  page.value = Math.max(
    0,
    Math.min(doc.value.pages.length - 1, page.value + delta),
  );
  selected.value = "";
}
</script>
<template>
  <article class="layout-workspace">
    <div class="heading">
      <div>
        <h1>{{ t("common.layout_and_pdf") }}</h1>
        <p>
          {{
            state?.issueLabel || t("layout.edit_pages_and_generate_pdf_from")
          }}
        </p>
      </div>
      <RouterLink :to="{ path: '/issues', query: issue ? { issue } : {} }">{{
        t("layout.back_to_issues")
      }}</RouterLink>
    </div>
    <p v-if="!issue">
      {{ t("layout.open_an_issue_in_the_calendar") }}
    </p>
    <p v-if="busy" role="status">{{ t("common.please_wait") }}</p>
    <p v-if="error" role="alert">{{ error }}</p>
    <p v-if="notice" role="status">{{ notice }}</p>
    <template v-if="state && doc && current">
      <div class="layout-toolbar" :inert="busy">
        <button
          type="button"
          :aria-label="t('layout.previous_page')"
          :disabled="page === 0"
          @click="changePage(-1)"
        >
          ‹
        </button>
        <label
          >{{ t("layout.page") }}
          <select v-model.number="page" @change="selected = ''">
            <option v-for="(p, i) in doc.pages" :key="p.number" :value="i">
              {{ p.number }} / {{ doc.pages.length }}
            </option>
          </select>
        </label>
        <button
          type="button"
          :aria-label="t('layout.next_page')"
          :disabled="page === doc.pages.length - 1"
          @click="changePage(1)"
        >
          ›
        </button>
        <span
          >{{ doc.width }} × {{ doc.height }} {{ t("common.mm") }} ·
          {{ t("common.version") }} {{ state.version
          }}{{ dirty ? " *" : "" }}</span
        >
        <button
          v-if="editable"
          type="button"
          :disabled="!undo.length"
          @click="history(true)"
        >
          {{ t("layout.undo") }}
        </button>
        <button
          v-if="editable"
          type="button"
          :disabled="!redo.length"
          @click="history(false)"
        >
          {{ t("layout.redo") }}
        </button>
        <button
          v-if="editable"
          class="primary"
          type="button"
          :disabled="busy || !dirty"
          @click="save"
        >
          {{ t("layout.save_version") }}
        </button>
      </div>
      <div class="layout-grid" :inert="busy">
        <aside class="layout-tools">
          <h3>{{ t("layout.objects") }}</h3>
          <template v-if="editable">
            <button type="button" @click="add('text')">
              {{ t("layout.add_text") }}
            </button>
            <button type="button" @click="add('rectangle')">
              {{ t("layout.add_rectangle") }}
            </button>
            <button type="button" @click="add('line')">
              {{ t("layout.add_line") }}
            </button>
          </template>
          <h3>{{ t("layout.issue_advertisements") }}</h3>
          <p v-if="!state.ads.length">
            {{ t("layout.confirm_the_order_and_mark_the") }}
          </p>
          <button
            v-for="a in state.ads"
            :key="a.id"
            type="button"
            :disabled="!editable || placed.has(a.id)"
            @click="add('ad', a.id)"
          >
            {{ a.headline }} · {{ a.width }} × {{ a.height }}
            {{ t("common.mm") }}
            {{ placed.has(a.id) ? "✓" : "+" }}
          </button>
        </aside>
        <div class="canvas-wrap">
          <div
            ref="surface"
            class="page-surface"
            :style="{ aspectRatio: doc.width + '/' + doc.height }"
            @pointermove="move"
            @pointerup="end"
            @pointercancel="end"
            @pointerdown.self="selected = ''"
          >
            <div
              class="margin-guide"
              :style="{
                inset:
                  (doc.margin / doc.height) * 100 +
                  '% ' +
                  (doc.margin / doc.width) * 100 +
                  '%',
              }"
            ></div>
            <div
              v-for="e in current.elements"
              :key="e.id"
              class="canvas-element"
              :class="[e.kind, { selected: selected === e.id }]"
              :style="style(e)"
              @pointerdown.stop="start($event, e)"
            >
              <img v-if="image(e)" :src="image(e)" alt="" />
              <span v-else>{{ label(e) }}</span>
              <button
                v-if="selected === e.id && editable && e.kind !== 'ad'"
                type="button"
                class="resize-handle"
                :aria-label="t('layout.resize')"
                @pointerdown.stop="start($event, e, true)"
              >
                ↘
              </button>
            </div>
          </div>
        </div>
        <aside class="layout-tools">
          <h3>{{ t("layout.object_properties") }}</h3>
          <p v-if="!element">{{ t("layout.select_an_object_on_the_page") }}</p>
          <fieldset
            v-if="element"
            :disabled="!editable || busy"
            @focusin="rememberField"
            @input="recordField"
            @change="recordField"
          >
            <div class="geometry">
              <label
                v-for="key in ['x', 'y', 'width', 'height'] as const"
                :key="key"
              >
                {{
                  key === "x"
                    ? "X"
                    : key === "y"
                      ? "Y"
                      : key === "width"
                        ? t("common.width_mm")
                        : t("common.height_mm")
                }}
                <input
                  type="number"
                  min="0"
                  v-model.number="element[key]"
                  :disabled="
                    element.kind === 'ad' &&
                    (key === 'width' || key === 'height')
                  "
                  @change="clampInspector"
                />
              </label>
            </div>
            <template v-if="element.kind === 'text'">
              <label
                >{{ t("layout.text")
                }}<textarea v-model="element.text" maxlength="8000" />
              </label>
              <label
                >{{ t("layout.font_size_pt")
                }}<input
                  type="number"
                  min="6"
                  max="96"
                  v-model.number="element.fontSize"
              /></label>
            </template>
            <label v-if="element.kind === 'ad'"
              >{{ t("layout.advertisement_image") }}
              <select v-model="element.attachmentId">
                <option :value="undefined">
                  {{ t("layout.use_text") }}
                </option>
                <option
                  v-for="f in ad(element.appearanceId)?.attachments.filter(
                    (f) => f.contentType.startsWith('image/'),
                  )"
                  :key="f.id"
                  :value="f.id"
                >
                  {{ f.fileName }}
                </option>
              </select>
              <small class="field-help">{{
                t("layout.pdf_attachments_cannot_be_placed_on")
              }}</small>
            </label>
            <button type="button" @click="remove">
              {{ t("layout.delete_object") }}
            </button>
          </fieldset>
          <div class="layers">
            <button
              v-for="e in current.elements"
              :key="e.id"
              type="button"
              :aria-pressed="selected === e.id"
              @click="selected = e.id"
            >
              {{
                e.kind === "ad"
                  ? ad(e.appearanceId)?.headline ||
                    t("layout.advertisement_unavailable")
                  : e.kind === "text"
                    ? e.text?.slice(0, 35)
                    : e.kind === "line"
                      ? t("layout.line")
                      : t("layout.rectangle")
              }}
            </button>
          </div>
        </aside>
      </div>
      <section class="layout-check">
        <h3>{{ t("layout.layout_checks") }}</h3>
        <p v-if="dirty">
          {{ t("layout.save_changes_to_check_the_layout") }}
          {{ t("layout.changing_an_ad_frame_requires_another") }}
        </p>
        <template v-else>
          <p v-if="!state.problems.length">
            {{ t("layout.placement_checks_passed") }}
          </p>
          <ul v-else>
            <li v-for="p in [...new Set(state.problems)]" :key="p">
              {{ problemText[p] || p }}
            </li>
          </ul>
        </template>
        <p>
          {{ t("layout.finish_proofing_placements_and_approve_the") }}
        </p>
        <p v-if="['approved_for_print', 'exported'].includes(state.status)">
          {{ t("layout.saving_a_new_version_returns_the") }}
        </p>
        <button
          v-if="
            can('issues.manage') &&
            ['approved_for_print', 'exported'].includes(state.status)
          "
          class="primary"
          type="button"
          :disabled="busy || dirty || !!state.problems.length"
          @click="exportPdf"
        >
          {{
            state.status === "exported"
              ? t("layout.export_pdf_again")
              : t("layout.create_pdf")
          }}
        </button>
        <h3>{{ t("layout.pdf_exports") }}</h3>
        <p v-if="!state.exports.length">{{ t("layout.no_exports_yet") }}</p>
        <ul>
          <li v-for="f in state.exports" :key="f.id">
            <a :href="f.downloadUrl"
              >PDF · {{ t("common.version") }} {{ f.layoutVersion }}</a
            >
            · SHA-256 {{ f.sha256 }}
          </li>
        </ul>
      </section>
    </template>
  </article>
</template>
<style scoped>
.layout-toolbar {
  display: flex;
  align-items: end;
  flex-wrap: wrap;
  gap: 10px;
  margin: 18px 0;
}
.layout-toolbar label {
  margin: 0;
}
.layout-grid {
  display: grid;
  grid-template-columns: minmax(130px, 190px) minmax(240px, 1fr) minmax(
      160px,
      220px
    );
  gap: 16px;
  align-items: start;
}
.layout-tools,
.layout-check {
  border: 1px solid var(--line);
  background: white;
  padding: 14px;
  border-radius: 12px;
}
.layout-tools {
  color: var(--ink);
  min-width: 0;
  overflow-wrap: anywhere;
}
.layers button[aria-pressed="true"] {
  outline: 2px solid #16836b;
}
.layout-tools button {
  display: block;
  width: 100%;
  margin: 6px 0;
  overflow-wrap: anywhere;
  text-align: left;
}
.layout-tools fieldset {
  border: 0;
  padding: 0;
  min-width: 0;
}
.geometry {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 8px;
}
.geometry input {
  min-width: 0;
  width: 100%;
}
.canvas-wrap {
  background: #e4e9e6;
  border-radius: 12px;
  padding: 16px;
}
.page-surface {
  position: relative;
  width: 100%;
  background: white;
  box-shadow: 0 2px 8px #0002;
  container-type: inline-size;
  touch-action: none;
}
.margin-guide {
  position: absolute;
  border: 1px dashed #9ab4a9;
  pointer-events: none;
}
.canvas-element {
  position: absolute;
  overflow: hidden;
  box-shadow: inset 0 0 0 1px #a9bbb2;
  color: #000;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  line-height: 1.2;
  font-family: Arial, "DejaVu Sans", sans-serif;
  cursor: move;
  user-select: none;
}
.canvas-element.rectangle {
  border: 1px solid black;
}
.canvas-element.line {
  background: black;
}
.canvas-element.selected {
  outline: 2px solid #16836b;
  z-index: 2;
}
.canvas-element img {
  width: 100%;
  height: 100%;
  object-fit: contain;
  pointer-events: none;
}
.resize-handle {
  position: absolute;
  right: 0;
  bottom: 0;
  padding: 0 3px;
  cursor: nwse-resize;
}
.layout-check {
  margin-top: 16px;
  overflow-wrap: anywhere;
}
@media (max-width: 850px) {
  .layout-grid {
    grid-template-columns: 1fr;
  }
}
</style>
