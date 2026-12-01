import { render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { describe, expect, it } from "vitest";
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
