export type Status = "ready" | "offline" | "database";
async function probe(path: "health" | "ready") {
  try {
    const res = await fetch("/api/v1/" + path, {
      cache: "no-store",
      signal: AbortSignal.timeout(4000),
    });
    const data: unknown = await res.json();
    if (
      res.ok &&
      data &&
      typeof data === "object" &&
      "status" in data &&
      data.status === "ok"
    )
      return "ok";
    if (
      res.status === 503 &&
      data &&
      typeof data === "object" &&
      "error" in data &&
      data.error &&
      typeof data.error === "object" &&
      "code" in data.error &&
      data.error.code === "DATABASE_UNAVAILABLE"
    )
      return "database";
  } catch {
    return "offline";
  }
  return "offline";
}
export async function inspect(): Promise<Status> {
  if ((await probe("health")) !== "ok") return "offline";
  const result = await probe("ready");
  return result === "ok" ? "ready" : result;
}
