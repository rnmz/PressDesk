using TypeSpec.Http;
namespace PressDesk;
alias Permission =
  | "users.manage"
  | "roles.manage"
  | "publications.read"
  | "publications.manage"
  | "issues.manage"
  | "customers.read"
  | "customers.manage"
  | "catalog.read"
  | "blocks.manage"
  | "tariffs.manage"
  | "orders.read"
  | "orders.manage"
  | "payments.read"
  | "payments.manage"
  | "audit.read";
model Resource {
  id: string;
  version: int32;
}
model Person {
  name: string;
  email: string;
  active: boolean;
  roles: string[];
}
model Member extends Person {
  ...Resource;
  permissions: Permission[];
}
model UserInput extends Person {
  password?: string;
  version?: int32;
}
model RoleInput {
  name: string;
  permissions: Permission[];
  version?: int32;
}
model Role extends Resource {
  name: string;
  permissions: Permission[];
}
model Event {
  id: string;
  actor: string;
  name: string;
  action: string;
  entity: string;
  request: string;
  time: string;
  changes: {
    before: Record<unknown> | null;
    after: Record<unknown> | null;
  };
}
@get @route("/permissions") op permissions(): Page<Permission> | Failure;
@get @route("/users") op users(...StatusQuery): Page<Member> | Failure;
@post @route("/users") op addUser(...Write, @body body: UserInput):
  | Saved
  | Failure;
@put @route("/users/{id}") op editUser(
  ...Write,
  @path id: string,
  @body body: UserInput,
): Saved | Failure;
@get @route("/roles") op roles(...Query): Page<Role> | Failure;
@post @route("/roles") op addRole(...Write, @body body: RoleInput):
  | Saved
  | Failure;
@put @route("/roles/{id}") op editRole(
  ...Write,
  @path id: string,
  @body body: RoleInput,
): Saved | Failure;
@get @route("/audit") op audit(...Query): Page<Event> | Failure;
