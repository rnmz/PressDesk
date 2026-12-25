using TypeSpec.Http;
namespace PressDesk;
alias CustomerKind = "person" | "organization";
model CustomerFields {
  kind: CustomerKind;
  @minLength(1) @maxLength(160) name: string;
  @maxLength(240) legalName: string;
  @maxLength(40) phone: string;
  @maxLength(254) email: string;
  @maxLength(500) address: string;
  @maxLength(64) taxId: string;
  @maxLength(64) registration: string;
  @maxLength(3000) notes: string;
  @maxItems(20) tags: string[];
  active: boolean;
}
model Customer extends CustomerFields {
  ...Resource;
}
model CustomerInput extends CustomerFields {
  version: int32;

  /** Set only after the user reviews duplicate candidates. */
  acknowledge?: boolean;
}
model CustomerResult {
  customer: Customer | null;
  duplicates: Customer[];
}
@route("/customers")
interface Customers {
  @get list(...StatusQuery, @query kind?: CustomerKind):
    | Page<Customer>
    | Failure;
  @get @route("{id}") detail(@path id: string): Customer | Failure;
  @post create(...Write, @body data: CustomerInput): CustomerResult | Failure;
  @put @route("{id}") update(
    ...Write,
    @path id: string,
    @body data: CustomerInput,
  ): CustomerResult | Failure;
}
