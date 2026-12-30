type Box = { x: number; y: number; width: number; height: number };
export function overlaps(a: Box, b: Box) {
  return (
    a.x < b.x + b.width &&
    b.x < a.x + a.width &&
    a.y < b.y + b.height &&
    b.y < a.y + a.height
  );
}
export function collision(items: Box[]) {
  return items.some((a, i) => items.some((b, j) => j > i && overlaps(a, b)));
}
// Sweep the top margin and bottom edges. For each row, skip occupied intervals.
export function freePosition(
  page: { width: number; height: number; margin: number },
  items: Box[],
  width: number,
  height: number,
) {
  const sorted = [...items].sort((a, b) => a.x - b.x);
  for (const margin of new Set([page.margin, 0])) {
    const ys = [
      margin,
      ...items.map((b) => b.y + b.height).filter((y) => y > margin),
    ].sort((a, b) => a - b);
    for (const y of ys) {
      if (y + height > page.height - margin) break;
      let x = margin;
      for (const b of sorted) {
        if (b.y >= y + height || y >= b.y + b.height) continue;
        if (x + width <= b.x) break;
        x = Math.max(x, b.x + b.width);
      }
      if (x + width <= page.width - margin) return { x, y };
    }
  }
}

export function printArea(
  d: { width: number; height: number; bleed: number },
  e: Box & { cover?: boolean },
) {
  const b = e.cover ? d.bleed : 0;
  const left = e.x === 0 ? b : 0,
    top = e.y === 0 ? b : 0;
  return {
    x: e.x - left,
    y: e.y - top,
    width: e.width + left + (e.x + e.width === d.width ? b : 0),
    height: e.height + top + (e.y + e.height === d.height ? b : 0),
  };
}
export function effectivePpi(
  size: { width: number; height: number },
  frame: Box,
  cover: boolean,
) {
  const x = (size.width * 25.4) / frame.width,
    y = (size.height * 25.4) / frame.height;
  return Math.floor((cover ? Math.min(x, y) : Math.max(x, y)) + 1e-8);
}
