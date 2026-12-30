import { it, expect } from "vitest";
import { timing, summarize } from "./service";
it("distinguishes actual delay from overdue work and preserves archived releases", () => {
  const i = {
    date: "2026-03-10",
    today: "2026-03-11",
    status: "planned" as const,
    released: null,
  };
  expect(timing(i)).toBe("overdue");
  expect(timing({ ...i, today: i.date })).toBe("pending");
  expect(timing({ ...i, status: "cancelled" })).toBe("cancelled");
  expect(timing({ ...i, status: "archived", released: i.date })).toBe("onTime");
  expect(timing({ ...i, status: "published", released: i.today })).toBe("late");
  expect(timing({ ...i, status: "archived" })).toBe("unknown");
});
it("keeps currencies separate and exact beyond safe integer range", () => {
  const row = {
    issue: "1",
    actor: "1",
    seller: "A",
    block: "B",
    currency: "RUB",
    scale: 2,
    paid: 1,
    free: 0,
    amount: "9007199254740993",
  };
  const result = summarize([
    row,
    { ...row, amount: "2" },
    { ...row, currency: "EUR", amount: "12" },
    { ...row, paid: 0, free: 1, amount: "0" },
  ]);
  expect(result.paid).toBe(3);
  expect(result.free).toBe(1);
  expect(result.sums.map((s) => s.amount)).toEqual([9007199254740995n, 12n]);
});
