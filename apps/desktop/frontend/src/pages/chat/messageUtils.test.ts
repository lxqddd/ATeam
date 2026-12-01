import { describe, expect, it } from "vitest";
import type { Message } from "../../../bindings/github.com/lxqddd/ATeam/internal/chat/models";
import {
  agentDisplayName,
  errorText,
  LEAD_AGENT_ID,
  parseTimestamp,
  thinkingFromMessage,
  toMessage,
  toolPartsFromMessage,
  upsert,
} from "./messageUtils";

function message(overrides: Partial<Message> = {}): Message {
  return {
    id: "m1",
    conversationId: "c1",
    role: "agent",
    content: "",
    status: "done",
    seq: 1,
    createdAt: "2026-01-01T00:00:00Z",
    ...overrides,
  };
}

describe("errorText", () => {
  it("uses the message of an Error", () => {
    expect(errorText(new Error("boom"))).toBe("boom");
  });

  it("stringifies non-Error values", () => {
    expect(errorText("plain")).toBe("plain");
    expect(errorText(42)).toBe("42");
  });
});

describe("parseTimestamp", () => {
  it("returns undefined for missing or invalid values", () => {
    expect(parseTimestamp()).toBeUndefined();
    expect(parseTimestamp("")).toBeUndefined();
    expect(parseTimestamp("not-a-date")).toBeUndefined();
  });

  it("parses a valid ISO timestamp", () => {
    expect(parseTimestamp("2026-01-01T00:00:00Z")).toBe(
      Date.parse("2026-01-01T00:00:00Z"),
    );
  });
});

describe("toMessage", () => {
  it("maps a payload and fills defaults", () => {
    const mapped = toMessage(
      { id: "m1", role: "user", content: "hi", status: "done" },
      "c1",
    );
    expect(mapped).toEqual({
      id: "m1",
      conversationId: "c1",
      role: "user",
      agentId: undefined,
      content: "hi",
      status: "done",
      error: undefined,
      seq: 0,
      createdAt: "",
    });
  });

  it("keeps the payload conversation id when present", () => {
    const mapped = toMessage(
      {
        id: "m1",
        conversationId: "other",
        role: "agent",
        content: "",
        status: "done",
      },
      "c1",
    );
    expect(mapped.conversationId).toBe("other");
  });
});

describe("upsert", () => {
  it("inserts a new message sorted by seq", () => {
    const existing = [message({ id: "a", seq: 1 }), message({ id: "c", seq: 3 })];
    const next = upsert(existing, message({ id: "b", seq: 2 }));
    expect(next.map((m) => m.id)).toEqual(["a", "b", "c"]);
  });

  it("merges an existing message and keeps its route when the update has none", () => {
    const route = { action: "answer" };
    const existing = [message({ id: "a", content: "old", route })];
    const next = upsert(existing, message({ id: "a", content: "new" }));
    expect(next).toHaveLength(1);
    expect(next[0].content).toBe("new");
    expect(next[0].route).toBe(route);
  });
});

describe("toolPartsFromMessage", () => {
  it("returns an empty list without content JSON", () => {
    expect(toolPartsFromMessage(message())).toEqual([]);
  });

  it("filters tool call and result parts", () => {
    const parts = [
      { type: "toolCall", id: "t1" },
      { type: "thinking", content: "x" },
      { type: "toolResult", id: "t1" },
    ];
    const parsed = toolPartsFromMessage(
      message({ contentJson: JSON.stringify(parts) }),
    );
    expect(parsed).toEqual([parts[0], parts[2]]);
  });

  it("returns an empty list for malformed JSON", () => {
    expect(toolPartsFromMessage(message({ contentJson: "{" }))).toEqual([]);
  });
});

describe("thinkingFromMessage", () => {
  it("joins thinking parts", () => {
    const parts = [
      { type: "thinking", content: "step 1 " },
      { type: "toolCall", id: "t1" },
      { type: "thinking", content: "step 2" },
    ];
    expect(
      thinkingFromMessage(message({ contentJson: JSON.stringify(parts) })),
    ).toBe("step 1 step 2");
  });

  it("returns an empty string for malformed JSON", () => {
    expect(thinkingFromMessage(message({ contentJson: "{" }))).toBe("");
  });
});

describe("agentDisplayName", () => {
  const t = (key: string) => key;

  it("labels the lead and missing ids as the lead", () => {
    expect(agentDisplayName(new Map(), undefined, t)).toBe("chat.route.lead");
    expect(agentDisplayName(new Map(), LEAD_AGENT_ID, t)).toBe(
      "chat.route.lead",
    );
  });

  it("uses the member name and falls back for unknown members", () => {
    const members = new Map([
      ["a1", { id: "a1", name: "Ada", role: "dev", avatarPath: "" }],
    ]);
    expect(agentDisplayName(members, "a1", t)).toBe("Ada");
    expect(agentDisplayName(members, "ghost", t)).toBe("chat.unknownMember");
  });
});
