import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { TeamsDialog } from "./TeamsDialog";

const mocks = vi.hoisted(() => ({
  listTeams: vi.fn(),
  listAgents: vi.fn(),
  createTeam: vi.fn(),
  updateTeam: vi.fn(),
  deleteTeam: vi.fn(),
  getTeamDeletionImpact: vi.fn(),
}));

vi.mock("../../../bindings/github.com/lxqddd/ATeam/internal/api/teamservice", () => ({
  ListTeams: mocks.listTeams,
  CreateTeam: mocks.createTeam,
  UpdateTeam: mocks.updateTeam,
  DeleteTeam: mocks.deleteTeam,
  GetTeamDeletionImpact: mocks.getTeamDeletionImpact,
}));

vi.mock("../../../bindings/github.com/lxqddd/ATeam/internal/api/agentservice", () => ({
  ListAgents: mocks.listAgents,
}));

function agent(id: string, name: string, role: string, enabled = true) {
  return {
    id,
    name,
    avatarPath: "",
    role,
    description: "",
    systemPrompt: "",
    modelId: "model-1",
    thinkingLevel: "off",
    toolsLevel: "none",
    enabled,
    isSystem: false,
    createdAt: "",
    updatedAt: "",
  };
}

beforeEach(() => {
  vi.clearAllMocks();
  mocks.listTeams.mockResolvedValue([]);
  mocks.listAgents.mockResolvedValue([
    agent("a", "Alice", "架构师"),
    agent("b", "Bob", "前端"),
    agent("c", "Cara", "运维", false),
  ]);
  mocks.createTeam.mockResolvedValue({});
});

describe("TeamsDialog", () => {
  it("creates a team with selected enabled agents", async () => {
    const user = userEvent.setup();
    render(<TeamsDialog open onClose={() => {}} onChanged={() => {}} />);

    await user.click(
      await screen.findByRole("button", { name: /新建团队/ }),
    );
    await user.type(screen.getByPlaceholderText(/登录项目组/), "登录项目组");
    await user.click(screen.getByRole("checkbox", { name: /Alice/ }));
    await user.click(screen.getByRole("checkbox", { name: /Bob/ }));
    await user.click(screen.getByRole("button", { name: "保存" }));

    expect(mocks.createTeam).toHaveBeenCalledWith({
      name: "登录项目组",
      memberIds: ["a", "b"],
    });
    expect(screen.queryByRole("checkbox", { name: /Cara/ })).not.toBeInTheDocument();
  });

  it("requires a name and at least one member", async () => {
    const user = userEvent.setup();
    render(<TeamsDialog open onClose={() => {}} onChanged={() => {}} />);

    await user.click(
      await screen.findByRole("button", { name: /新建团队/ }),
    );
    await user.click(screen.getByRole("button", { name: "保存" }));

    expect(await screen.findByText("请填写团队名称")).toBeInTheDocument();
    expect(mocks.createTeam).not.toHaveBeenCalled();
  });

  it("shows affected conversations and requires confirmation before deleting a team", async () => {
    mocks.listTeams.mockResolvedValue([
      {
        id: "t1",
        name: "登录项目组",
        memberIds: ["a"],
        isSystem: false,
        createdAt: "",
        updatedAt: "",
      },
    ]);
    mocks.getTeamDeletionImpact.mockResolvedValue({
      conversationCount: 2,
      conversations: [
        { id: "c1", teamId: "t1", title: "设计讨论", archived: false },
        { id: "c2", teamId: "t1", title: "上线计划", archived: true },
      ],
    });
    const onChanged = vi.fn();
    const user = userEvent.setup();
    render(<TeamsDialog open onClose={() => {}} onChanged={onChanged} />);

    await user.click(
      await screen.findByRole("button", { name: "删除团队 登录项目组" }),
    );
    expect(await screen.findByText(/2 个会话/)).toBeInTheDocument();
    expect(screen.getByText("设计讨论")).toBeInTheDocument();
    expect(screen.getByText("上线计划")).toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: "取消" }));
    expect(mocks.deleteTeam).not.toHaveBeenCalled();

    await user.click(
      screen.getByRole("button", { name: "删除团队 登录项目组" }),
    );
    await user.click(await screen.findByRole("button", { name: "确认删除" }));

    expect(mocks.getTeamDeletionImpact).toHaveBeenCalledWith("t1");
    expect(mocks.deleteTeam).toHaveBeenCalledWith("t1", true);
    expect(onChanged).toHaveBeenCalled();
  });

  it("deletes a team without conversations without an impact warning", async () => {
    mocks.listTeams.mockResolvedValue([
      {
        id: "t2",
        name: "空闲团队",
        memberIds: ["a"],
        isSystem: false,
        createdAt: "",
        updatedAt: "",
      },
    ]);
    mocks.getTeamDeletionImpact.mockResolvedValue({
      conversationCount: 0,
      conversations: [],
    });
    const user = userEvent.setup();
    render(<TeamsDialog open onClose={() => {}} onChanged={() => {}} />);

    await user.click(
      await screen.findByRole("button", { name: "删除团队 空闲团队" }),
    );
    expect(
      await screen.findByText("该团队没有会话。删除后无法恢复。"),
    ).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "确认删除" }));

    expect(mocks.deleteTeam).toHaveBeenCalledWith("t2", false);
  });
});
