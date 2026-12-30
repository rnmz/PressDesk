import { it, expect } from "vitest";
import { allocationLimit } from "./service";
it("caps allocations at both the target and the available receipt", () => {
  expect(allocationLimit("2000", "400")).toBe(400n);
  expect(allocationLimit("100", "400")).toBe(100n);
  expect(allocationLimit("100", null)).toBe(100n);
  expect(allocationLimit("9007199254740994", "9007199254740993")).toBe(
    9007199254740993n,
  );
});
