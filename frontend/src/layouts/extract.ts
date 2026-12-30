import type { Schema } from "../api";
import { t } from "../i18n";
type Frame = Schema["LayoutElement"];
export async function extract(
  file: File,
  n: number,
  d: Schema["LayoutDocument"],
  flat: boolean,
) {
  if (file.size > 20 * 1024 * 1024) throw Error(t("design.limit"));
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
    const source = await job.promise;
    if (!Number.isInteger(n) || n < 1 || n > source.numPages)
      throw Error(t("design.pageError") + " " + source.numPages);
    const page = await source.getPage(n);
    const view = page.getViewport({ scale: 1 });
    const viewport = page.getViewport({
      scale: Math.min(300 / 72, 4600 / Math.max(view.width, view.height)),
    });
    const canvas = document.createElement("canvas");
    canvas.width = Math.ceil(viewport.width);
    canvas.height = Math.ceil(viewport.height);
    const ctx = canvas.getContext("2d")!;
    const { width: W, height: H } = d;
    const scale = Math.min(W / view.width, H / view.height);
    const left = (W - view.width * scale) / 2,
      top = (H - view.height * scale) / 2;
    function box(x: number, y: number, w: number, h: number) {
      const X = Math.max(0, Math.min(W - 1, Math.round(left + x * scale)));
      const Y = Math.max(0, Math.min(H - 1, Math.round(top + y * scale)));
      return {
        id: crypto.randomUUID(),
        x: X,
        y: Y,
        width: Math.max(1, Math.min(W - X, Math.round(w * scale))),
        height: Math.max(1, Math.min(H - Y, Math.round(h * scale))),
      };
    }
    const text: Frame[] = [],
      images: Frame[] = [];
    const { OPS, Util } = pdf;
    const skip = new Set<number>();
    const paints = new Set<number>([
      OPS.showText,
      OPS.showSpacedText,
      OPS.nextLineShowText,
      OPS.nextLineSetSpacingShowText,
    ]);
    const render = () =>
      page.render({
        canvas,
        viewport,
        operationsFilter: (i, list) =>
          !skip.has(i) && (!text.length || !paints.has(list.fnArray[i])),
      }).promise;
    if (!flat) {
      const content = await page.getTextContent();
      for (const item of content.items) {
        if (!("str" in item) || !item.str.trim()) continue;
        const [a, b, c, f, x, y] = Util.transform(
          view.transform,
          item.transform,
        );
        if (
          a <= 0 ||
          f >= 0 ||
          Math.abs(b) > 0.01 ||
          Math.abs(c) > 0.01 ||
          item.str.includes("�") ||
          item.str.length > 8000
        )
          throw Error(t("pdf.complex"));
        const size = Math.min(
          96,
          Math.max(6, Math.round((-f * scale * 72) / 25.4)),
        );
        ctx.font = size + "px Arial";
        const width = Math.max(
          item.width * scale,
          (ctx.measureText(item.str).width * 25.4) / 72,
        );
        text.push({
          ...box(
            x,
            y + f * 0.92,
            Math.ceil(width + 1) / scale,
            Math.ceil(((size * 25.4) / 72) * 1.2) / scale,
          ),
          kind: "text",
          text: item.str,
          fontSize: size,
        });
        if (text.length > 199) throw Error(t("pdf.complex"));
      }
    }
    await render();
    const preview = document.createElement("canvas");
    preview.width = 300;
    preview.height = Math.min(
      480,
      Math.round((300 * view.height) / view.width),
    );
    const thumb = preview.getContext("2d")!;
    if (!flat) {
      const ops = await page.getOperatorList();
      let matrix = view.transform;
      const stack: number[][] = [];
      for (let i = 0; i < ops.fnArray.length; i++) {
        const op = ops.fnArray[i],
          args = ops.argsArray[i];
        if (op === OPS.save || op === OPS.paintFormXObjectBegin) {
          stack.push(matrix);
          if (op === OPS.paintFormXObjectBegin && args[0])
            matrix = Util.transform(matrix, args[0]);
        } else if (op === OPS.restore || op === OPS.paintFormXObjectEnd)
          matrix = stack.pop() || view.transform;
        else if (op === OPS.transform) matrix = Util.transform(matrix, args);
        else if (
          op === OPS.paintImageXObject ||
          op === OPS.paintInlineImageXObject
        ) {
          const [a, b, c, f, x, y] = matrix;
          if (b || c || a <= 0 || f >= 0 || Math.min(a, -f) * scale < 2)
            continue;
          const l = Math.max(0, x),
            u = Math.max(0, y + f),
            w = Math.min(view.width, x + a) - l,
            h = Math.min(view.height, y) - u;
          if (w <= 0 || h <= 0) continue;
          const frame = box(l, u, w, h);
          if (
            images.some(
              (e) =>
                frame.x < e.x + e.width &&
                frame.y < e.y + e.height &&
                e.x < frame.x + frame.width &&
                e.y < frame.y + frame.height,
            )
          )
            continue;
          const crop = document.createElement("canvas");
          const s = viewport.scale;
          crop.width = Math.ceil(w * s);
          crop.height = Math.ceil(h * s);
          crop.getContext("2d")!.drawImage(canvas, -l * s, -u * s);
          images.push({
            ...frame,
            kind: "image",
            picture: crop.toDataURL("image/jpeg", 0.96),
          });
          skip.add(i);
          if (images.length + text.length > 199) throw Error(t("pdf.complex"));
        }
      }
      if (skip.size) await render();
    }
    const pixels = ctx.getImageData(0, 0, canvas.width, canvas.height).data;
    if (flat || pixels.some((v) => v !== 255)) {
      images.unshift({
        ...box(0, 0, view.width, view.height),
        kind: "image",
        backdrop: !flat && !!(images.length || text.length),
        picture: canvas.toDataURL("image/jpeg", 0.96),
      });
    }
    if (!images.length && !text.length) throw Error(t("pdf.complex"));
    skip.clear();
    await page.render({
      canvas: preview,
      viewport: page.getViewport({
        scale: Math.min(
          preview.width / view.width,
          preview.height / view.height,
        ),
      }),
    }).promise;
    return {
      preview: thumb.canvas.toDataURL(),
      pages: source.numPages,
      elements: [...images, ...text],
      texts: text.length,
      images: images.length,
    };
  } finally {
    await job.destroy();
  }
}
