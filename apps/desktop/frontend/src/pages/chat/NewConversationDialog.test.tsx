import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { NewConversationDialog } from "./NewConversationDialog";

const mocks = vi.hoisted(() => ({
  listTeams: vi.fn(),
  createConversation: vi.fn(),
  pickWorkspace: vi.fn(),
}));

vi.mock("../../../bindings/github.com/lxqddd/ATeam/internal/api/teamservice", () => ({
  ListTeams: mocks.listTeams,
}));

vi.mock("../../../bindings/github.com/lxqddd/ATeam/internal/api/conversationservice", () => ({
  CreateConversation: mocks.createConversation,
  PickWorkspace: mocks.pickWorkspace,
}));

const team = {
  id: "t1",
  name: "登录项目组",
  memberIds: ["a"],
  isSystem: false,
  createdAt: "",
  updatedAt: "",
};

beforeEach(() => {
  vi.clearAllMocks();
  mocks.listTeams.mockResolvedValue([
    team,
    { ...team, id: "t2", name: "空团队", memberIds: [] },
  ]);
  mocks.createConversation.mockResolvedValue({ id: "c9" });
  mocks.pickWorkspace.mockResolvedValue("/tmp/workspace");
});

describe("NewConversationDialog", () => {
  it("creates a conversation with the picked workspace", async () => {
    const user = userEvent.setup();
    const created = vi.fn();
    render(
      <NewConversationDialog
        open
        onClose={() => {}}
        onCreated={created}
        onNeedTeam={() => {}}
      />,
    );

    expect(await screen.findByText("登录项目组")).toBeInTheDocument();
    expect(screen.queryByText("空团队")).not.toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: "选择工作目录" }));
    const input = screen.getByPlaceholderText(/不填写/);
    expect(input).toHaveValue("/tmp/workspace");

    await user.click(screen.getByRole("button", { name: "创建并进入" }));
    expect(mocks.createConversation).toHaveBeenCalledWith("t1", "/tmp/workspace");
    expect(created).toHaveBeenCalledWith("c9");
  });
});
