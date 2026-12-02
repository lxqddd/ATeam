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
      // Baseline measured on 2026-12-02 with 26 test files / 99 tests.
      // Thresholds sit at the baseline so coverage cannot regress silently.
      thresholds: {
        statements: 67.45,
        branches: 60.61,
        functions: 62.34,
        lines: 69.61,
      },
    },
  },
});
