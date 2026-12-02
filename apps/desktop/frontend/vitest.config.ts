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
      // Baseline measured on 2026-12-02 with 33 test files / 149 tests;
      // raised after adding the conversation:unread coverage.
      // Thresholds sit just under the baseline (min observed across runs)
      // so coverage cannot regress silently without failing on noise.
      thresholds: {
        statements: 79.0,
        branches: 68.9,
        functions: 76.9,
        lines: 81.5,
      },
    },
  },
});
