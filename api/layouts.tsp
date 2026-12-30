using TypeSpec.Http;
namespace PressDesk;

model PageMaster {
  header: string;
  footer: string;
  background: string;
  logo: boolean;
}
model BlockStyle {
  name: string;
  text: string;
  size: int32;
  bold: boolean;
  accent: boolean;
}
model PublicationDesign {
  version: int32;
  font: string;
  fontName: string;
  logo: string;
  ink: string;
  accent: string;
  columns: int32;
  gap: int32;
  masters: PageMaster[];
  blocks: BlockStyle[];
}
@get @route("/publications/{id}/design") op design(
  @path id: string,
  @query version?: int32,
): PublicationDesign | Failure;
@put @route("/publications/{id}/design") op saveDesign(
  ...Write,
  @path id: string,
  @body data: PublicationDesign,
): PublicationDesign | Failure;
model LayoutElement {
  accent?: boolean;
  id: string;
  picture?: string;
  backdrop?: boolean;
  kind: "image" | "text" | "rectangle" | "line" | "ad";
  x: int32;
  y: int32;
  width: int32;
  height: int32;
  text?: string;
  fontSize?: int32;
  bold?: boolean;
  align?: "left" | "center" | "right" | "justify";
  cover?: boolean;
  appearanceId?: string;
  attachmentId?: string;
}
model LayoutPage {
  artwork?: boolean;
  master?: "first" | "inner" | "last" | "none";
  number: int32;
  elements: LayoutElement[];
}
model LayoutDocument {
  designVersion?: int32;
  number?: string;
  date?: string;
  schemaVersion: int32;
  width: int32;
  height: int32;
  margin: int32;
  bleed: int32;
  pages: LayoutPage[];
}
model LayoutAd {
  pending?: boolean;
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
  publicationId: string;
  latestDesign: int32;
  design?: PublicationDesign;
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
  draftRevision?: int32;
  version: int32;
  document: LayoutDocument;
}
model ExportRequest {
  version: int32;
}
@route("/issues/{id}")
interface Layouts {
  @get @route("layout") read(@path id: string): LayoutState | Failure;
  @put @route("layout") save(
    ...Write,
    @path id: string,
    @body data: LayoutSave,
  ): LayoutState | Failure;
  @post @route("layout/proof") proof(
    ...Write,
    @path id: string,
    @body data: {
      version: int32;
      page: int32;
    },
  ):
    | {
        @header contentType: "application/pdf";
        @body data: bytes;
      }
    | Failure;
  @post @route("exports") exportPdf(
    ...Write,
    @path id: string,
    @body data: ExportRequest,
  ): LayoutExport | Failure;
  @get @route("exports/{exportId}/file") download(
    @path id: string,
    @path exportId: string,
  ):
    | {
        @header contentType: "application/pdf";
        @body data: bytes;
      }
    | Failure;
  @get @route("layout/assets/{attachmentId}") asset(
    @path id: string,
    @path attachmentId: string,
  ):
    | {
        @header contentType: string;
        @body data: bytes;
      }
    | Failure;
}

model LayoutRevision {version:int32; author:string; created:string;}
model Recovery {base:int32;revision:int32;document?:LayoutDocument;}
@get @route("/issues/{id}/layout/history") op revisions(@path id:string):LayoutRevision[] | Failure;
@get @route("/issues/{id}/layout/history/{version}") op snapshot(@path id:string,@path version:int32):LayoutDocument | Failure;
@get @route("/issues/{id}/layout/draft") op recovery(@path id:string):Recovery | Failure;
@put @route("/issues/{id}/layout/draft") op autosave(...Write,@path id:string,@body data:Recovery):Recovery | Failure;
