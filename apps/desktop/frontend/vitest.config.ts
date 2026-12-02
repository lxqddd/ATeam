import { defineConfig } from "vitest/config";
import react from "@vitejs/plugin-react";

export default defineConfig({
  plugins: [react()],
  test: {
    environment: "jsdom",
    globals: true,
    setupFiles: ["./src/test-setup.ts"],
    coverage: {
      provider: "v8",
      reporter: ["text", "text-summary"],
      include: ["src/**/*.{ts,tsx}"],
      exclude: [
        "src/**/*.test.{ts,tsx}",
        "src/test-setup.ts",
        "src/vite-env.d.ts",
      ],
      // Baseline measured on 2026-12-02 with 28 test files / 115 tests;
      // raised after adding the event pipeline and GroupRow tests.
      // Thresholds sit at the baseline so coverage cannot regress silently.
      thresholds: {
        statements: 72.5,
        branches: 65.16,
        functions: 67.32,
        lines: 74.39,
      },
    },
  },
});
