import ExcelJS from "exceljs";
import type { Sheet } from "./exportCells";
export async function workbook(sheets: Sheet[], caption: string) {
  const book = new ExcelJS.Workbook();
  for (const s of sheets) {
    const ws = book.addWorksheet(s.title, {
      views: [{ state: "frozen", ySplit: 2 }],
    });
    ws.mergeCells(1, 1, 1, s.headers.length);
    ws.getCell("A1").value = caption;
    ws.addRow(s.headers);
    ws.autoFilter = {
      from: { row: 2, column: 1 },
      to: { row: 2, column: s.headers.length },
    };
    const widths = s.headers.map((h) => Math.max(14, h.length + 6));
    for (const values of s.rows) {
      const row = ws.addRow(
        values.map((v) => (typeof v === "object" ? v.value : v)),
      );
      values.forEach((v, i) => {
        const cell = row.getCell(i + 1);
        if (typeof v === "object") cell.numFmt = v.format;
        widths[i] = Math.min(
          60,
          Math.max(
            widths[i],
            String(typeof v === "object" ? v.text : v).length + 4,
          ),
        );
        if (row.number % 2 === 0)
          cell.fill = {
            type: "pattern",
            pattern: "solid",
            fgColor: { argb: "FFEAF5F2" },
          };
      });
    }
    widths.forEach((width, i) => (ws.getColumn(i + 1).width = width));
    for (const n of [1, 2]) {
      const row = ws.getRow(n);
      row.height = n === 1 ? 32 : 24;
      row.eachCell((c) => {
        c.font = { bold: true, color: { argb: "FFFFFFFF" } };
        c.alignment = { vertical: "middle", wrapText: true };
        c.fill = {
          type: "pattern",
          pattern: "solid",
          fgColor: { argb: n === 1 ? "FF153A3A" : "FF096D60" },
        };
      });
    }
  }
  return new Uint8Array(await book.xlsx.writeBuffer());
}
