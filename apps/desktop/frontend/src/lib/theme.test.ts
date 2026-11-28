import { describe, expect, it } from "vitest";
import { isDark, resolveTheme, THEMES } from "./theme";

describe("resolveTheme", () => {
  it("returns an explicit theme as-is", () => {
    expect(resolveTheme("sunset", true)).toBe("sunset");
  });

  it("resolves system dark to graphite", () => {
    expect(resolveTheme("system", true)).toBe("graphite");
  });

  it("resolves system light to cream", () => {
    expect(resolveTheme("system", false)).toBe("cream");
  });

  it("marks the three dark themes", () => {
    expect(THEMES.filter(isDark)).toEqual(["dark", "ink", "graphite"]);
  });
});
