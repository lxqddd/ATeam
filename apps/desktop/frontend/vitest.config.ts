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
      // Baseline measured on 2026-12-02 with 32 test files / 145 tests;
      // raised after adding the mark-read coalescing tests.
      // Thresholds sit at the baseline so coverage cannot regress silently.
      thresholds: {
        statements: 78.57,
        branches: 68.84,
        functions: 75.8,
        lines: 81.04,
      },
    },
  },
});
