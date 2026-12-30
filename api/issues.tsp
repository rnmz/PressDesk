using TypeSpec.Http;
namespace PressDesk;
model Cutoff {
  @minValue(0) @maxValue(365) days: int32;
  clock: string;
}
model Schedule {
  version: int32;
  frequency: "manual" | "daily" | "weekly" | "monthly";
  start: string;
  end: string;
  weekdays: int32[];
  day: int32;
  skip: string[];
  extra: string[];
  intake: Cutoff;
  layout: Cutoff | null;
  proof: Cutoff | null;
}
model Generation {
  from: string;
  to: string;
  version: int32;
  preview: boolean;
}
model Generated {
  dates: string[];
  skipped: int32;
  created: int32;
}
@route("/publications/{publicationId}/schedules")
interface Planning {
  @get read(@path publicationId: string): Schedule | Failure;
  @put save(...Write, @path publicationId: string, @body data: Schedule):
    | Schedule
    | Failure;
  @post @route("generate") generate(
    ...Write,
    @path publicationId: string,
    @body data: Generation,
  ): Generated | Failure;
}
alias Stage =
  | "planned"
  | "accepting_ads"
  | "layout_in_progress"
  | "proofing"
  | "approved_for_print"
  | "exported"
  | "published"
  | "cancelled"
  | "archived";
model Edition {
  date: string;
  number: int32;
  pages: int32;
}
model IssueInput extends Edition {
  publicationId: string;
  version: int32;

  /** Local YYYY-MM-DDTHH:mm. Empty string clears an optional deadline. */
  intake: string;

  layout: string;
  proof: string;
}
model Issue extends Edition {
  ...Resource;
  publicationId: string;
  prefix: string;
  timezone: string;
  intake: utcDateTime;
  layout: utcDateTime | null;
  proof: utcDateTime | null;
  status: Stage;
  generated: boolean;
}
model Transition {
  version: int32;
  status: Stage;
  reason: string;
}
model StatusEvent {
  status: Stage;
  reason: string;
  actor: string;
  time: utcDateTime;
}
model IssueDetail {
  issue: Issue;
  history: StatusEvent[];
  next: Stage[];
  editable: boolean;
    printReadiness: PrintReadiness;
}
  model PrintReadiness {
    pendingPlacements: int32;
    unconfirmedPlacements: int32;
  }
@get @route("/issues") op issues(
  @query publicationId: string,
  @query from: string,
  @query to: string,
  @query cursor?: string,
  @query status?: Stage,

  /** Filter by release date (default) or any local cutoff date. */
  @query basis?: "release" | "deadline",
): Page<Issue> | Failure;
@get @route("/issues/{id}") op detail(@path id: string): IssueDetail | Failure;
@post @route("/issues") op createIssue(...Write, @body data: IssueInput):
  | Issue
  | Failure;
@put @route("/issues/{id}") op updateIssue(
  ...Write,
  @path id: string,
  @body data: IssueInput,
): Issue | Failure;
@post @route("/issues/{id}/status") op changeStage(
  ...Write,
  @path id: string,
  @body data: Transition,
): Issue | Failure;

model IssueCost {currency:string; scale:int32; amount:string; version:int32;}
@put @route("/issues/{id}/cost") op issueCost(...Write,@path id:string,@body data:IssueCost): IssueCost | Failure;
model MonthlyIssue {
  deadline: string | null;
  pending: int32;
  currency: string;
  costs: IssueCost[];
  id: string;
  date: string;
  prefix: string;
  number: int32;
  status: Issue.status::type;
  pages: int32;
  released: string | null;
  today: string;
}
model MonthlySale {
  issue: string;
  actor: string;
  seller: string;
  block: string;
  currency: string;
  scale: int32;
  paid: int32;
  free: int32;
  amount: string;
}
model OrderDebt {id:string;number:string;currency:string;scale:int32;amount:string;}
model MonthlyReport {
  debts: OrderDebt[];
  issues: MonthlyIssue[];
  sales: MonthlySale[];
}
@get @route("/reports/month") op monthReport(
  @query publicationId: string,
  @query month: string,
): MonthlyReport | Failure;
