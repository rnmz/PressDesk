using TypeSpec.Http;
namespace PressDesk;
model Settings {
  name: string;
  description: string;
  currency: string;
  timezone: string;
  active: boolean;
  @minValue(50) @maxValue(2000) width: int32;
  @minValue(50) @maxValue(2000) height: int32;
  @minValue(0) margin: int32;
  @minValue(1) @maxValue(1000) pages: int32;
  @minValue(0) @maxValue(30) bleed: int32;
  @maxLength(16) prefix: string;
}
model Publication extends Settings {
  ...Resource;
}
model PublicationInput extends Settings {
  version?: int32;
}
@get @route("/publications") op publications(...StatusQuery):
  | Page<Publication>
  | Failure;
@post @route("/publications") op addPublication(
  ...Write,
  @body body: PublicationInput,
): Saved | Failure;
@put @route("/publications/{id}") op editPublication(
  ...Write,
  @path id: string,
  @body body: PublicationInput,
): Saved | Failure;
