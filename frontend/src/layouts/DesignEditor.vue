<script setup lang="ts">
import { watch } from "vue";
import { ref, computed, onMounted, onUnmounted } from "vue";
import { onBeforeRouteUpdate, onBeforeRouteLeave } from "vue-router";
import { can, message } from "../api";
import { t } from "../i18n";
import { planning, today, type Publication } from "../issues/service";
import { defaults, designs, picture, useFont, type Design } from "./design";
import MasterLayer from "./MasterLayer.vue";
const pubs = ref<Publication[]>([]),
  id = ref(""),
  style = ref<Design>(),
  index = ref(0),
  pdfPage = ref(1),
  busy = ref(true),
  error = ref(""),
  notice = ref(""),
  baseline = ref(""),
  ratio = ref(false);
const pub = computed(() => pubs.value.find((p) => p.id === id.value));
const master = computed(() => style.value?.masters[index.value]);
const backgroundSize = ref("");
watch(
  () => master.value?.background,
  async (src, _, stop) => {
    backgroundSize.value = "";
    ratio.value = false;
    if (!src) return;
    let stale = false;
    stop(() => {
      stale = true;
    });
    const img = new Image();
    img.src = src;
    try {
      await img.decode();
      if (stale || !pub.value) return;
      const p = pub.value;
      const w = p.width + 2 * p.bleed,
        h = p.height + 2 * p.bleed;
      ratio.value =
        Math.abs(img.naturalWidth / img.naturalHeight / (w / h) - 1) > 0.015;
      backgroundSize.value =
        img.naturalWidth +
        " × " +
        img.naturalHeight +
        " px · " +
        Math.floor(
          25.4 * Math.min(img.naturalWidth / w, img.naturalHeight / h),
        ) +
        " ppi";
    } catch {
      if (!stale) error.value = t("design.invalid");
    }
  },
);
const { family, failed } = useFont(style);
const manage = computed(() => can("publications.manage") && pub.value?.active);
const dirty = computed(
  () => !!style.value && baseline.value !== JSON.stringify(style.value),
);
const keys = ["first", "inner", "last"] as const;
const sample = computed(() =>
  index.value === 0
    ? 1
    : index.value === 1
      ? Math.min(2, pub.value?.pages || 1)
      : pub.value?.pages || 1,
);
const leave = () => !dirty.value || window.confirm(t("design.discard"));
defineExpose({ canLeave: leave });
onBeforeRouteLeave(leave);
onBeforeRouteUpdate((to) => to.params.section === "design" || leave());
function warn(e: BeforeUnloadEvent) {
  if (dirty.value) {
    e.preventDefault();
    e.returnValue = "";
  }
}
onUnmounted(() => window.removeEventListener("beforeunload", warn));
onMounted(async () => {
  window.addEventListener("beforeunload", warn);
  try {
    pubs.value = await planning.publications();
    const first = pubs.value.find((p) => p.active) || pubs.value[0];
    if (first) await load(first.id);
  } catch (e) {
    error.value = message(e);
  } finally {
    busy.value = false;
  }
});
async function load(value: string) {
  busy.value = true;
  id.value = value;
  style.value = undefined;
  notice.value = error.value = "";
  index.value = 0;
  ratio.value = false;
  pdfPage.value = 1;
  try {
    const result = await designs.get(value);
    style.value = result.version ? result : defaults();
    baseline.value = JSON.stringify(style.value);
  } catch (e) {
    error.value = message(e);
  } finally {
    busy.value = false;
  }
}
function switchPub(e: Event) {
  const select = e.target as HTMLSelectElement;
  if (leave()) void load(select.value);
  else select.value = id.value;
}
async function file(e: Event, kind: "font" | "logo" | "background") {
  const input = e.target as HTMLInputElement,
    f = input.files?.[0],
    d = style.value,
    m = master.value,
    p = pub.value;
  input.value = "";
  if (!f || !d || !m || !p) return;
  busy.value = true;
  notice.value = error.value = "";
  try {
    if (kind === "font") {
      if (f.size > 5 * 1024 * 1024) throw Error(t("design.license"));
      const bytes = await f.arrayBuffer();
      await new FontFace("TestFace", bytes).load();
      const reader = new FileReader();
      d.font = await new Promise<string>((resolve, reject) => {
        reader.onload = () => resolve(String(reader.result).split(",")[1]);
        reader.onerror = () => reject(Error());
        reader.readAsDataURL(f);
      });
      d.fontName = f.name;
    } else {
      const result = await picture(f, pdfPage.value, kind === "logo");
      if (kind === "logo") d.logo = result.data;
      else {
        m.background = result.data;
      }
      notice.value = result.width + " × " + result.height + " px";
    }
  } catch (e) {
    error.value =
      e instanceof Error &&
      [t("design.limit"), t("design.license"), t("design.pageError")].some(
        (s) => e.message.startsWith(s),
      )
        ? e.message
        : t("design.invalid");
  } finally {
    busy.value = false;
  }
}
async function save() {
  if (busy.value || !style.value || !manage.value || failed.value) return;
  busy.value = true;
  error.value = notice.value = "";
  try {
    if (new Blob([JSON.stringify(style.value)]).size > 20 * 1024 * 1024)
      throw Error(t("design.limit"));
    style.value = await designs.save(id.value, style.value);
    baseline.value = JSON.stringify(style.value);
    notice.value = t("design.saved") + " · " + style.value.version;
  } catch (e) {
    error.value =
      message(e) === t("errors.validation_error")
        ? t("design.rejected")
        : message(e);
  } finally {
    busy.value = false;
  }
}
</script>
<template>
  <article class="design">
    <div class="heading">
      <h1>{{ t("design.title") }}</h1>
      <button
        v-if="manage"
        class="primary"
        type="submit"
        form="design-form"
        :disabled="busy || failed || !style"
      >
        {{ t("design.save") }}
      </button>
    </div>
    <p>{{ t("design.intro") }}</p>
    <div class="row">
      <label
        >{{ t("reports.publication")
        }}<select :value="id" :disabled="busy" @change="switchPub">
          <option v-for="p in pubs" :value="p.id" :key="p.id">
            {{ p.name }}
          </option>
        </select></label
      >
      <strong v-if="style"
        >{{ t("common.version") }} {{ style.version
        }}{{ dirty ? " *" : "" }}</strong
      >
    </div>
    <p v-if="error || failed" role="alert">
      {{ error || t("design.invalid") }}
    </p>
    <p v-if="busy || notice" role="status">
      {{ busy ? t("common.loading") : notice }}
    </p>
    <p v-if="!busy && !pub">{{ t("reports.none") }}</p>
    <form id="design-form" v-if="style && pub && master" @submit.prevent="save">
      <section class="sheet controls">
        <fieldset :disabled="busy || !manage">
          <h3>{{ t("design.palette") }}</h3>
          <div class="row">
            <label
              >{{ t("design.ink") }}<input type="color" v-model="style.ink"
            /></label>
            <label
              >{{ t("design.accent")
              }}<input type="color" v-model="style.accent"
            /></label>
            <label
              >{{ t("design.columns")
              }}<input
                type="number"
                min="1"
                max="12"
                required
                v-model.number="style.columns"
            /></label>
            <label
              >{{ t("design.gap")
              }}<input
                type="number"
                min="0"
                max="30"
                required
                v-model.number="style.gap"
            /></label>
          </div>
          <label
            >{{ t("design.font")
            }}<input
              type="file"
              accept=".ttf,.otf,.woff2"
              @change="file($event, 'font')"
          /></label>
          <small>{{ t("design.license") }}</small>
          <button
            type="button"
            v-if="style.font"
            @click="style.font = style.fontName = ''"
          >
            {{ t("design.remove") }} · {{ style.fontName }}
          </button>
          <label
            >{{ t("design.logo")
            }}<input
              type="file"
              accept="image/png,image/jpeg,image/webp"
              @change="file($event, 'logo')"
          /></label>
          <button type="button" v-if="style.logo" @click="style.logo = ''">
            {{ t("design.remove") }} · {{ t("design.logo") }}
          </button>
        </fieldset>
        <h3>{{ t("design.master") }}</h3>
        <div class="row">
          <button
            v-for="(key, i) in keys"
            :key="key"
            type="button"
            :disabled="busy"
            :aria-pressed="index === i"
            @click="
              index = i;
              notice = '';
            "
          >
            {{ t(`design.${key}` as const) }}
          </button>
        </div>
        <fieldset :disabled="busy || !manage">
          <label
            >{{ t("design.header")
            }}<input v-model="master.header" maxlength="120"
          /></label>
          <label
            >{{ t("design.footer")
            }}<input v-model="master.footer" maxlength="120"
          /></label>
          <small>{{ t("design.tokens") }} {{ t("design.margin") }}</small>
          <label
            ><input type="checkbox" v-model="master.logo" />
            {{ t("design.logo") }}</label
          >
          <label
            >{{ t("design.pdfPage")
            }}<input type="number" min="1" v-model.number="pdfPage"
          /></label>
          <label
            >{{ t("design.background")
            }}<input
              type="file"
              accept=".pdf,image/png,image/jpeg,image/webp"
              @change="file($event, 'background')"
          /></label>
          <small>{{ t("design.import") }}</small>
          <p role="alert" v-if="ratio && master.background">
            {{ t("design.ratio") }}
          </p>
          <button
            v-if="master.background"
            type="button"
            @click="master.background = ''"
          >
            {{ t("design.remove") }}
          </button>
          <h3>{{ t("design.blocks") }}</h3>
          <div v-for="(b, i) in style.blocks" :key="i" class="block">
            <div class="row">
              <label
                >{{ t("design.name")
                }}<input required maxlength="45" v-model="b.name" /></label
              ><label
                >pt<input
                  type="number"
                  min="6"
                  max="96"
                  required
                  v-model.number="b.size"
              /></label>
            </div>
            <label
              >{{ t("design.copy")
              }}<textarea v-model="b.text" maxlength="2000" />
            </label>
            <div class="row">
              <label
                ><input type="checkbox" v-model="b.bold" />
                {{ t("print.bold") }}</label
              ><label
                ><input type="checkbox" v-model="b.accent" />
                {{ t("design.accent") }}</label
              ><button type="button" @click="style.blocks.splice(i, 1)">
                {{ t("design.remove") }}
              </button>
            </div>
          </div>
          <button
            type="button"
            :disabled="style.blocks.length >= 20"
            @click="
              style.blocks.push({
                name: '',
                size: 12,
                bold: false,
                accent: false,
                text: '',
              })
            "
          >
            + {{ t("design.add") }}
          </button>
        </fieldset>
      </section>
      <section class="design-preview sheet">
        <h3>
          {{ t("design.preview") }} · {{ pub.width }} × {{ pub.height }}
          {{ t("common.mm") }}
        </h3>
        <div
          class="sheetview"
          :style="{
            maxWidth:
              ((pub.width + 2 * pub.bleed) / (pub.height + 2 * pub.bleed)) *
                62 +
              'vh',
            aspectRatio:
              pub.width + 2 * pub.bleed + '/' + (pub.height + 2 * pub.bleed),
          }"
        >
          <div
            class="design-trim"
            :style="{
              width: (pub.width / (pub.width + 2 * pub.bleed)) * 100 + '%',
              aspectRatio: pub.width + '/' + pub.height,
              fontFamily: family || 'Arial,sans-serif',
              color: style.ink,
            }"
          >
            <MasterLayer
              :design="style"
              :index="index"
              :width="pub.width"
              :height="pub.height"
              :margin="pub.margin"
              :bleed="pub.bleed"
              :issue="pub.prefix + '1'"
              :date="today(pub.timezone)"
              :page="sample"
              :total="pub.pages"
              guides
            />
            <div
              v-if="!master.background"
              class="samples"
              :style="{
                inset: (Math.max(pub.margin, 9) / pub.width) * 100 + 'cqw',
              }"
            >
              <div
                v-for="b in style.blocks.slice(0, 4)"
                :key="b.name"
                :style="{
                  fontSize: ((b.size * 25.4) / 72 / pub.width) * 100 + 'cqw',
                  fontWeight: b.bold ? 'bold' : 'normal',
                  color: b.accent ? style.accent : style.ink,
                }"
              >
                {{ b.text || b.name }}
              </div>
            </div>
          </div>
        </div>
        <small v-if="master.background"
          >{{ t("design.background") }} · {{ backgroundSize }}</small
        >
        <button class="primary" v-if="manage" :disabled="busy || failed">
          {{ t("design.save") }}
        </button>
        <p v-if="error" role="alert">{{ error }}</p>
      </section>
    </form>
  </article>
