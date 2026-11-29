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
}));

vi.mock("../../../bindings/github.com/lxqddd/ATeam/internal/api/teamservice", () => ({
  ListTeams: mocks.listTeams,
  CreateTeam: mocks.createTeam,
  UpdateTeam: mocks.updateTeam,
  DeleteTeam: mocks.deleteTeam,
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
});
