using TypeSpec.Http;
namespace PressDesk;
model Credentials {
  email: string;
  password: string;
}
model Setup extends Credentials {
  name: string;
  code: string;
}
@route("/auth")
interface Authentication {
  @useAuth(NoAuth)
  @get
  @route("setup")
  setupStatus():
    | {
        required: boolean;
      }
    | Failure;
  @useAuth(NoAuth)
  @post
  @route("setup")
  initialize(...Write, @body body: Setup): OK | Failure;
  @useAuth(NoAuth)
  @post
  @route("login")
  login(...Write, @body body: Credentials): OK | Failure;
  @post @route("logout") logout(...Write, @body body: {}): OK | Failure;
  @get @route("me") me(): Member | Failure;
  @post @route("password") changePassword(
    ...Write,
    @body body: {
      current: string;
      password: string;
    },
  ): OK | Failure;
}
