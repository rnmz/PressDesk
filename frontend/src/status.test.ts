import { it, expect, vi, afterEach } from "vitest";
import { inspect } from "./status";
afterEach(() => {
  vi.unstubAllGlobals();
});
it.each(["ready", "offline", "database"] as const)(
  "reports %s",
  async (state) => {
    const fetch = vi
      .fn()
      .mockResolvedValueOnce(Response.json({ status: "ok" }));
    if (state === "offline") fetch.mockRejectedValueOnce(new Error());
    else if (state === "database")
      fetch.mockResolvedValueOnce(
        Response.json(
          { error: { code: "DATABASE_UNAVAILABLE" } },
          { status: 503 },
        ),
      );
    else fetch.mockResolvedValueOnce(Response.json({ status: "ok" }));
    vi.stubGlobal("fetch", fetch);
    expect(await inspect()).toBe(state);
  },
);
