import { it, expect } from "vitest";
import {
  intakeOpen,
  wall,
  shift,
  deadline,
  deadlineProblem,
  type Issue,
} from "./service";
it("identifies the specific deadline that violates the preparation order", () => {
  const date = "2026-12-31";
  const values = {
    intake: "2026-12-30T17:00",
    layout: "2026-12-27T14:23",
    proof: "2026-12-27T14:23",
  };
  expect(deadlineProblem(date, values)).toEqual({
    field: "layout",
    previous: "intake",
  });
  expect(
    deadlineProblem(date, { ...values, layout: "", proof: "2026-12-29T10:00" }),
  ).toEqual({ field: "proof", previous: "intake" });
  expect(
    deadlineProblem(date, { ...values, layout: "", proof: "2027-01-01T10:00" })
      ?.field,
  ).toBe("proof");
  expect(
    deadlineProblem(date, { ...values, layout: "", proof: "" }),
  ).toBeNull();
});
it("displays the publication day independent of browser timezone", () => {
  expect(wall("2028-02-29T22:05:00Z", "Europe/Moscow")).toBe(
    "2028-03-01T01:05",
  );
  expect(shift("2028-03-01", -1)).toBe("2028-02-29");
  expect(shift("2029-01-01", -1)).toBe("2028-12-31");
});
it("uses the current production stage for the next cutoff", () => {
  const i: Issue = {
    id: "a",
    publicationId: "p",
    version: 1,
    timezone: "UTC",
    date: "2029-01-01",
    number: 1,
    prefix: "",
    pages: 8,
    generated: false,
    status: "planned",
    intake: "2028-12-30T16:00Z",
    layout: null,
    proof: "2028-12-31T14:00Z",
  };
  expect(deadline(i)).toBe(i.intake);
  expect(deadline({ ...i, status: "layout_in_progress" })).toBe(i.proof);
  expect(deadline({ ...i, status: "cancelled" })).toBeNull();
  expect(deadline({ ...i, status: "published" })).toBeNull();
});

it("only offers open issues strictly before the UTC cutoff", () => {
  const issue = {
    status: "accepting_ads",
    intake: "2028-03-01T01:00:00+03:00",
  } as const;
  const now = Date.parse("2028-02-29T22:00:00Z");
  expect(intakeOpen(issue, now - 1)).toBe(true);
  expect(intakeOpen(issue, now)).toBe(false);
  for (const status of ["planned", "layout_in_progress", "archived"] as const)
    expect(intakeOpen({ ...issue, status }, now - 1)).toBe(false);
});
