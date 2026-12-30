<script setup lang="ts">
import {
  List,
  CalendarDays,
  Undo2,
  Redo2,
  ChevronLeft,
  ChevronRight,
  FileUp,
} from "@lucide/vue";
import { computed, onUpdated, onMounted, onUnmounted, ref, watch } from "vue";
import { onBeforeRouteLeave, onBeforeRouteUpdate, useRoute } from "vue-router";
import { pageProof, call, can, message, type Schema } from "../api";
import { t, languageTag } from "../i18n";
import {
  overlaps as intersects,
  collision,
  freePosition,
  printArea,
  effectivePpi,
} from "./geometry";
import MasterLayer from "./MasterLayer.vue";
import { designs, useFont, indexFor, type Design, type Block } from "./design";
import { requestID } from "../payments/service";

type State = Schema["LayoutState"];
type Document = Schema["LayoutDocument"];
type Element = Schema["LayoutElement"];
const route = useRoute();
const issue = String(route.query.issue || "");
const state = ref<State>();
const doc = ref<Document>();
const versions = ref<Record<number, Design>>({});
const design = computed(() => versions.value[doc.value?.designVersion || 0]);
const { family, failed } = useFont(design);
const grid = ref(true);
async function switchDesign(event: Event) {
  const select = event.target as HTMLSelectElement;
  const version = Number(select.value);
  if (!state.value || !doc.value || busy.value) return;
  busy.value = true;
  error.value = "";
  try {
    if (version && !versions.value[version])
      versions.value[version] = await designs.get(
        state.value.publicationId,
        version,
      );
    if (
      doc.value.pages.some((p) => p.artwork) &&
      !window.confirm(t("design.resetArt"))
    ) {
      select.value = String(doc.value.designVersion || 0);
      return;
    }
    checkpoint();
    doc.value.designVersion = version;
    for (const p of doc.value.pages) delete p.artwork;
  } catch (e) {
    select.value = String(doc.value.designVersion || 0);
    error.value = message(e);
  } finally {
    busy.value = false;
  }
}
function applyStyle(b: Block) {
  const e = element.value;
  if (!e || !editable.value || (e.kind !== "text" && !e.fontSize)) return;
  checkpoint();
  e.fontSize = b.size;
  e.bold = b.bold;
  e.accent = b.accent;
}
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
const placed = computed(() => {
  const map = new Map<string, { index: number; id: string }>();
  doc.value?.pages.forEach((p, index) => {
    for (const e of p.elements)
      if (e.kind === "ad" && e.appearanceId)
        map.set(e.appearanceId, { index, id: e.id });
  });
  return map;
});
const missing = computed(
  () => state.value?.ads.filter((a) => !placed.value.has(a.id)).length ?? 0,
);
const emptyPages = computed(
  () => doc.value?.pages.filter((p) => !p.elements.length && !p.artwork) ?? [],
);
const overlaps = computed(
  () =>
    doc.value?.pages.filter((p) =>
      collision(p.elements.filter((e) => !e.backdrop)),
    ) ?? [],
);
function locate(id: string) {
  const found = placed.value.get(id);
  if (!found) return false;
  page.value = found.index;
  selected.value = found.id;
  return true;
}
function jump(number: number) {
  page.value = number - 1;
  selected.value = "";
}
const ad = (id?: string) => state.value?.ads.find((a) => a.id === id);
const clone = (d: Document): Document => ({
  ...d,
  pages: d.pages.map((p) => ({
    ...p,
    elements: p.elements.map((e) => ({ ...e })),
  })),
});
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
    if (state.value.design)
      versions.value[state.value.design.version] = state.value.design;
    doc.value = clone(state.value.document);
    page.value = 0;
    selected.value = "";
    if (editable.value) await getDraft();
    const target = String(route.query.appearance || "");
    if (target && !locate(target)) {
      if (editable.value && ad(target)) {
        choice.value = target;
        showBooking.value = true;
      } else notice.value = t("layout.notReady");
    }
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
function add(kind: Element["kind"], adId?: string, block?: Block) {
  if (!editable.value || !doc.value || !current.value) return;
  if (adId && placed.value.has(adId)) {
    locate(adId);
    return;
  }
  if (current.value.elements.length >= 200) {
    error.value = t("layout.full");
    return;
  }
  if (current.value.artwork) {
    error.value = t("design.unlock");
    return;
  }
  const d = doc.value;
  const a = ad(adId);
  const width = a?.width || Math.min(80, d.width - 2 * d.margin);
  const height =
    a?.height || (kind === "line" ? 1 : Math.min(30, d.height - 2 * d.margin));
  if (width > d.width || height > d.height) {
    error.value = t("layout.the_block_does_not_fit_on");
    return;
  }
  const spot = freePosition(
    d,
    current.value.elements.filter((e) => !e.backdrop),
    width,
    height,
  );
  if (!spot) {
    error.value = t("layout.full");
    return;
  }
  checkpoint();
  const e: Element = {
    id: requestID(),
    kind,
    ...spot,
    width,
    height,
  };
  if (kind === "text") {
    e.text = block?.text || block?.name || t("layout.new_text");
    e.fontSize = block?.size || 14;
    if (block) {
      e.bold = block.bold;
      e.accent = block.accent;
    }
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
const overflow = ref(false);
function checkOverflow() {
  const node = surface.value?.querySelector<HTMLElement>(
    ".canvas-element.selected .layout-copy",
  );
  overflow.value =
    !!node &&
    (node.scrollHeight > node.clientHeight + 1 ||
      node.scrollWidth > node.clientWidth + 1);
}
onUpdated(checkOverflow);
const observer = new ResizeObserver(checkOverflow);
watch(surface, (node) => {
  observer.disconnect();
  if (node) observer.observe(node);
});
onUnmounted(() => observer.disconnect());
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
const zoom = ref(100),
  guides = ref(true),
  ppiGoal = ref(300);
const dimensions = ref<
  Record<string, { width: number; height: number } | null>
>({});
const sources = computed(() => [
  ...new Set([
    ...(doc.value?.pages.flatMap((p) =>
      p.elements.map(image).filter((v): v is string => !!v),
    ) || []),
    ...(design.value?.masters.map((m) => m.background).filter(Boolean) || []),
  ]),
]);
watch(sources, async (urls, _, stop) => {
  let stopped = false;
  stop(() => {
    stopped = true;
  });
  for (const url of urls) {
    if (stopped) return;
    if (url in dimensions.value) continue;
    const img = new Image();
    img.src = url;
    try {
      await img.decode();
      dimensions.value[url] = {
        width: img.naturalWidth,
        height: img.naturalHeight,
      };
    } catch {
      dimensions.value[url] = null;
    }
  }
});
const warnings = computed(() => {
  const d = doc.value;
  if (!d) return [];
  const out: { page: number; id: string; note: string }[] = [];
  for (const p of d.pages) {
    const bg = design.value?.masters[indexFor(p, d.pages.length)]?.background;
    if (bg) {
      const size = dimensions.value[bg];
      const warn = (note: string) =>
        out.push({
          page: p.number,
          id: "",
          note: t("design.background") + " · " + note,
        });
      if (!size) warn(size === null ? t("print.broken") : t("print.checking"));
      else {
        const w = d.width + 2 * d.bleed,
          h = d.height + 2 * d.bleed;
        const ppi = Math.floor(
          25.4 * Math.min(size.width / w, size.height / h),
        );
        if (ppi < ppiGoal.value) warn(t("print.low") + " · " + ppi + " ppi");
        if (Math.abs(size.width / size.height / (w / h) - 1) > 0.015)
          warn(t("design.ratio"));
      }
    }
  }
  for (const p of d.pages)
    for (const e of p.elements) {
      const warn = (note: string) =>
        out.push({ page: p.number, id: e.id, note });
      if (!e.picture && e.kind !== "ad" && e.kind !== "text") continue;
      const gap = Math.min(
        e.x,
        e.y,
        d.width - e.x - e.width,
        d.height - e.y - e.height,
      );
      if (e.picture || e.attachmentId) {
        const url = image(e),
          size = url ? dimensions.value[url] : null;
        if (!size)
          warn(size === null ? t("print.broken") : t("print.checking"));
        else {
          const ppi = effectivePpi(size, printArea(d, e), !!e.cover);
          if (ppi < ppiGoal.value) warn(t("print.low") + " · " + ppi + " ppi");
        }
        if (!gap && d.bleed && !e.cover) warn(t("print.edge"));
      } else if (gap < d.margin) warn(t("print.safe"));
    }
  return out;
});
function focusWarning(w: { page: number; id: string }) {
  jump(w.page);
  selected.value = w.id;
  surface.value?.scrollIntoView({ block: "center" });
}
function style(e: Element) {
  const d = doc.value!;
  const box = printArea(d, e);
  return {
    fontFamily: family.value || undefined,
    color: design.value
      ? e.accent
        ? design.value.accent
        : design.value.ink
      : "#000",
    textAlign: e.align,
    fontWeight: e.bold ? "bold" : "normal",
    left: (box.x / d.width) * 100 + "%",
    top: (box.y / d.height) * 100 + "%",
    width: (box.width / d.width) * 100 + "%",
    height: (box.height / d.height) * 100 + "%",
    fontSize: (((e.fontSize || 10) * 25.4) / 72 / d.width) * 100 + "cqw",
  };
}
function image(e: Element) {
  return (
    e.picture ||
    ad(e.appearanceId)?.attachments.find((f) => f.id === e.attachmentId)
      ?.downloadUrl
  );
}
function label(e: Element) {
  const a = ad(e.appearanceId);
  return e.kind === "ad" && !e.fontSize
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
  if (writing.value) return;
  if (
    doc.value?.pages.some((p) =>
      p.elements.some(
        (e) =>
          e.kind === "ad" &&
          p.elements.some((b) => b !== e && !b.backdrop && intersects(e, b)),
      ),
    )
  ) {
    error.value = t("desk.collision");
    return;
  }
  if (!fits(doc.value)) {
    error.value = t("pdf.size");
    return;
  }
  if (!state.value || !doc.value) return;
  if (recovery.value?.document && !window.confirm(t("desk.delete"))) return;
  busy.value = true;
  error.value = "";
  notice.value = "";
  try {
    state.value = await call<State>(
      `issues/${issue}/layout`,
      {
        version: state.value.version,
        draftRevision: recovery.value?.revision,
        document: doc.value,
      },
      "PUT",
    );
    if (state.value.design)
      versions.value[state.value.design.version] = state.value.design;
    doc.value = clone(state.value.document);
    undo.value = [];
    redo.value = [];
    clearTimeout(timer);
    autoNote.value = "";
    recovery.value = { base: state.value.version, revision: 0 };
    await getDraft();
    if (revisions.value.length) void revisionsList();
    notice.value = t("layout.layout_version_saved");
  } catch (e) {
    error.value = message(e);
  } finally {
    busy.value = false;
  }
}
async function proof() {
  if (!state.value || busy.value || dirty.value) return;
  const n = page.value + 1,
    version = state.value.version;
  busy.value = true;
  error.value = "";
  notice.value = "";
  try {
    const file = await pageProof(issue, version, n);
    const link = document.createElement("a");
    link.href = URL.createObjectURL(file);
    link.download = "proof-" + issue + "-v" + version + "-p" + n + ".pdf";
    link.click();
    setTimeout(() => URL.revokeObjectURL(link.href), 30000);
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
  MATERIAL_PENDING: t("desk.reserved"),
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
import Modal from "../Modal.vue";
import { extract } from "./extract";
import { picture } from "./design";
const importing = ref(false),
  pdfFile = ref<File>(),
  sourcePage = ref(1),
  flat = ref(false),
  importError = ref("");
const result = ref<Awaited<ReturnType<typeof extract>>>();
function resetImport() {
  result.value = undefined;
  importError.value = "";
}
function choose(event: Event) {
  pdfFile.value = (event.target as HTMLInputElement).files?.[0];
  sourcePage.value = 1;
  resetImport();
}
function fits(value: unknown) {
  return new Blob([JSON.stringify(value)]).size < 32 * 1024 * 1024 - 256;
}
async function applyImport() {
  const d = doc.value,
    p = current.value;
  if (!d || !p || !pdfFile.value || busy.value || !editable.value) return;
  if (result.value) {
    const next = {
      number: p.number,
      master: "none" as const,
      elements: result.value.elements,
    };
    if (!fits({ ...d, pages: d.pages.map((v) => (v === p ? next : v)) })) {
      importError.value = t("pdf.size");
      return;
    }
    checkpoint();
    d.pages[page.value] = next;
    selected.value = next.elements.at(-1)!.id;
    importing.value = false;
    resetImport();
    pdfFile.value = undefined;
    return;
  }
  busy.value = true;
  resetImport();
  try {
    result.value = await extract(
      pdfFile.value,
      sourcePage.value,
      d,
      flat.value,
    );
  } catch (e) {
    importError.value = e instanceof Error ? e.message : t("design.invalid");
  } finally {
    busy.value = false;
  }
}
function bindAd(ev: Event) {
  const a = ad((ev.target as HTMLSelectElement).value),
    e = element.value;
  if (!a || !e || placed.value.has(a.id)) return;
  checkpoint();
  Object.assign(e, {
    kind: "ad",
    appearanceId: a.id,
    width: a.width,
    height: a.height,
    backdrop: false,
  });
  clampInspector();
}
async function replaceImage(ev: Event) {
  const input = ev.target as HTMLInputElement,
    file = input.files?.[0],
    e = element.value;
  if (!file || !e) return;
  busy.value = true;
  error.value = "";
  try {
    const value = await picture(file, 1, false);
    if (element.value !== e) return;
    checkpoint();
    e.picture = value.data;
    delete e.attachmentId;
  } catch {
    error.value = t("design.invalid");
  } finally {
    busy.value = false;
    input.value = "";
  }
}
function copyAd(reset: boolean) {
  const e = element.value;
  if (!e) return;
  checkpoint();
  delete e.picture;
  delete e.text;
  delete e.bold;
  delete e.align;
  delete e.fontSize;
  delete e.attachmentId;
  delete e.cover;
  if (!reset) {
    e.text = label(e);
    e.fontSize = 10;
  }
}
const recovery = ref<Schema["Recovery"]>(),
  autoNote = ref(""),
  revisions = ref<Schema["LayoutRevision"][]>([]);
const layoutPath = "issues/" + issue + "/layout/";
const writing = ref(false);
let timer: number | undefined,
  changed = false,
  closed = false;
async function getDraft() {
  try {
    recovery.value = await call<Schema["Recovery"]>(layoutPath + "draft");
  } catch {
    autoNote.value = t("desk.draftFail");
  }
}
async function revisionsList() {
  try {
    revisions.value = await call<Schema["LayoutRevision"][]>(
      layoutPath + "history",
    );
  } catch (e) {
    error.value = message(e);
  }
}
function schedule() {
  if (
    closed ||
    !editable.value ||
    !state.value ||
    !recovery.value ||
    recovery.value.document
  )
    return;
  clearTimeout(timer);
  changed = true;
  if (dirty.value) autoNote.value = t("desk.waiting");
  timer = window.setTimeout(() => void writeDraft(), 1500);
}
watch(doc, schedule, { deep: true });
onUnmounted(() => {
  closed = true;
  clearTimeout(timer);
});
async function writeDraft(discard = false) {
  if (!state.value || !recovery.value || writing.value || closed) return;
  if (busy.value) {
    schedule();
    return;
  }
  const base = state.value.version;
  const payload: Schema["Recovery"] = {
    base,
    revision: recovery.value.revision,
    document: !discard && dirty.value ? doc.value : undefined,
  };
  if (!payload.document && !discard && !autoNote.value) return;
  writing.value = true;
  changed = false;
  autoNote.value = t("desk.waiting");
  try {
    const saved = await call<Schema["Recovery"]>(
      layoutPath + "draft",
      payload,
      "PUT",
      30000,
    );
    if (state.value.version === base) {
      recovery.value = saved;
      if (discard && dirty.value) changed = true;
      autoNote.value = changed
        ? t("desk.waiting")
        : payload.document
          ? t("desk.draft")
          : "";
    }
  } catch {
    if (state.value.version === base) autoNote.value = t("desk.draftFail");
  } finally {
    writing.value = false;
    if (changed) schedule();
  }
}
async function recover(version?: number) {
  if (!state.value || busy.value || !editable.value) return;
  if (!window.confirm(t("desk.replace"))) return;
  busy.value = true;
  try {
    const next = version
      ? await call<Document>(layoutPath + "history/" + version)
      : recovery.value?.document;
    if (!next) return;
    if (
      next.pages.length !== state.value.document.pages.length ||
      next.width !== state.value.document.width ||
      next.height !== state.value.document.height
    )
      throw Error(t("layout.notReady"));
    if (next.designVersion && !versions.value[next.designVersion])
      versions.value[next.designVersion] = await designs.get(
        state.value.publicationId,
        next.designVersion,
      );
    checkpoint();
    if (recovery.value && !version) {
      delete recovery.value.document;
      autoNote.value = t("desk.draft");
    }
    const restored = clone(next);
    let dropped = 0;
    for (const p of restored.pages) {
      p.elements = p.elements.filter((e) => {
        if (e.kind !== "ad") return true;
        const a = ad(e.appearanceId);
        if (!a || a.width !== e.width || a.height !== e.height) {
          dropped++;
          return false;
        }
        if (
          e.attachmentId &&
          !a.attachments.some((f) => f.id === e.attachmentId)
        ) {
          delete e.attachmentId;
          delete e.cover;
          dropped++;
        }
        return true;
      });
    }
    doc.value = restored;
    if (dropped) notice.value = t("desk.removed") + " " + dropped;
    jump(1);
    error.value = "";
  } catch (e) {
    error.value = e instanceof Error ? e.message : message(e);
  } finally {
    busy.value = false;
  }
}
function discardDraft() {
  if (window.confirm(t("desk.delete"))) void writeDraft(true);
}
const showBooking = ref(false);
const choice = ref("");
const booking = computed(() => ad(choice.value));
function room(p: Document["pages"][number]) {
  const a = booking.value;
  return !!(
    a &&
    doc.value &&
    !p.artwork &&
    placed.value.get(a.id)?.index !== p.number - 1 &&
    p.elements.length < 200 &&
    freePosition(
      doc.value,
      p.elements.filter((e) => !e.backdrop),
      a.width,
      a.height,
    )
  );
}
function reserve(n: number) {
  const a = booking.value,
    p = doc.value?.pages[n - 1];
  if (!a || !p || !room(p)) return;
  const existing = placed.value.get(a.id);
  if (existing) {
    const source = doc.value!.pages[existing.index]!;
    const frame = source.elements.find((e) => e.id === existing.id);
    const spot = freePosition(
      doc.value!,
      p.elements.filter((e) => !e.backdrop),
      a.width,
      a.height,
    );
    if (!frame || !spot) return;
    checkpoint();
    source.elements = source.elements.filter((e) => e !== frame);
    p.elements.push({ ...frame, ...spot });
    jump(n);
    selected.value = frame.id;
  } else {
    jump(n);
    add("ad", a.id);
  }
  choice.value = "";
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
      <div class="action-links">
        <RouterLink
          class="action-link"
          :to="{
            path: '/layout',
            query: { pub: route.query.pub, month: route.query.month },
          }"
          ><List aria-hidden="true" />{{ t("reports.list") }}</RouterLink
        >
        <RouterLink
          class="action-link"
          :to="{ path: '/issues', query: issue ? { issue } : {} }"
          ><CalendarDays aria-hidden="true" />{{
            t("layout.back_to_issues")
          }}</RouterLink
        >
      </div>
    </div>
    <p v-if="!issue">
      {{ t("layout.open_an_issue_in_the_calendar") }}
    </p>
    <p v-if="busy" role="status">{{ t("common.please_wait") }}</p>
    <p v-if="error" role="alert">{{ error }}</p>
    <p v-if="notice" role="status">{{ notice }}</p>
    <template v-if="state && doc && current">
      <Modal
        v-if="importing"
        :title="t('pdf.open')"
        :busy="busy"
        :error="importError"
        :submit-disabled="!pdfFile"
        :submit-label="result ? t('pdf.apply') : t('pdf.parse')"
        @close="
          importing = false;
          resetImport();
          pdfFile = undefined;
        "
        @save="applyImport"
      >
        <label>PDF<input type="file" accept=".pdf" @change="choose" /></label>
        <label
          >{{ t("pdf.source")
          }}<input
            type="number"
            min="1"
            v-model.number="sourcePage"
            @input="resetImport"
        /></label>
        <label
          ><input type="checkbox" v-model="flat" @change="resetImport" />{{
            t("pdf.flat")
          }}</label
        >
        <p>{{ t("pdf.hint") }}</p>
        <template v-if="result">
          <img
            :src="result.preview"
            alt="PDF"
            style="max-height: 24vh; max-width: 100%; object-fit: contain"
          />
          <p>
            PDF {{ sourcePage }} / {{ result.pages }} · {{ t("pdf.text") }}
            {{ result.texts }} · {{ t("pdf.image") }} {{ result.images }}
          </p>
          <strong
            >{{ t("pdf.warn") }} {{ current.number }} · {{ t("pdf.ads") }}
            {{ current.elements.filter((e) => e.kind === "ad").length }}</strong
          >
        </template>
      </Modal>
      <div class="layout-toolbar filter-panel" :inert="busy">
        <button
          v-if="editable"
          type="button"
          @click="
            importing = true;
            sourcePage = 1;
            flat = false;
          "
        >
          <FileUp aria-hidden="true" />{{ t("pdf.open") }}
        </button>

        <div class="page-switch">
          <button
            type="button"
            :aria-label="t('layout.previous_page')"
            :disabled="page === 0"
            @click="changePage(-1)"
          >
            <ChevronLeft aria-hidden="true" />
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
            <ChevronRight aria-hidden="true" />
          </button>
        </div>
        <span class="page-info"
          >{{ doc.width }} × {{ doc.height }} {{ t("common.mm") }} ·
          {{ t("common.version") }} {{ state.version
          }}{{ dirty ? " *" : "" }}</span
        >
        <button
          v-if="editable"
          type="button"
          :aria-label="t('layout.undo')"
          :title="t('layout.undo')"
          :disabled="!undo.length"
          @click="history(true)"
        >
          <Undo2 aria-hidden="true" />
        </button>
        <button
          v-if="editable"
          type="button"
          :aria-label="t('layout.redo')"
          :title="t('layout.redo')"
          :disabled="!redo.length"
          @click="history(false)"
        >
          <Redo2 aria-hidden="true" />
        </button>
        <button
          v-if="editable"
          class="primary"
          type="button"
          :disabled="busy || writing || !dirty"
          @click="save"
        >
          {{ t("layout.save_version") }}
        </button>
      </div>
      <div v-if="editable" class="workbar">
        <details
          @toggle="
            ($event.target as HTMLDetailsElement).open && revisionsList()
          "
        >
          <summary>{{ t("desk.history") }} · {{ state.version }}</summary>
          <div class="version-row" v-for="r in revisions" :key="r.version">
            <span
              >v{{ r.version }} · {{ r.author }} ·
              {{ new Date(r.created).toLocaleString(languageTag()) }}</span
            >
            <button
              :disabled="busy || r.version === state.version"
              @click="recover(r.version)"
            >
              {{ t("desk.revert") }}
            </button>
          </div>
        </details>
        <details
          v-if="state.ads.length"
          :open="showBooking"
          @toggle="showBooking = ($event.target as HTMLDetailsElement).open"
          class="booking"
        >
          <summary>{{ t("desk.book") }} · {{ missing }}</summary>
          <p>{{ t("desk.reserve") }}</p>
          <label
            >{{ t("layout.issue_advertisements") }}
            <select v-model="choice">
              <option value="">—</option>
              <option v-for="a in state.ads" :value="a.id" :key="a.id">
                {{ a.headline }} · {{ a.width }} × {{ a.height }}
                {{ a.pending ? " · " + t("desk.reserved") : "" }}
                {{
                  placed.has(a.id)
                    ? " · " +
                      t("layout.page") +
                      " " +
                      (placed.get(a.id)!.index + 1)
                    : ""
                }}
              </option>
            </select></label
          >
          <p v-if="choice && placed.has(choice)">{{ t("desk.move") }}</p>
          <div class="map">
            <button
              v-for="p in doc.pages"
              :key="p.number"
              :disabled="busy || (!!choice && !room(p))"
              @click="choice ? reserve(p.number) : jump(p.number)"
            >
              <svg
                :viewBox="'0 0 ' + doc.width + ' ' + doc.height"
                :style="{ aspectRatio: doc.width + '/' + doc.height }"
              >
                <rect
                  v-for="e in p.elements.filter((e) => !e.backdrop)"
                  :key="e.id"
                  :x="e.x"
                  :y="e.y"
                  :width="e.width"
                  :height="e.height"
                  :fill="
                    e.kind === 'ad'
                      ? ad(e.appearanceId)?.pending
                        ? '#d28939'
                        : '#106a59'
                      : '#bdcaca'
                  "
                />
              </svg>
              {{ p.number }}
              {{
                choice
                  ? placed.get(choice)?.index === p.number - 1
                    ? t("desk.here")
                    : room(p)
                      ? t("desk.free")
                      : t("desk.taken")
                  : ""
              }}
            </button>
          </div>
        </details>
        <span v-if="autoNote">{{ autoNote }}</span>
        <div v-if="recovery?.document">
          <p v-if="recovery.base !== state.version">{{ t("desk.stale") }}</p>
          <button :disabled="busy" @click="recover()">
            {{ t("desk.restore") }}
          </button>
          <button :disabled="busy" @click="discardDraft">
            {{ t("desk.remove") }}
          </button>
        </div>
      </div>
      <p role="alert" v-if="failed">{{ t("design.invalid") }}</p>
      <div class="print-tools" v-if="state.latestDesign" :inert="busy">
        <label
          >{{ t("design.title") }}
          <select
            :disabled="!editable"
            :value="doc.designVersion || 0"
            @change="switchDesign"
          >
            <option value="0">{{ t("design.plain") }}</option>
            <option v-for="v in state.latestDesign" :key="v" :value="v">
              {{ t("common.version") }} {{ v }}
            </option>
          </select></label
        >
        <label v-if="design"
          >{{ t("design.master")
          }}<select
            :disabled="!editable"
            :value="current.master || 'auto'"
            @change="
              checkpoint();
              delete current.artwork;
              current.master =
                ($event.target as HTMLSelectElement).value === 'auto'
                  ? undefined
                  : (($event.target as HTMLSelectElement)
                      .value as typeof current.master);
            "
          >
            <option
              v-for="key in ['auto', 'first', 'inner', 'last', 'none'] as const"
              :key="key"
              :value="key"
            >
              {{ t(`design.${key}` as const) }}
            </option>
          </select></label
        >
        <label v-if="design"
          ><input type="checkbox" v-model="grid" />{{ t("design.grid") }}</label
        >
        <label
          v-if="
            design?.masters[indexFor(current, doc.pages.length)]?.background &&
            !current.elements.length
          "
          ><input
            type="checkbox"
            :checked="!!current.artwork"
            :disabled="!editable"
            @change="
              checkpoint();
              current.artwork = !current.artwork;
              error = '';
            "
          />{{ t("design.artwork") }}</label
        >
      </div>
      <div class="print-tools">
        <button
          v-if="can('issues.manage')"
          type="button"
          :disabled="
            busy ||
            dirty ||
            !state.version ||
            (!current.elements.length && !current.artwork)
          "
          @click="proof"
        >
          {{ t("print.proof") }} · {{ current.number }}
        </button>
        <label
          >{{ t("print.zoom") }}
          <select v-model.number="zoom">
            <option
              v-for="n in [75, 100, 125, 150, 200, 300]"
              :key="n"
              :value="n"
            >
              {{ n }}%
            </option>
          </select></label
        >
        <label
          ><input type="checkbox" v-model="guides" />
          {{ t("print.guides") }}</label
        >
        <span
          >{{ t("common.bleed_mm") }} · {{ doc.bleed }} · PDF
          {{ doc.width + 2 * doc.bleed }} × {{ doc.height + 2 * doc.bleed }}
          {{ t("common.mm") }}</span
        >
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
          <template v-if="editable && design?.blocks.length"
            ><h3>{{ t("design.insert") }}</h3>
            <button
              v-for="(b, i) in design.blocks"
              :key="i"
              type="button"
              @click="add('text', undefined, b)"
            >
              + {{ b.name }} · {{ b.size }} pt
            </button></template
          >
          <h3>{{ t("layout.issue_advertisements") }}</h3>
          <p v-if="state.ads.length">
            {{ t("layout.missing") }} · {{ missing }} / {{ state.ads.length }}
          </p>
          <RouterLink
            class="action-link"
            v-if="can('orders.read') || can('orders.manage')"
            :to="{
              path: '/orders',
              query: { issueId: issue, label: state.issueLabel },
            }"
            >{{ t("orders.issueScope") }}</RouterLink
          >
          <p v-if="!state.ads.length">
            {{ t("layout.confirm_the_order_and_mark_the") }}
          </p>
          <button
            v-for="a in state.ads"
            :key="a.id"
            type="button"
            :disabled="!editable && !placed.has(a.id)"
            @click="locate(a.id) || add('ad', a.id)"
          >
            {{ a.pending ? t("desk.reserved") + " · " : "" }}{{ a.headline }} ·
            {{ a.width }} × {{ a.height }}
            {{ t("common.mm") }}
            {{
              placed.has(a.id)
                ? "✓ " + t("layout.page") + " " + (placed.get(a.id)!.index + 1)
                : "+"
            }}
          </button>
        </aside>
        <div class="canvas-wrap">
          <div
            class="sheet-outer"
            :style="{
              width: zoom + '%',
              aspectRatio:
                doc.width + 2 * doc.bleed + '/' + (doc.height + 2 * doc.bleed),
            }"
          >
            <div
              ref="surface"
              class="page-surface"
              :class="{ guides }"
              :style="{
                fontFamily: family || 'Arial,sans-serif',
                width: (doc.width / (doc.width + 2 * doc.bleed)) * 100 + '%',
                aspectRatio: doc.width + '/' + doc.height,
              }"
              @pointermove="move"
              @pointerup="end"
              @pointercancel="end"
              @pointerdown.self="selected = ''"
            >
              <MasterLayer
                v-if="design"
                :design="design"
                :index="indexFor(current, doc.pages.length)"
                :artwork="current.artwork"
                :width="doc.width"
                :height="doc.height"
                :margin="doc.margin"
                :bleed="doc.bleed"
                :issue="doc.number || ''"
                :date="doc.date || ''"
                :page="current.number"
                :total="doc.pages.length"
                :guides="guides && grid"
              />
              <div
                v-if="guides"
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
                :class="[
                  e.kind,
                  {
                    selected: selected === e.id,
                    pending: ad(e.appearanceId)?.pending,
                  },
                ]"
                :style="style(e)"
                @pointerdown.stop="start($event, e)"
              >
                <img
                  v-if="image(e)"
                  :src="image(e)"
                  :style="{ objectFit: e.cover ? 'cover' : 'contain' }"
                  alt=""
                />
                <span v-else-if="label(e)" class="layout-copy">{{
                  label(e)
                }}</span>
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
            <p role="alert" v-if="overflow">{{ t("pdf.overflow") }}</p>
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
            <label v-if="design"
              ><input type="checkbox" v-model="element.accent" />
              {{ t("design.accent") }}</label
            >
            <label
              v-if="
                element.kind !== 'ad' &&
                (element.picture || element.kind === 'text') &&
                missing
              "
              >{{ t("pdf.link") }}
              <select class="bind-ad" @change.stop="bindAd" @input.stop>
                <option value="">—</option>
                <option
                  v-for="a in state.ads.filter(
                    (a) =>
                      !placed.has(a.id) &&
                      a.width <= doc!.width &&
                      a.height <= doc!.height,
                  )"
                  :key="a.id"
                  :value="a.id"
                >
                  {{ a.headline }} · {{ a.width }} × {{ a.height }}
                </option>
              </select></label
            >
            <label
              v-if="
                element.kind === 'image' &&
                current.elements[0]?.id === element.id
              "
              ><input type="checkbox" v-model="element.backdrop" />{{
                t("pdf.back")
              }}</label
            >
            <label
              v-if="
                element.kind === 'image' ||
                (element.kind === 'ad' && !element.fontSize)
              "
              >{{ t("pdf.replace")
              }}<input
                type="file"
                accept="image/png,image/jpeg,image/webp"
                @input.stop
                @change.stop="replaceImage"
            /></label>
            <template v-if="element.kind === 'ad'">
              <small>{{ t("pdf.local") }}</small>
              <button
                type="button"
                v-if="element.picture || element.fontSize"
                @click="copyAd(true)"
              >
                {{ t("pdf.reset") }}
              </button>
              <button type="button" v-else @click="copyAd(false)">
                {{ t("pdf.edit") }}
              </button> </template
            ><template v-if="element.kind === 'text' || element.fontSize">
              <label v-if="design?.blocks.length"
                >{{ t("design.apply")
                }}<select
                  @change="
                    applyStyle(
                      design.blocks[
                        Number(($event.target as HTMLSelectElement).value)
                      ],
                    );
                    ($event.target as HTMLSelectElement).selectedIndex = 0;
                  "
                >
                  <option disabled selected>—</option>
                  <option v-for="(b, i) in design.blocks" :key="i" :value="i">
                    {{ b.name }}
                  </option>
                </select></label
              >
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
                  @change="
                    element.fontSize = Math.max(
                      6,
                      Math.min(96, Math.round(element.fontSize || 6)),
                    )
                  "
              /></label>
              <label
                ><input type="checkbox" v-model="element.bold" />
                {{ t("print.bold") }}</label
              >
              <label
                >{{ t("print.align")
                }}<select
                  :value="element.align || 'left'"
                  @change="
                    element.align = ($event.target as HTMLSelectElement)
                      .value as Element['align']
                  "
                >
                  <option
                    v-for="a in ['left', 'center', 'right', 'justify'] as const"
                    :key="a"
                    :value="a"
                  >
                    {{ t(`print.${a}` as const) }}
                  </option>
                </select></label
              >
            </template>
            <label
              v-if="
                element.kind === 'ad' && !element.picture && !element.fontSize
              "
              >{{ t("layout.advertisement_image") }}
              <select
                v-model="element.attachmentId"
                @change="element.cover = false"
              >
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
            <label v-if="element.attachmentId || element.picture"
              ><input type="checkbox" v-model="element.cover" />
              {{ t("print.cover") }}</label
            >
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
                    : e.kind === "image"
                      ? e.backdrop
                        ? t("pdf.back")
                        : t("pdf.image")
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
        <p>{{ t("print.limit") }}</p>
        <label
          >{{ t("print.goal") }}
          <select v-model.number="ppiGoal">
            <option
              v-for="n in [100, 150, 200, 250, 300, 350, 400, 600]"
              :value="n"
              :key="n"
            >
              {{ n }} ppi
            </option>
          </select></label
        >
        <div v-if="warnings.length" class="page-links">
          <button
            v-for="(w, i) in warnings"
            type="button"
            :key="i"
            @click="focusWarning(w)"
          >
            {{ t("layout.page") }} {{ w.page }} · {{ w.note }}
          </button>
        </div>
        <div v-if="overlaps.length" class="page-links">
          {{ t("layout.overlapPages") }}
          <button
            type="button"
            v-for="p in overlaps"
            :key="p.number"
            @click="jump(p.number)"
          >
            {{ p.number }}
          </button>
        </div>
        <div v-if="emptyPages.length" class="page-links">
          {{ t("layout.emptyPages") }} · {{ emptyPages.length }}
          <button
            type="button"
            v-for="p in emptyPages"
            :key="p.number"
            @click="jump(p.number)"
          >
            {{ p.number }}
          </button>
        </div>
        <p v-if="dirty">
          {{ t("layout.save_changes_to_check_the_layout") }}
          {{ t("layout.changing_an_ad_frame_requires_another") }}
        </p>
        <template v-else>
          <p v-if="!state.problems.length && !warnings.length">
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
            <a
              :href="f.downloadUrl"
              :download="'issue-' + issue + '-v' + f.layoutVersion + '.pdf'"
              >PDF · {{ t("common.version") }} {{ f.layoutVersion }}</a
            >
            · {{ new Date(f.created).toLocaleString() }} · {{ f.renderer }}
            <strong v-if="f.layoutVersion !== state.version">
              · {{ t("print.stale") }}</strong
            >
            <details>
              <summary>SHA-256</summary>
              {{ f.sha256 }}
            </details>
          </li>
        </ul>
      </section>
    </template>
  </article>
