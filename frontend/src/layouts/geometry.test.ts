import { it, expect } from "vitest";
import { collision, freePosition } from "./geometry";
const page = { width: 100, height: 100, margin: 10 };
const a = { x: 10, y: 10, width: 40, height: 40 };
it("fills the usable area in rows without overlapping", () => {
  const items = [a];
  for (const point of [
    { x: 50, y: 10 },
    { x: 10, y: 50 },
    { x: 50, y: 50 },
  ]) {
    expect(freePosition(page, items, 40, 40)).toEqual(point);
    items.push({ ...a, ...point });
  }
  expect(collision(items)).toBe(false);
  expect(freePosition(page, items, 40, 40)).toBeUndefined();
  expect(collision([...items, { ...a, x: 49 }])).toBe(true);
});
it("supports full page artwork and rejects oversized artwork", () => {
  expect(freePosition(page, [], 100, 100)).toEqual({ x: 0, y: 0 });
  expect(freePosition(page, [], 101, 50)).toBeUndefined();
});

import { effectivePpi, printArea } from "./geometry";
it("accounts for edge bleed and fit when measuring source resolution", () => {
  const d = { width: 254, height: 300, bleed: 3 };
  const e = { x: 0, y: 20, width: 254, height: 127 };
  expect(printArea(d, e)).toEqual(e);
  expect(printArea(d, { ...e, cover: true })).toEqual({
    x: -3,
    y: 20,
    width: 260,
    height: 127,
  });
  const size = { width: 1500, height: 1500 };
  expect(effectivePpi(size, e, true)).toBe(150);
  expect(effectivePpi(size, e, false)).toBe(300);
});
