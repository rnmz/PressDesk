import "@typespec/http";
import "./auth.tsp";
import "./issues.tsp";
import "./layouts.tsp";
import "./customers.tsp";
import "./catalog.tsp";
import "./orders.tsp";
import "./payments.tsp";
import "./admin.tsp";
import "./publications.tsp";
using TypeSpec.Http;
@useAuth(ApiKeyAuth<ApiKeyLocation.cookie, "pressdesk">)
@service(#{ title: "PressDesk" })
@route("/api/v1")
namespace PressDesk;
model OK {
  status: "ok";
}
@error
model Failure {
  @statusCode status: 400 | 401 | 403 | 404 | 405 | 409 | 429 | 500 | 503;
  error: {
    code:
      | "VALIDATION_ERROR"
      | "UNAUTHORIZED"
      | "FORBIDDEN"
      | "METHOD_NOT_ALLOWED"
      | "PRICE_INVALID"
      | "BLOCK_SIZE_INVALID"
      | "BACKDATED_PRICE"
      | "PAYMENT_ORDER_INELIGIBLE"
      | "PAYMENT_EXCEEDS_BALANCE"
      | "PAYMENT_EXCEEDS_AVAILABLE"
      | "PAYMENT_TARGET_EXCEEDED"
      | "PAYMENT_RELEASE_EXCEEDED"
      | "PAYMENT_REVERSAL_UNAVAILABLE"
      | "ORDER_HAS_PAYMENTS"
      | "ORDER_HAS_PUBLISHED"
      | "PLACEMENT_ISSUE_LOCKED"
      | "FRAME_MISSING"
      | "LAYOUT_PAGES_LOCKED"
      | "TARIFF_MISSING"
      | "BLOCK_UNAVAILABLE"
      | "ORDER_REQUEST_CHANGED"
      | "INTAKE_CLOSED"
      | "ORDER_UNCONFIRMED"
      | "ORDER_UNFINISHED"
      | "ISSUE_HAS_BOOKINGS"
      | "ISSUE_NOT_PRINT_READY"
      | "LAYOUT_NOT_READY"
      | "RENDERER_UNAVAILABLE"
      | "LAST_ADMIN"
      | "CONFLICT"
      | "NOT_FOUND"
      | "RATE_LIMITED"
      | "INTERNAL_ERROR"
      | "DATABASE_UNAVAILABLE";
    message: string;
    requestId: string;
  };
}
model Write {
  @header("X-PressDesk") client: "1";
}
model Query {
  @query cursor?: string;
  @query q?: string;
}
model StatusQuery {
  ...Query;
  @query state?: "all" | "active" | "inactive";
}
model Page<T> {
  items: T[];
  nextCursor: string;
}
model Saved {
  id: string;
}
@useAuth(NoAuth)
@get
@route("/health")
op health(): OK;
@useAuth(NoAuth)
@get
@route("/ready")
op ready(): OK | Failure;
