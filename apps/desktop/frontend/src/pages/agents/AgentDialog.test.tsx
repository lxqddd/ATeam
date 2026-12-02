import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter } from "react-router-dom";
import { describe, expect, it, vi } from "vitest";
import type { Agent } from "../../../bindings/github.com/lxqddd/ATeam/internal/store/models";
import { AgentDialog } from "./AgentDialog";

const agent: Agent = {
  id: "a1",
  name: "架构师",
  avatarPath: "",
  role: "架构",
  description: "",
  systemPrompt: "",
  modelId: "",
  thinkingLevel: "off",
  toolsLevel: "none",
  enabled: true,
  isSystem: false,
  createdAt: "",
  updatedAt: "",
};

function renderDialog() {
  return render(
    <MemoryRouter>
      <AgentDialog
        agent={agent}
        providers={[]}
        modelsByProvider={{}}
        busy={false}
        onClose={() => {}}
        onSave={async () => {}}
      />
    </MemoryRouter>,
  );
}

describe("AgentDialog avatar", () => {
  it("states the 2MB avatar limit", () => {
    renderDialog();
    expect(
      screen.getByText("支持 PNG、JPEG 或 WebP，最大 2MB"),
    ).toBeInTheDocument();
  });
});

function renderWith(
  props: Partial<Parameters<typeof AgentDialog>[0]> = {},
) {
  return render(
    <MemoryRouter>
      <AgentDialog
        agent={agent}
        providers={[]}
        modelsByProvider={{}}
        busy={false}
        onClose={vi.fn()}
        onSave={vi.fn()}
        {...props}
      />
    </MemoryRouter>,
  );
}

describe("AgentDialog form", () => {
  it("shows the edit title and submits the trimmed form", async () => {
    const onSave = vi.fn().mockResolvedValue(undefined);
    const onClose = vi.fn();
    renderWith({ onSave, onClose });

    expect(screen.getByText("编辑 架构师")).toBeInTheDocument();
    const name = screen.getByDisplayValue("架构师");
    await userEvent.clear(name);
    await userEvent.type(name, " 审查者 ");
    await userEvent.click(screen.getByRole("button", { name: "保存" }));

    expect(onSave).toHaveBeenCalledWith({
      name: "审查者",
      avatarPath: "",
      role: "架构",
      description: "",
      systemPrompt: "",
      modelId: "",
      thinkingLevel: "off",
      toolsLevel: "none",
      enabled: true,
    });
    expect(onClose).toHaveBeenCalled();
  });

  it("shows save failures and keeps the dialog open", async () => {
    const onClose = vi.fn();
    renderWith({ onSave: vi.fn().mockRejectedValue(new Error("boom")), onClose });

    await userEvent.click(screen.getByRole("button", { name: "保存" }));

    expect(await screen.findByText("boom")).toBeInTheDocument();
    expect(onClose).not.toHaveBeenCalled();
  });

  it("submits the selected tool level and enabled state", async () => {
    const onSave = vi.fn().mockResolvedValue(undefined);
    renderWith({ onSave });

    await userEvent.click(screen.getByRole("button", { name: "完整" }));
    await userEvent.click(screen.getByRole("checkbox"));
    await userEvent.click(screen.getByRole("button", { name: "保存" }));

    expect(onSave).toHaveBeenCalledWith(
      expect.objectContaining({ toolsLevel: "full", enabled: false }),
    );
  });

  it("refreshes the avatar after picking and clearing", async () => {
    const onPickAvatar = vi
      .fn()
      .mockResolvedValue({ ...agent, avatarPath: "/media/avatars/a1-x.png" });
    const onClearAvatar = vi.fn().mockResolvedValue({ ...agent, avatarPath: "" });
    renderWith({ onPickAvatar, onClearAvatar });

    await userEvent.click(screen.getByRole("button", { name: "选择头像" }));
    await waitFor(() =>
      expect(document.querySelector("img")).toHaveAttribute(
        "src",
        "/media/avatars/a1-x.png",
      ),
    );

    await userEvent.click(screen.getByRole("button", { name: "清除" }));
    await waitFor(() => expect(document.querySelector("img")).toBeNull());
    expect(onClearAvatar).toHaveBeenCalled();
  });

  it("disables avatar picking for new agents", () => {
    renderWith({ agent: undefined });
    expect(screen.getByRole("button", { name: "选择头像" })).toBeDisabled();
    expect(screen.getByText("保存后可设置头像")).toBeInTheDocument();
    expect(screen.getByText("新建 Agent")).toBeInTheDocument();
  });
});
