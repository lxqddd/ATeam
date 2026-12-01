import { describe, expect, it } from "vitest";
import { currentStepText } from "./activity";
import type { ToolCallPair } from "./toolParts";

function t(key: string, params?: Record<string, string | number>): string {
  return params ? `${key}:${JSON.stringify(params)}` : key;
}

function callPair(name: string, done: boolean): ToolCallPair {
  return {
    call: { type: "toolCall", id: name, name },
    result: done ? { type: "toolResult", id: name } : undefined,
  };
}

describe("currentStepText", () => {
  it("names the tool of the latest running call", () => {
    const steps = [
      { kind: "thinking" as const, text: "plan" },
      { kind: "call" as const, pair: callPair("bash", false) },
    ];
    expect(currentStepText(t, steps, false)).toBe(
      'transcript.current.tool:{"name":"bash"}',
    );
  });

  it("reports thinking when only thinking happened and no text exists", () => {
    const steps = [{ kind: "thinking" as const, text: "plan" }];
    expect(currentStepText(t, steps, false)).toBe(
      "transcript.current.thinking",
    );
  });

  it("reports waiting when there are no steps and no text", () => {
    expect(currentStepText(t, [], false)).toBe("transcript.waiting");
  });

  it("reports composing text once the reply has text", () => {
    const steps = [{ kind: "call" as const, pair: callPair("bash", true) }];
    expect(currentStepText(t, steps, true)).toBe("transcript.current.text");
  });
});
