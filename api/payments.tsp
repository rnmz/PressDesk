using TypeSpec.Http;
namespace PressDesk;
alias PaymentMethod = "cash" | "card" | "bank";
alias PaymentAction = "allocate" | "release" | "refund" | "reverse";
alias PaymentTarget = "order" | "ad" | "appearance";
model ReceiptInput {
  requestId: string;
  orderId: string;
  currency: string;
  amount: string;
  method: PaymentMethod;
}
model PaymentCommand {
  requestId: string;
  kind: PaymentAction;
  amount: string;
  target: PaymentTarget | "";
  targetId: string;
  reason: string;
}
model PaymentEvent {
  id: string;
  kind: PaymentAction;
  amount: string;
  target: PaymentTarget | "";
  targetId: string;
  targetLabel: string;
  reason: string;
  actor: string;
  created: utcDateTime;
}
model Payment {
  id: string;
  orderId: string;
  orderNumber: string;
  customerId: string;
  customer: string;
  currency: string;
  scale: int32;
  amount: string;
  refunded: string;
  allocated: string;
  available: string;
  method: PaymentMethod;
  created: utcDateTime;
  events: PaymentEvent[];
}
model PaymentBalance {
  currency: string;
  scale: int32;
  total: string;
  received: string;
  allocated: string;
  outstanding: string;
}
model PaymentOrder {
  id: string;
  number: string;
  customer: string;
  eligible: boolean;
}
model AllocationTarget {
  /** Remaining minor units for an ad or placement. Order uses the payment balance. */
  capacity: string | null;
  kind: PaymentTarget;
  id: string;
  label: string;
}
@get
@route("/payments/orders")
op paymentOrders(...Query): Page<PaymentOrder> | Failure;
@get
@route("/payments/orders/{id}")
op paymentOrder(@path id: string): PaymentOrder | Failure;
@get
@route("/payments/orders/{id}/targets")
op paymentTargets(
  @path id: string,
  @query currency: string,
  @query q?: string,
  @query cursor?: string,
): Page<AllocationTarget> | Failure;
@route("/payments")
interface Payments {
  @get list(
    @query orderId?: string,
    @query customerId?: string,
    @query cursor?: string,
  ): Page<Payment> | Failure;
  @post receive(...Write, @body body: ReceiptInput): Payment | Failure;
  @get @route("{id}") detail(@path id: string): Payment | Failure;
  @post @route("{id}/events") apply(
    ...Write,
    @path id: string,
    @body body: PaymentCommand,
  ): Payment | Failure;
}
@get
@route("/orders/{id}/payment-balance")
op orderPaymentBalance(@path id: string): PaymentBalance[] | Failure;
@get
@route("/customers/{id}/payment-balances")
op customerPaymentBalances(@path id: string): PaymentBalance[] | Failure;
