import { ref, shallowRef } from "vue";
import { locale } from "../i18n";
import { call, message, type Schema } from "../api";
export type Customer = Schema["Customer"];
export type Block = Schema["Block"];
export type Tariff = Schema["Tariff"];
export type Price = Schema["Price"];
export type Publication = Schema["Publication"];
type Page<T> = { items: T[]; nextCursor: string };
const path = (pub: string) => "publications/" + pub + "/block-types";
const suffix = (id: string) => (id ? "/" + id : "");
const query = (params: Record<string, string>) =>
  "?" + new URLSearchParams(Object.entries(params).filter(([, v]) => v));
export const commerce = {
  customers: (params: Record<string, string>) =>
    call<Page<Customer>>("customers" + query(params)),
  saveCustomer: (id: string, c: Schema["CustomerInput"]) =>
    call<Schema["CustomerResult"]>(
      "customers" + suffix(id),
      c,
      id ? "PUT" : "POST",
    ),
  blocks: (pub: string, params: Record<string, string>) =>
    call<Page<Block>>(path(pub) + query(params)),
  block: (pub: string, id: string, date: string) =>
    call<Block>(path(pub) + "/" + id + query({ date })),
  saveBlock: (pub: string, id: string, b: Schema["BlockInput"]) =>
    call<Schema["Saved"]>(path(pub) + suffix(id), b, id ? "PUT" : "POST"),
  history: (pub: string, id: string, cursor: string) =>
    call<Page<Schema["PriceRevision"]>>(
      path(pub) + "/" + id + "/tariffs" + query({ cursor }),
    ),
  price: (pub: string, id: string, price: Schema["TariffInput"]) =>
    call<Tariff>(path(pub) + "/" + id + "/tariffs", price),
};
export function useList<T>(fetchPage: (cursor: string) => Promise<Page<T>>) {
  const rows = shallowRef<T[]>([]),
    next = ref(""),
    busy = ref(false),
    error = ref("");
  let seq = 0;
  async function load(more = false) {
    const token = ++seq;
    busy.value = true;
    error.value = "";
    if (!more) {
      rows.value = [];
      next.value = "";
    }
    try {
      const p = await fetchPage(next.value);
      if (token === seq) {
        rows.value = [...rows.value, ...p.items];
        next.value = p.nextCursor;
      }
    } catch (e) {
      if (token === seq) error.value = message(e);
    } finally {
      if (token === seq) busy.value = false;
    }
  }
  return { rows, next, busy, error, load };
}
export function money(price: Price) {
  const [units, fraction] = price.amount.split(".");
  return (
    units.replace(/\B(?=(\d{3})+(?!\d))/g, locale.value === "en" ? "," : " ") +
    (fraction ? (locale.value === "en" ? "." : ",") + fraction : "") +
    " " +
    price.currency
  );
}
