import { t } from "./i18n";
import type { components } from "./contract";
export type Schema = components["schemas"];
export type Member = Schema["Member"];
export type Permission = Member["permissions"][number];
export type Kind = "publications" | "roles" | "users" | "audit";
export type Entity =
  Member | Schema["Role"] | Schema["Publication"] | Schema["Event"];
export const user = ref<Member>();
import { ref } from "vue";
export const can = (p: Permission) => user.value?.permissions.includes(p);
export const rights: Record<Permission, string> = {
  "users.manage": t("permissions.users_manage"),
  "roles.manage": t("permissions.roles_manage"),
  "publications.read": t("permissions.publications_read"),
  "publications.manage": t("permissions.publications_manage"),
  "customers.read": t("permissions.customers_read"),
  "customers.manage": t("permissions.customers_manage"),
  "catalog.read": t("permissions.catalog_read"),
  "blocks.manage": t("permissions.blocks_manage"),
  "tariffs.manage": t("permissions.tariffs_manage"),
  "orders.read": t("permissions.orders_read"),
  "orders.manage": t("permissions.orders_manage"),
  "payments.read": t("permissions.payments_read"),
  "payments.manage": t("permissions.payments_manage"),
  "issues.manage": t("permissions.issues_manage"),
  "audit.read": t("permissions.audit_read"),
};
const errors: Record<string, string> = {
  PLACEMENT_ISSUE_LOCKED: t("common.the_placement_belongs_to_an_approved"),
  LAYOUT_NOT_READY: t("common.the_layout_is_not_print_ready"),
  RENDERER_UNAVAILABLE: t("common.chromium_is_unavailable_or_could_not"),
  FRAME_MISSING: t("common.save_the_ad_frame_at_its"),
  LAYOUT_PAGES_LOCKED: t("common.the_page_count_is_locked_after"),
  TARIFF_MISSING: t("common.no_tariff_applies_on_the_issue"),
  BLOCK_UNAVAILABLE: t("common.block_unavailable_check_its_active_dates"),
  ORDER_REQUEST_CHANGED: t("common.the_saved_order_differs_from_this"),
  INTAKE_CLOSED: t("common.intake_is_closed_check_deadlines_and"),
  ORDER_UNCONFIRMED: t("errors.order_unconfirmed"),
  ORDER_UNFINISHED: t("common.confirm_publication_of_all_active_placements"),
  ISSUE_HAS_BOOKINGS: t("common.cancel_active_placements_in_the_orders"),
  ISSUE_NOT_PRINT_READY: t("common.confirm_the_orders_and_finish_proofing"),
  ORDER_HAS_PAYMENTS: t("common.refund_or_reverse_received_funds_before"),
  ORDER_HAS_PUBLISHED: t("common.an_order_with_published_placements_cannot"),
  PAYMENT_EXCEEDS_AVAILABLE: t("errors.payment_exceeds_available"),
  PAYMENT_TARGET_EXCEEDED: t("common.the_amount_exceeds_the_unallocated_value"),
  PAYMENT_RELEASE_EXCEEDED: t(
    "common.the_amount_exceeds_the_remaining_allocation",
  ),
  PAYMENT_REVERSAL_UNAVAILABLE: t(
    "common.a_reversal_requires_the_full_payment",
  ),
  PAYMENT_ORDER_INELIGIBLE: t("common.this_order_cannot_be_paid_draft"),
  PAYMENT_EXCEEDS_BALANCE: t(
    "common.the_amount_exceeds_the_outstanding_balance",
  ),
  PRICE_INVALID: t("common.enter_a_positive_price_within_the"),
  BLOCK_SIZE_INVALID: t("errors.block_size_invalid"),
  BACKDATED_PRICE: t("common.the_tariff_cannot_start_in_the"),
  FORBIDDEN: t("errors.forbidden"),
  UNAUTHORIZED: t("common.sign_in_failed_check_your_email"),
  CONFLICT: t("common.the_record_already_exists_or_has"),
  VALIDATION_ERROR: t("errors.validation_error"),
  LAST_ADMIN: t("common.at_least_one_active_employee_must"),
  RATE_LIMITED: t("errors.rate_limited"),
  NOT_FOUND: t("errors.not_found"),
};
export const message = (e: unknown) =>
  e instanceof Error ? e.message : t("common.connection_error");
