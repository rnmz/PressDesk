import { it, expect } from "vitest";
import ExcelJS from "exceljs";
import { day, money } from "./exportCells";
import { workbook } from "./workbook";
import en from "../locales/en.json";
import ru from "../locales/ru.json";
it.each(["ru", "en"] as const)(
  "reads the %s report back from XLSX",
  async (lang) => {
    const labels = lang === "ru" ? ru : en;
    const large = "1234567890123456 EUR";
    const bytes = await workbook(
      [
        {
          title: labels["common.issues"],
          headers: [
            labels["reports.issue"],
            labels["reports.plan"],
            labels["reports.amount"],
            labels["desk.cost"],
          ],
          rows: [
            [
              "=1+1",
              day("", "2026-02-01", lang),
              money("", -1234n, 2, "EUR"),
              money(large, 1234567890123456n, 0, "EUR"),
            ],
          ],
        },
      ],
      "Пресса & Print",
    );
    const book = new ExcelJS.Workbook();
    await book.xlsx.load(bytes.buffer);
    expect(book.worksheets).toHaveLength(1);
    const ws = book.worksheets[0];
    expect(ws.getCell("A2").value).toBe(lang === "ru" ? "Выпуск" : "Issue");
    expect(ws.getCell("A3").value).toBe("=1+1");
    expect(ws.getCell("B3").value).toEqual(new Date("2026-02-01"));
    expect(ws.getCell("C3").value).toBe(-12.34);
    expect(ws.getCell("D3").value).toBe(large);
  },
);
