import { defineConfig } from "@playwright/test";
export default defineConfig({
  testDir: "e2e",
  testMatch: "**/*.pw.ts",
  timeout: 45000,
  reporter: "list",
});
