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
      // Baseline measured on 2026-12-02 with 33 test files / 148 tests;
      // raised after adding the lib/api binding smoke tests.
      // Thresholds sit at the baseline so coverage cannot regress silently.
      thresholds: {
        statements: 78.95,
        branches: 68.84,
        functions: 76.93,
        lines: 81.46,
      },
    },
  },
});