export async function call<T>(
  path: string,
  body?: object,
  method = body ? "POST" : "GET",
  timeout = 12000,
): Promise<T> {
  let res: Response;
  try {
    res = await fetch("/api/v1/" + path, {
      method,
      headers: { "Content-Type": "application/json", "X-PressDesk": "1" },
      body: body ? JSON.stringify(body) : undefined,
      signal: AbortSignal.timeout(timeout),
    });
  } catch {
    throw Error(t("common.server_unavailable_check_your_connection"));
  }
  const data = await res.json().catch(() => null);
  if (!res.ok || !data) {
    if (res.status === 401) user.value = undefined;
    if (path === "auth/setup" && res.status === 403)
      throw Error(t("common.check_the_setup_code_on_the"));
    throw Error(
      errors[data?.error?.code] || t("common.service_unavailable_try_again"),
    );
  }
  return data;
}
export async function upload<T>(path: string, file: File): Promise<T> {
  let res: Response;
  try {
    res = await fetch("/api/v1/" + path, {
      method: "POST",
      headers: {
        "Content-Type": "application/octet-stream",
        "X-PressDesk": "1",
      },
      body: file,
      signal: AbortSignal.timeout(30000),
    });
  } catch {
    throw Error(t("common.server_unavailable_check_your_connection"));
  }
  const data = await res.json().catch(() => null);
  if (!res.ok || !data)
    throw Error(errors[data?.error?.code] || t("common.file_upload_failed"));
  return data as T;
}
type Page<T> = { items: T[]; nextCursor: string };
export const api = {
  setup: () => call<{ required: boolean }>("auth/setup"),
  initialize: (data: Schema["Setup"]) => call("auth/setup", data),
  async login(data: Schema["Credentials"]) {
    await call("auth/login", data);
    await this.me();
  },
  async me() {
    user.value = await call<Member>("auth/me");
  },
  async logout() {
    await call("auth/logout", {});
    user.value = undefined;
  },
  async password(current: string, password: string) {
    await call("auth/password", { current, password });
    user.value = undefined;
  },
  list: <T = Entity>(kind: Kind, q = "", cursor = "", state = "all") =>
    call<Page<T>>(
      kind +
        "?" +
        new URLSearchParams({
          q,
          cursor,
          ...(state === "all" ? {} : { state }),
        }),
    ),
  async roles() {
    const rows: Schema["Role"][] = [];
    let cursor = "";
    do {
      const result = await this.list<Schema["Role"]>("roles", "", cursor);
      rows.push(...result.items);
      cursor = result.nextCursor;
    } while (cursor);
    return rows;
  },
  save: (
    kind: Kind,
    id: string,
    data:
      Schema["UserInput"] | Schema["PublicationInput"] | Schema["RoleInput"],
  ) =>
    call<Schema["Saved"]>(
      kind + (id ? "/" + id : ""),
      data,
      id ? "PUT" : "POST",
    ),
};

export async function pageProof(id: string, version: number, page: number) {
  const res = await fetch(
    "/api/v1/issues/" + encodeURIComponent(id) + "/layout/proof",
    {
      method: "POST",
      headers: { "Content-Type": "application/json", "X-PressDesk": "1" },
      body: JSON.stringify({ version, page }),
      signal: AbortSignal.timeout(100000),
    },
  ).catch(() => {
    throw Error(t("common.server_unavailable_check_your_connection"));
  });
  if (
    !res.ok ||
    !res.headers.get("content-type")?.startsWith("application/pdf")
  ) {
    if (res.status === 401) user.value = undefined;
    const data = await res.json().catch(() => null);
    throw Error(
      errors[data?.error?.code] || t("common.service_unavailable_try_again"),
    );
  }
  return res.blob();
}
