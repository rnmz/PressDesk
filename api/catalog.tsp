using TypeSpec.Http;
namespace PressDesk;
model Size {
  @maxLength(32) code: string;
  @maxLength(120) name: string;
  @minValue(1) @maxValue(2000) width: int32;
  @minValue(1) @maxValue(2000) height: int32;
}
model BlockFields extends Size {
  @maxLength(1500) description: string;
  start: string;
  end: string;
  active: boolean;
}
model Price {
  /** Exact decimal amount in major units, no grouping separators. */
  amount: string;

  currency: string;

  /** Inclusive local YYYY-MM-DD. */
  effective: string;

  @minLength(1) @maxLength(500) reason: string;
}
model Tariff extends Price {
  ...Size;
  id: string;
  blockId: string;
  revision: int32;
  author: string;
  created: utcDateTime;
}
model PriceRevision extends Tariff {
  /** Inclusive end before the next price in this currency, independent of block availability. */
  through: string | null;

  superseded: boolean;
}
model TariffInput extends Price {
  version: int32;
}
model BlockInput extends BlockFields {
  version: int32;

  /** Creation only. Requires tariffs.manage. */
  initial?: Price;
}
model Block extends BlockFields {
  ...Resource;
  publicationId: string;
  available: boolean;
  tariff: Tariff | null;
  nextTariff: Tariff | null;
}
@route("/publications/{publicationId}/block-types")
interface Blocks {
  @get list(
    @path publicationId: string,
    ...StatusQuery,
    @query date?: string,
    @query available?: boolean,
  ): Page<Block> | Failure;
  @get @route("{id}") detail(
    @path publicationId: string,
    @path id: string,
    @query date?: string,
  ): Block | Failure;
  @post create(...Write, @path publicationId: string, @body data: BlockInput):
    | Saved
    | Failure;
  @put @route("{id}") update(
    ...Write,
    @path publicationId: string,
    @path id: string,
    @body data: BlockInput,
  ): Saved | Failure;
  @get @route("{id}/tariffs") history(
    @path publicationId: string,
    @path id: string,
    @query cursor?: string,
    @query currency?: string,
  ): Page<PriceRevision> | Failure;
  @post @route("{id}/tariffs") price(
    ...Write,
    @path publicationId: string,
    @path id: string,
    @body data: TariffInput,
  ): Tariff | Failure;
}
