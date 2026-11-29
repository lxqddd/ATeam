import { render, screen } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { UsageDialog } from "./UsageDialog";

const mocks = vi.hoisted(() => ({
  listAgentUsage: vi.fn(),
}));

vi.mock("../../../bindings/github.com/lxqddd/ATeam/internal/api/usageservice", () => ({
  ListAgentUsage: mocks.listAgentUsage,
}));

beforeEach(() => {
  vi.clearAllMocks();
  mocks.listAgentUsage.mockResolvedValue([
    {
      conversationId: "c1",
      agentId: "a",
      inputTokens: 1200,
      outputTokens: 300,
      cacheReadTokens: 0,
      cacheWriteTokens: 0,
      totalTokens: 1500,
      cost: 0.0125,
      contextTokens: 500,
      contextWindow: 1000,
      contextPercent: 50,
      updatedAt: "2026-11-29T00:00:00Z",
    },
    {
      conversationId: "c1",
      agentId: "__lead__",
      inputTokens: 10,
      outputTokens: 5,
      cacheReadTokens: 0,
      cacheWriteTokens: 0,
      totalTokens: 15,
      cost: 0,
      contextWindow: 0,
      updatedAt: "2026-11-29T00:00:00Z",
    },
  ]);
});

describe("UsageDialog", () => {
  it("shows context usage and totals, degrading when unknown", async () => {
    render(
      <UsageDialog
        open
        conversationID="c1"
        agentName={(id) => (id === "a" ? "Alice" : "主 Agent")}
        refreshKey={0}
        onClose={() => {}}
      />,
    );

    expect(await screen.findByText("Alice")).toBeInTheDocument();
    expect(screen.getByText(/500 \/ 1\.0k \(50%\)/)).toBeInTheDocument();
    expect(screen.getAllByText(/1\.5k tokens/).length).toBeGreaterThan(0);
    expect(screen.getByText(/主 Agent/)).toBeInTheDocument();
    expect(screen.getByText("上下文未知")).toBeInTheDocument();
    expect(screen.getByText(/会话合计 1\.5k tokens/)).toBeInTheDocument();
  });
});
