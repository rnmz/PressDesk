import { t } from "../i18n";
import { locale } from "../i18n";
import { api, call, type Schema } from "../api";
export type Issue = Schema["Issue"];
export function intakeOpen(
  issue: Pick<Issue, "status" | "intake">,
  now = Date.now(),
) {
  return issue.status === "accepting_ads" && Date.parse(issue.intake) > now;
}
export type Schedule = Schema["Schedule"];
export type Publication = Schema["Publication"];
export type Stage = Issue["status"];
export const stages: Record<Stage, string> = {
  planned: t("common.planned"),
  accepting_ads: t("common.ad_intake"),
  layout_in_progress: t("common.layout"),
  proofing: t("common.proofing"),
  approved_for_print: t("common.approved_for_print"),
  exported: t("common.exported"),
  published: t("common.published"),
  cancelled: t("common.cancelled"),
  archived: t("common.archived_2"),
};
export const frequencies: Record<Schedule["frequency"], string> = {
  manual: t("issues.manual"),
  daily: t("issues.daily"),
  weekly: t("issues.by_weekday"),
  monthly: t("issues.monthly"),
};
export const days = [
  t("issues.mon"),
  t("issues.tue"),
  t("issues.wed"),
  t("issues.thu"),
  t("issues.fri"),
  t("issues.sat"),
  t("issues.sun"),
];
export const steps = {
  intake: t("common.ad_intake"),
  layout: t("common.layout"),
  proof: t("common.proofing"),
};
export type DeadlineField = keyof typeof steps;
export function deadlineProblem(
  date: string,
  values: Record<DeadlineField, string>,
): { field: DeadlineField; previous?: DeadlineField } | null {
  let previous: DeadlineField | undefined;
  for (const field of Object.keys(steps) as DeadlineField[]) {
    const value = values[field];
    if (!value) continue;
    if (value.slice(0, 10) > date || (previous && value < values[previous]))
      return {
        field,
        previous: value.slice(0, 10) > date ? undefined : previous,
      };
    previous = field;
  }
  return null;
}
export const dateLabel = (date: string) =>
  date
    .split("-")
    .reverse()
    .join(locale.value === "en" ? "/" : ".");
export const dayKey = (d: Date) => d.toISOString().slice(0, 10);
export function shift(date: string, n: number) {
  const d = new Date(date + "T00:00:00Z");
  d.setUTCDate(d.getUTCDate() + n);
  return dayKey(d);
}
export function wall(time: string | null, zone: string) {
  if (!time) return "";
  return new Intl.DateTimeFormat("sv-SE", {
    timeZone: zone,
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
    hourCycle: "h23",
  })
    .format(new Date(time))
    .replace(" ", "T");
}
export const today = (zone: string) =>
  wall(new Date().toISOString(), zone).slice(0, 10);
export function stamp(time: string, zone: string) {
  const s = wall(time, zone);
  return dateLabel(s.slice(0, 10)) + " · " + s.slice(11);
}
export function deadline(i: Issue) {
  switch (i.status) {
    case "planned":
    case "accepting_ads":
      return i.intake;
    case "layout_in_progress":
      return i.layout || i.proof;
    case "proofing":
      return i.proof;
    default:
      return null;
  }
}
const path = (id: string) => "publications/" + id + "/schedules";
export const planning = {
  async publications() {
    const items: Publication[] = [];
    let cursor = "";
    do {
      const page = await api.list<Publication>("publications", "", cursor);
      items.push(...page.items);
      cursor = page.nextCursor;
    } while (cursor);
    return items;
  },
  schedule: (id: string) => call<Schedule>(path(id)),
  saveSchedule: (id: string, s: Schedule) => call<Schedule>(path(id), s, "PUT"),
  generate: (id: string, input: Schema["Generation"]) =>
    call<Schema["Generated"]>(path(id) + "/generate", input),
  async month(publicationId: string, from: string, to: string) {
    const items: Issue[] = [];
    let cursor = "";
    do {
      const page = await call<{ items: Issue[]; nextCursor: string }>(
        "issues?" + new URLSearchParams({ publicationId, from, to, cursor }),
      );
      items.push(...page.items);
      cursor = page.nextCursor;
    } while (cursor);
    return { items };
  },
  async deadlines(publicationId: string, from: string, to: string) {
    const items: Issue[] = [];
    let cursor = "";
    do {
      const result = await call<{ items: Issue[]; nextCursor: string }>(
        "issues?" +
          new URLSearchParams({
            publicationId,
            from,
            to,
            cursor,
            basis: "deadline",
          }),
      );
      items.push(...result.items);
      cursor = result.nextCursor;
    } while (cursor);
    return items;
  },
  detail: (id: string) => call<Schema["IssueDetail"]>("issues/" + id),
  save: (id: string, input: Schema["IssueInput"]) =>
    call<Issue>(id ? "issues/" + id : "issues", input, id ? "PUT" : "POST"),
  change: (id: string, input: Schema["Transition"]) =>
    call<Issue>("issues/" + id + "/status", input),
};

export type MonthlyIssue = Schema["MonthlyIssue"];
export type Sale = Schema["MonthlySale"];
export const reportMonth = (publicationId: string, month: string) =>
  call<Schema["MonthlyReport"]>(
    "reports/month?" + new URLSearchParams({ publicationId, month }),
  );
export function timing(
  i: Pick<MonthlyIssue, "released" | "today" | "date" | "status">,
) {
  if (i.status === "cancelled") return "cancelled";
  if (i.released) return i.released > i.date ? "late" : "onTime";
  if (i.status === "archived" || i.status === "published") return "unknown";
  return i.today > i.date ? "overdue" : "pending";
}
export function summarize(rows: Sale[]) {
  const sums = new Map<
    string,
    { currency: string; scale: number; amount: bigint }
  >();
  let paid = 0,
    free = 0;
  for (const r of rows) {
    paid += r.paid;
    free += r.free;
    if (!r.paid) continue;
    const key = r.currency + ":" + r.scale;
    const sum = sums.get(key) ?? {
      currency: r.currency,
      scale: r.scale,
      amount: 0n,
    };
    sum.amount += BigInt(r.amount);
    sums.set(key, sum);
  }
  return { paid, free, sums: [...sums.values()] };
}
