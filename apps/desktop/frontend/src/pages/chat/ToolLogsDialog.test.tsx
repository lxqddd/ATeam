import { render, screen } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { ToolLogsDialog } from "./ToolLogsDialog";

const mocks = vi.hoisted(() => ({
  listToolLogs: vi.fn(),
}));

vi.mock("../../../bindings/github.com/lxqddd/ATeam/internal/api/toolservice", () => ({
  ListToolLogs: mocks.listToolLogs,
}));

beforeEach(() => {
  vi.clearAllMocks();
  mocks.listToolLogs.mockResolvedValue([
    {
      id: "l1",
      conversationId: "c1",
      agentId: "a",
      messageId: "m1",
      toolCallId: "c1",
      toolName: "read",
      arguments: '{"path":"a.go"}',
      result: "file body",
      isError: false,
      createdAt: "2026-11-29T00:00:00Z",
      updatedAt: "2026-11-29T00:00:00Z",
    },
    {
      id: "l2",
      conversationId: "c1",
      agentId: "b",
      messageId: "m2",
      toolCallId: "c2",
      toolName: "bash",
      arguments: '{"command":"ls"}',
      result: "permission denied",
      isError: true,
      createdAt: "2026-11-29T00:01:00Z",
      updatedAt: "2026-11-29T00:01:00Z",
    },
  ]);
});

describe("ToolLogsDialog", () => {
  it("shows tool names, arguments and results", async () => {
    render(
      <ToolLogsDialog
        open
        conversationID="c1"
        agentName={(id) => (id === "a" ? "Alice" : "Bob")}
        onClose={() => {}}
      />,
    );

    expect(await screen.findByText("read")).toBeInTheDocument();
    expect(screen.getByText("Alice")).toBeInTheDocument();
    expect(
      screen.getByText('{"path":"a.go"}'),
    ).toBeInTheDocument();
    expect(screen.getByText("file body")).toBeInTheDocument();
    expect(screen.getByText("bash")).toBeInTheDocument();
    expect(screen.getByText("permission denied")).toBeInTheDocument();
    expect(screen.getByText("失败")).toBeInTheDocument();
    expect(mocks.listToolLogs).toHaveBeenCalledWith("c1");
  });
});
