import { it, expect } from "vitest";
import { expand, indexFor } from "./design";
it("chooses masters without changing page numbers", () => {
  expect(indexFor({ number: 1, elements: [] }, 1)).toBe(0);
  expect(indexFor({ number: 4, elements: [] }, 8)).toBe(1);
  expect(indexFor({ number: 8, elements: [] }, 8)).toBe(2);
  expect(indexFor({ number: 1, master: "none", elements: [] }, 8)).toBe(-1);
  expect(
    expand("{issue} {date} {page}/{pages}", "№6", "2026-03-04", 8, 8),
  ).toBe("№6 04.03.2026 8/8");
});
