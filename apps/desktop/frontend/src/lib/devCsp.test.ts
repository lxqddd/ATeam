import { describe, expect, it } from "vitest";
import { devContentSecurityPolicy } from "./devCsp";

describe("devContentSecurityPolicy", () => {
  it("allows the local Vite dev server without opening remote content", () => {
    const policy = devContentSecurityPolicy(9256);

    for (const want of [
      "default-src 'self'",
      "script-src 'self' 'unsafe-inline'",
      "style-src 'self' 'unsafe-inline'",
      "img-src 'self' data:",
      "font-src 'self' data:",
      "connect-src 'self' ws://127.0.0.1:9256 ws://localhost:9256",
      "object-src 'none'",
      "base-uri 'self'",
      "form-action 'none'",
      "frame-ancestors 'none'",
    ]) {
      expect(policy).toContain(want);
    }
    expect(policy).not.toContain("unsafe-eval");
    expect(policy).not.toMatch(/https?:\/\//);
    expect(policy).not.toContain("ws://*");
  });
});
