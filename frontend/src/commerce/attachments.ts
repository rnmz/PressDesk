import { call, upload, type Schema } from "../api";

export async function uploadAttachment(
  orderId: string,
  adId: string,
  file: File,
) {
  const path = `orders/${orderId}/ads/${adId}/attachments`;
  try {
    await upload<Schema["AdAttachment"]>(
      path + "?filename=" + encodeURIComponent(file.name),
      file,
    );
  } catch (error) {
    // A response can be lost after the server has stored the file.
    // Check the stored checksum before offering another upload.
    try {
      if (globalThis.crypto?.subtle) {
        const digest = await crypto.subtle.digest(
          "SHA-256",
          await file.arrayBuffer(),
        );
        const hash = Array.from(new Uint8Array(digest), (b) =>
          b.toString(16).padStart(2, "0"),
        ).join("");
        const stored = await call<Schema["AdAttachment"][]>(path);
        if (
          stored.some(
            (f) =>
              f.fileName === file.name &&
              f.size === file.size &&
              f.sha256 === hash,
          )
        )
          return;
      }
    } catch {
      // Keep the file queued when reconciliation is unavailable.
    }
    throw error;
  }
}
