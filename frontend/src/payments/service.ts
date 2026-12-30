import { call, type Schema } from "../api";
import { locale, t } from "../i18n";
export type Payment = Schema["Payment"];
export type Balance = Schema["PaymentBalance"];
export type Target = Schema["AllocationTarget"];
export type Order = Schema["PaymentOrder"];
export function targetLabel(kind: string) {
  return kind === "order"
    ? t("payments.order")
    : kind === "ad"
      ? t("payments.advertisement")
      : kind === "appearance"
        ? t("payments.appearance")
        : "";
}
export function requestID() {
  const bytes = crypto.getRandomValues(new Uint8Array(16));
  bytes[6] = (bytes[6] & 15) | 64;
  bytes[8] = (bytes[8] & 63) | 128;
  const hex = Array.from(bytes, (b) => b.toString(16).padStart(2, "0")).join(
    "",
  );
  return [
    hex.slice(0, 8),
    hex.slice(8, 12),
    hex.slice(12, 16),
    hex.slice(16, 20),
    hex.slice(20),
  ].join("-");
}
export const payments = {
  list: (orderId: string, customerId: string, cursor: string) =>
    call<{ items: Payment[]; nextCursor: string }>(
      "payments?" + new URLSearchParams({ orderId, customerId, cursor }),
    ),
  orders: (q: string, cursor: string) =>
    call<{ items: Order[]; nextCursor: string }>(
      "payments/orders?" + new URLSearchParams({ q, cursor }),
    ),
  order: (id: string) => call<Order>("payments/orders/" + id),
  balances: (id: string, customer = false) =>
    call<Balance[]>(
      (customer ? "customers/" : "orders/") +
        id +
        (customer ? "/payment-balances" : "/payment-balance"),
    ),
  targets(id: string, currency: string, q: string, cursor: string) {
    return call<{ items: Target[]; nextCursor: string }>(
      "payments/orders/" +
        id +
        "/targets?" +
        new URLSearchParams({ currency, cursor, q }),
    );
  },
  receive: (input: Schema["ReceiptInput"]) => call<Payment>("payments", input),
  apply: (id: string, input: Schema["PaymentCommand"]) =>
    call<Payment>("payments/" + id + "/events", input),
};
export function decimalAmount(raw: string, scale: number) {
  const digits = raw.padStart(scale + 1, "0");
  return scale ? digits.slice(0, -scale) + "." + digits.slice(-scale) : digits;
}
export function parseMinorAmount(
  value: string,
  scale: number,
): bigint | undefined {
  if (!Number.isInteger(scale) || scale < 0 || scale > 6) return;
  const match = /^(\d{1,19})(?:[.,](\d{1,6}))?$/.exec(value.trim());
  if (!match || (match[2]?.length || 0) > scale) return;
  const minor = BigInt(match[1] + (match[2] || "").padEnd(scale, "0"));
  return minor > 0n && minor <= 9223372036854775807n ? minor : undefined;
}
export function formatAmount(raw: string, scale: number, currency: string) {
  const [whole, fraction] = decimalAmount(raw, scale).split(".");
  const grouped = whole.replace(
    /\B(?=(\d{3})+(?!\d))/g,
    locale.value === "ru" ? " " : ",",
  );
  return (
    grouped +
    (fraction ? (locale.value === "ru" ? "," : ".") + fraction : "") +
    " " +
    currency
  );
}

export function allocationLimit(available: string, capacity?: string | null) {
  const balance = BigInt(available);
  return capacity != null && BigInt(capacity) < balance
    ? BigInt(capacity)
    : balance;
}
