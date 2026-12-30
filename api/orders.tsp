using TypeSpec.Http;
namespace PressDesk;
alias AdKind = "paid" | "free";
alias OrderStage =
  | "draft"
  | "awaiting_confirmation"
  | "confirmed"
  | "in_progress"
  | "completed"
  | "cancelled";
model AdInput {
  adId?: string;
  kind: AdKind;
  headline: string;
  body: string;
  contacts: string;
  category: string;
  freeReason: string;
  notes: string;
  publicationId: string;
  blockId: string;
  issues: string[];
}
model OrderInput {
  requestId?: string;
  version: int32;
  customerId: string;
  notes: string;
  ads: AdInput[];
}
model OrderLine {
  adId: string;
  kind: AdKind;
  headline: string;
  body: string;
  contacts: string;
  category: string;
  notes: string;
  publication: string;
  publicationId: string;
  blockId: string;
  block: string;
  width: int32;
  height: int32;
  amount: string;
  currency: string;
  scale: int32;
  freeReason: string;
  issues: OrderIssue[];
}
model OrderIssue {
  id: string;
  appearanceId: string;
  date: string;
  number: int32;
  prefix: string;
  status: AppearanceStage;
  issueStatus: Stage;
  issuePublished: boolean;
  version: int32;
  amount: string;
  currency: string;
  scale: int32;
  tariffEffective: string;
  tariffRevision: int32;
  history: AppearanceStatusEvent[];
}
alias AppearanceStage =
  | "planned"
  | "prepared"
  | "placed"
  | "proofed"
  | "cancelled"
  | "moved"
  | "published";
model AppearanceStatusEvent {
  previous: string;
  next: AppearanceStage;
  reason: string;
  actor: string;
  created: utcDateTime;
}
model AppearanceState {
  id: string;
  status: AppearanceStage;
  version: int32;
  reason: string;
  history: AppearanceStatusEvent[];
}
model CurrencyTotal {
  currency: string;
  amount: string;
  scale: int32;
}
model OrderStatusEvent {
  previous: string;
  next: OrderStage;
  reason: string;
  actor: string;
  created: utcDateTime;
}
model OrderCard {
  id: string;
  version: int32;
  number: string;
  customerId: string;
  customer: string;
  created: utcDateTime;
  operator: string;
  status: OrderStage;
  notes: string;
  currencyTotals: CurrencyTotal[];
  gross: CurrencyTotal[];
  history: OrderStatusEvent[];
  ads: OrderLine[];
}
model OrderDetail {
  attachments: Record<AdAttachment[]>;
  order: OrderCard;
  next: OrderStage[];
}
model SavedOrder extends OrderCard {
  inputAdIds: string[];
}
model OrderTransition {
  version: int32;
  status: OrderStage;
  reason: string;
}
model AppearanceTransition {
  version: int32;
  status: AppearanceStage;
  reason: string;
}
model AdAttachment {
  id: string;
  fileName: string;
  contentType: string;
  size: int64;
  sha256: string;
  created: utcDateTime;
  downloadUrl: string;
}
@route("/orders")
interface Orders {
  @get list(
    ...Query,
    @query customerId?: string,
    @query status?: OrderStage,
    @query issueId?: string,
  ): Page<OrderCard> | Failure;
  @get @route("{id}") detail(@path id: string): OrderDetail | Failure;
  @post create(...Write, @body data: OrderInput): SavedOrder | Failure;
  @put @route("{id}") update(
    ...Write,
    @path id: string,
    @body data: OrderInput,
  ): SavedOrder | Failure;
  @post @route("{id}/status") stage(
    ...Write,
    @path id: string,
    @body data: OrderTransition,
  ): OrderCard | Failure;
  @post @route("{id}/appearances/{appearanceId}/status") appearanceStage(
    ...Write,
    @path id: string,
    @path appearanceId: string,
    @body data: AppearanceTransition,
  ): AppearanceState | Failure;
  @get @route("{id}/ads/{adId}/attachments") attachments(
    @path id: string,
    @path adId: string,
  ): AdAttachment[] | Failure;
  @post @route("{id}/ads/{adId}/attachments") attach(
    ...Write,
    @path id: string,
    @path adId: string,
    @query filename: string,
    @body content: bytes,
  ): AdAttachment | Failure;
  @get @route("{id}/ads/{adId}/attachments/{attachmentId}/file") download(
    @path id: string,
    @path adId: string,
    @path attachmentId: string,
  ): bytes | Failure;
}