</template>
<style scoped>
.design {
  margin: 32px auto;
}
.design form {
  display: grid;
  grid-template-columns: minmax(300px, 1fr) minmax(280px, 1.15fr);
  align-items: start;
  gap: 20px;
}
.design .sheet {
  padding: 18px;
  min-width: 0;
}
.row {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
  margin: 12px 0;
}
.row label {
  margin: 0;
  min-width: 0;
}
fieldset {
  border: 0;
  min-width: 0;
  padding: 0;
}
label {
  display: block;
  margin: 12px 0;
}
input:not([type="checkbox"]),
textarea,
select {
  display: block;
  width: 100%;
  margin-top: 4px;
}
input[type="number"] {
  max-width: 96px;
}
input[type="color"] {
  height: 43px;
  min-width: 72px;
  padding: 4px;
}
.block {
  border-top: 1px solid var(--line);
  padding: 4px 0;
}
.design-preview {
  position: sticky;
  top: 10px;
}
.sheetview {
  display: grid;
  place-items: center;
  width: 100%;
  margin: 12px auto;
  background: white;
  box-shadow: 0 2px 14px #0002;
  overflow: hidden;
}
.design-trim {
  position: relative;
  container-type: inline-size;
  outline: 1px dashed #bb5544;
}
.samples {
  position: absolute;
  overflow: hidden;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  line-height: 1.2;
}
.samples div {
  margin-bottom: 3cqw;
}
small {
  font-size: 13px;
  letter-spacing: normal;
  text-transform: none;
  font-weight: 400;
  line-height: 1.45;
  display: block;
  color: var(--muted);
  margin: 8px 0;
}
.design button[aria-pressed="true"],
.design button[aria-pressed="true"]:hover {
  background: var(--ink);
  color: white;
}
[role="alert"] {
  color: #a43422;
}
[role="status"] {
  color: var(--accent);
}
@media (max-width: 980px) {
  .design form {
    grid-template-columns: 1fr;
  }
  .design-preview {
    position: static;
    grid-row: 1;
  }
}
</style>
