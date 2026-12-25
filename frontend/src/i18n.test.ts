import { expect, it } from "vitest";
import { locale, t } from "./i18n";
import english from "./locales/en.json";
import russian from "./locales/ru.json";
import { dateLabel } from "./issues/service";
import { formatAmount, decimalAmount } from "./payments/service";

it("translates labels and formats exact amounts for each locale", () => {
  expect(locale.value).toBe("en");
  expect(Object.keys(russian).sort()).toEqual(Object.keys(english).sort());
  locale.value = "en";
  expect(t("common.orders")).toBe("Orders");
  expect(t("common.payments")).toBe("Payments");
  expect(dateLabel("2028-03-04")).toBe("04/03/2028");
  expect(formatAmount("9223372036854775807", 2, "RUB")).toBe(
    "92,233,720,368,547,758.07 RUB",
  );
  expect(decimalAmount("1", 3)).toBe("0.001");
  locale.value = "ru";
  expect(t("common.orders")).toBe("Заказы");
  expect(dateLabel("2028-03-04")).toBe("04.03.2028");
  expect(formatAmount("12345", 2, "RUB")).toBe("123,45 RUB");
});
