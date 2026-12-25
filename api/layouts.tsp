using TypeSpec.Http;
namespace PressDesk;

model LayoutElement {
  id: string;
  kind: "text" | "rectangle" | "line" | "ad";
  x: int32;
  y: int32;
  width: int32;
  height: int32;
  text?: string;
  fontSize?: int32;
  appearanceId?: string;
  attachmentId?: string;
}
model LayoutPage {
  number: int32;
  elements: LayoutElement[];
}
model LayoutDocument {
  schemaVersion: int32;
  width: int32;
  height: int32;
  margin: int32;
  bleed: int32;
  pages: LayoutPage[];
}
model LayoutAd {
  id: string;
  headline: string;
  body: string;
  contacts: string;
  width: int32;
  height: int32;
  attachments: AdAttachment[];
}
model LayoutExport {
  id: string;
  layoutVersion: int32;
  sha256: string;
  size: int64;
  pages: int32;
  renderer: string;
  created: utcDateTime;
  downloadUrl: string;
}
model LayoutState {
  version: int32;
  status: Stage;
  issueLabel: string;
  document: LayoutDocument;
  ads: LayoutAd[];
  problems: string[];
  exports: LayoutExport[];
  editable: boolean;
}
model LayoutSave {
  version: int32;
  document: LayoutDocument;
}
model ExportRequest {
  version: int32;
}
@route("/issues/{id}")
interface Layouts {
  @get @route("layout") read(@path id: string): LayoutState | Failure;
  @put @route("layout") save(...Write, @path id: string, @body data: LayoutSave): LayoutState | Failure;
  @post @route("exports") exportPdf(...Write, @path id: string, @body data: ExportRequest): LayoutExport | Failure;
  @get @route("exports/{exportId}/file") download(@path id: string, @path exportId: string): {
    @header contentType: "application/pdf";
    @body data: bytes;
  } | Failure;
  @get @route("layout/assets/{attachmentId}") asset(@path id: string, @path attachmentId: string): {
    @header contentType: string;
    @body data: bytes;
  } | Failure;
}
