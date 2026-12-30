import type { Locale } from "../i18n";

export type Entry =
  string | number | { text: string; value: number | Date; format: string };
export type Sheet = {
  csvHeading?: Entry[];
  title: string;
  headers: string[];
  rows: Entry[][];
};

export function money(
  text: string,
  amount: bigint,
  scale: number,
  currency: string,
): Entry {
  // Excel preserves only 15 significant digits.
  if (String(amount).replace("-", "").length > 15) return text;
  return {
    text,
    value: Number(amount) / 10 ** scale,
    format:
      "#,##0" + (scale ? "." + "0".repeat(scale) : "") + ' "' + currency + '"',
  };
}
export function day(text: string, iso: string, lang: Locale): Entry {
  return {
    text,
    value: new Date(iso + "T00:00:00Z"),
    format: lang === "ru" ? "dd.mm.yyyy" : 'dd"/"mm"/"yyyy',
  };
}
