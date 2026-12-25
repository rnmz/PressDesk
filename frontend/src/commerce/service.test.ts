import { it, expect } from "vitest";
import { locale } from "../i18n";
import { money } from "./service";
it("formats exact decimal strings without conversion to floating point", () => {
  locale.value = "en";
  for (const [amount, expected] of [
    ["12345.60", "12,345.60"],
    ["92233720368547758.07", "92,233,720,368,547,758.07"],
    ["1.2345", "1.2345"],
    ["1000", "1,000"],
  ]) {
    expect(money({ amount, currency: "RUB", effective: "", reason: "" })).toBe(
      expected + " RUB",
    );
  }
  locale.value = "ru";
  for (const [amount, expected] of [
    ["12345.60", "12 345,60"],
    ["92233720368547758.07", "92 233 720 368 547 758,07"],
    ["1.2345", "1,2345"],
    ["1000", "1 000"],
  ]) {
    expect(money({ amount, currency: "RUB", effective: "", reason: "" })).toBe(
      expected + " RUB",
    );
  }
});
