import { call, type Schema } from "../api";
import { t } from "../i18n";
import { ref, watch, onUnmounted, type Ref } from "vue";
export type Design = Schema["PublicationDesign"];
export type Master = Schema["PageMaster"];
export type Block = Schema["BlockStyle"];
export function defaults(): Design {
  return {
    version: 0,
    font: "",
    fontName: "",
    logo: "",
    ink: "#19252c",
    accent: "#166452",
    columns: 3,
    gap: 4,
    masters: ["", "", ""].map(() => ({
      header: "{issue}   ·   {date}",
      footer: "{page} / {pages}",
      background: "",
      logo: true,
    })),
    blocks: [
      {
        name: t("design.headline"),
        text: "",
        bold: true,
        accent: true,
        size: 24,
      },
      {
        name: t("design.body"),
        text: "",
        bold: false,
        accent: false,
        size: 11,
      },
      {
        name: t("design.caption"),
        text: "",
        bold: false,
        accent: false,
        size: 9,
      },
    ],
  };
}
export const designs = {
  get: (id: string, version = 0) =>
    call<Design>(
      "publications/" + id + "/design?version=" + version,
      undefined,
      "GET",
      40000,
    ),
  save: (id: string, d: Design) =>
    call<Design>("publications/" + id + "/design", d, "PUT", 60000),
};
export function indexFor(p: Schema["LayoutPage"], count: number) {
  if (p.master) return ["first", "inner", "last"].indexOf(p.master);
  return p.number === 1 ? 0 : p.number === count ? 2 : 1;
}
export function expand(
  value: string,
  issue: string,
  date: string,
  page: number,
  count: number,
) {
  const vars: Record<string, string> = {
    issue,
    date: date.split("-").reverse().join("."),
    page: String(page),
    pages: String(count),
  };
  return value.replace(
    /\{(issue|date|page|pages)\}/g,
    (_, key: string) => vars[key],
  );
}
let counter = 0;
export function useFont(style: Ref<Design | undefined>) {
  const family = ref(""),
    failed = ref(false);
  let face: FontFace | undefined;
  const reset = () => {
    if (face) document.fonts.delete(face);
    family.value = "";
  };
  watch(
    () => style.value?.font,
    async (raw, _, cleanup) => {
      reset();
      failed.value = false;
      if (!raw) return;
      let stale = false;
      cleanup(() => {
        stale = true;
      });
      try {
        const bytes = Uint8Array.from(atob(raw), (c) => c.charCodeAt(0));
        const loaded = await new FontFace(
          "PressCustom" + ++counter,
          bytes,
        ).load();
        if (stale) return;
        face = loaded;
        document.fonts.add(loaded);
        family.value = loaded.family + ",Arial,sans-serif";
      } catch {
        if (!stale) failed.value = true;
      }
    },
    { immediate: true },
  );
  onUnmounted(reset);
  return { family, failed };
}
export async function picture(file: File, page: number, logo: boolean) {
  if (file.size > 20 * 1024 * 1024) throw Error(t("design.limit"));
  const canvas = document.createElement("canvas");
  const max = logo ? 1200 : 5200;
  let pages = 1;
  if (file.type === "application/pdf" || /\.pdf$/i.test(file.name)) {
    const pdf = await import("pdfjs-dist");
    pdf.GlobalWorkerOptions.workerSrc = (
      await import("pdfjs-dist/build/pdf.worker.min.mjs?url")
    ).default;
    const job = pdf.getDocument({
      data: await file.arrayBuffer(),
      useWasm: false,
    });
    job.onPassword = () => {
      void job.destroy();
    };
    try {
      const doc = await job.promise;
      pages = doc.numPages;
      if (page < 1 || page > pages || !Number.isInteger(page))
        throw Error(t("design.pageError") + " " + pages);
      const src = await doc.getPage(page);
      const view = src.getViewport({ scale: 1 });
      const viewport = src.getViewport({
        scale: Math.min(300 / 72, max / Math.max(view.width, view.height)),
      });
      canvas.width = Math.ceil(viewport.width);
      canvas.height = Math.ceil(viewport.height);
      await src.render({ canvas, viewport }).promise;
    } finally {
      await job.destroy();
    }
  } else {
    const bmp = await createImageBitmap(file);
    const scale = Math.min(1, max / Math.max(bmp.width, bmp.height));
    canvas.width = Math.max(1, Math.round(bmp.width * scale));
    canvas.height = Math.max(1, Math.round(bmp.height * scale));
    const ctx = canvas.getContext("2d")!;
    if (!logo) {
      ctx.fillStyle = "#fff";
      ctx.fillRect(0, 0, canvas.width, canvas.height);
    }
    ctx.drawImage(bmp, 0, 0, canvas.width, canvas.height);
    bmp.close();
  }
  const data = canvas.toDataURL(logo ? "image/png" : "image/jpeg", 0.94);
  if (!data.startsWith("data:image/")) throw Error(t("design.invalid"));
  return { data, pages, width: canvas.width, height: canvas.height };
}