</template>
<style scoped>
.workbar {
  display: flex;
  align-items: start;
  gap: 12px;
  flex-wrap: wrap;
  margin-bottom: 12px;
  color: var(--muted);
  font-size: 14px;
}
.workbar details[open] {
  flex: 1 1 100%;
  min-width: 0;
  background: white;
  border: 1px solid var(--line);
  border-radius: 12px;
  padding: 12px;
  max-height: 420px;
  overflow: auto;
}
.version-row {
  display: flex;
  gap: 8px;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  border-top: 1px solid var(--line);
  padding: 8px;
}
.map {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(112px, 1fr));
  gap: 8px;
  margin-top: 12px;
}
.map button {
  flex-direction: column;
  font-size: 12px;
}
.map svg {
  width: 72px;
  height: auto;
  background: white;
  border: 1px solid var(--line);
}

.page-links {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
  max-height: 130px;
  overflow: auto;
  margin: 10px 0;
}
.page-links button {
  padding: 4px 10px;
  color: var(--accent);
}

.layout-toolbar {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
  margin: 18px 0;
}
.page-switch {
  display: flex;
  align-items: center;
  gap: 6px;
  max-width: 100%;
}
.page-switch button {
  padding-inline: 8px;
}
.page-switch label {
  flex-direction: row;
  align-items: center;
}
.page-info {
  margin-right: auto;
  color: var(--muted);
  font-size: 13px;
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
  background: var(--selected);
  color: var(--accent);
  border-color: var(--accent);
}
.layout-tools h3:first-child {
  margin-top: 0;
}
.layout-tools .action-link {
  width: 100%;
  margin-block: 6px;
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
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 8px;
}
.geometry input {
  min-width: 0;
  width: 100%;
}
.print-tools {
  display: flex;
  align-items: center;
  gap: 14px;
  flex-wrap: wrap;
  margin-bottom: 12px;
  color: var(--muted);
}
.print-tools label {
  margin: 0;
  display: flex;
  align-items: center;
  gap: 6px;
}
.sheet-outer {
  display: grid;
  place-items: center;
  background: white;
}
.page-surface.guides::after {
  content: "";
  position: absolute;
  inset: 0;
  outline: 1px dashed #c34242;
  pointer-events: none;
  z-index: 4;
}
.page-surface:not(.guides) .canvas-element {
  box-shadow: none;
}
.canvas-wrap {
  overflow: auto;
  max-height: 85vh;
  min-width: 0;
  background: #e4e9e6;
  border-radius: 12px;
  padding: 16px;
}
.page-surface {
  position: relative;
  width: 100%;
  background: white;

  container-type: inline-size;
  touch-action: none;
}
.margin-guide {
  position: absolute;
  border: 1px dashed #16836b;
  z-index: 3;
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
.canvas-element.pending {
  background: #fff3dc;
  outline: 2px dashed #b97a25;
}
.canvas-element.rectangle {
  border: 1px solid currentColor;
}
.canvas-element.line {
  background: currentColor;
}
.canvas-element.selected {
  outline: 2px solid #16836b;
  z-index: 2;
}
.layout-copy {
  display: block;
  width: 100%;
  height: 100%;
}
.canvas-element img {
  width: 100%;
  height: 100%;
  display: block;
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
    grid-template-columns: minmax(0, 1fr);
  }
  .layout-toolbar {
    align-items: center;
    gap: 8px;
  }
  .page-switch {
    order: -1;
    flex: 1 1 100%;
    justify-content: space-between;
  }
  .page-switch label {
    flex: 1;
    justify-content: center;
  }
  .page-info {
    order: -1;
    flex-basis: 100%;
  }
  .layout-toolbar > button:not([aria-label]) {
    flex: 1 1 auto;
  }
}
</style>
