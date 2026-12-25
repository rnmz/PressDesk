import { describe, expect, it } from "vitest";
import { parseMinorAmount } from "./service";

describe("payment amounts", () => {
  it("parses exact currency units with either decimal separator", () => {
    expect(parseMinorAmount("100,05", 2)).toBe(10005n);
    expect(parseMinorAmount("100", 2)).toBe(10000n);
    expect(parseMinorAmount("92233720368547758.07", 2)).toBe(
      9223372036854775807n,
    );
  });
  it("rejects invalid and overflowing amounts", () => {
    for (const value of ["", "0", "-1", "1e3", "1.001", "92233720368547758.08"])
      expect(parseMinorAmount(value, 2)).toBeUndefined();
  });
});
