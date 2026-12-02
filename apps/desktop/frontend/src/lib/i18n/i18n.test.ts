import { describe, expect, it } from "vitest";
import { enUS } from "./en-US";
import { translate, translateCode } from "./index";
import { zhCN } from "./zh-CN";
import { formatCompactNumber, formatRelativeTime } from "../format";

const sources = import.meta.glob("/src/**/*.{ts,tsx}", {
  query: "?raw",
  import: "default",
  eager: true,
}) as Record<string, string>;

function sourceFiles(): [string, string][] {
  return Object.entries(sources).filter(
    ([file]) =>
      !file.includes(".test.") && !file.includes("/lib/i18n/"),
  );
}

describe("i18n", () => {
  it("has no hardcoded CJK text outside the dictionaries", () => {
    const offenders: string[] = [];
    for (const [file, body] of sourceFiles()) {
      if (/[一-鿿]/.test(body)) {
        offenders.push(file);
      }
    }
    expect(offenders).toEqual([]);
  });

  it("keeps both dictionaries in sync", () => {
    expect(Object.keys(enUS).sort()).toEqual(Object.keys(zhCN).sort());
  });

  it("uses every literal translation key", () => {
    const missing = new Set<string>();
    for (const [, body] of sourceFiles()) {
      for (const match of body.matchAll(/\bt\("([^"]+)"/g)) {
        const key = match[1];
        if (!(key in zhCN) || !(key in enUS)) missing.add(key);
      }
    }
    expect([...missing]).toEqual([]);
  });

  it("interpolates and falls back", () => {
    expect(translate("en-US", "common.loading")).toBe("Loading…");
    expect(translate("en-US", "chat.route.delegate", { targets: "Alice" })).toBe(
      "Lead → Alice",
    );
    expect(translate("zh-CN", "missing.key")).toBe("missing.key");
  });

  it("translates backend codes and keeps legacy text", () => {
    expect(translateCode("zh-CN", "chat.routeReason", "reroute_requested")).toBe(
      "换人回答",
    );
    expect(
      translateCode("en-US", "chat.routeReason", "reroute_requested"),
    ).not.toBe("换人回答");
    // Rows persisted before codes existed carry raw text; it is shown as-is.
    expect(translateCode("en-US", "chat.routeReason", "换人回答")).toBe(
      "换人回答",
    );
    // Unknown future codes degrade to the raw value instead of a missing key.
    expect(translateCode("en-US", "chat.backendError", "unknown_code")).toBe(
      "unknown_code",
    );
  });

  it("formats numbers and relative times per locale", () => {
    expect(formatCompactNumber(1500, "en-US")).toBe("1.5k");
    expect(formatCompactNumber(1500, "zh-CN")).toBe("1.5k");
    const justNow = formatRelativeTime(
      new Date().toISOString(),
      "en-US",
      (key) => translate("en-US", key),
    );
    expect(justNow).toBe("just now");
  });
});
