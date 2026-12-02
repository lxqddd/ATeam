import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import type { Provider } from "../../../bindings/github.com/lxqddd/ATeam/internal/store/models";
import { ProviderKeyDialog } from "./ProviderKeyDialog";

const provider: Provider = {
  id: "p1",
  kind: "preset",
  presetKey: "deepseek",
  providerKey: "deepseek",
  name: "DeepSeek",
  baseUrl: "",
  apiType: "openai-completions",
  envVar: "DEEPSEEK_API_KEY",
  enabled: true,
  createdAt: "",
  updatedAt: "",
};

describe("ProviderKeyDialog", () => {
  it("saves the key and confirms", async () => {
    const onSave = vi.fn().mockResolvedValue(undefined);
    render(
      <ProviderKeyDialog
        provider={provider}
        busy={false}
        onSave={onSave}
        onClose={vi.fn()}
      />,
    );

    await userEvent.type(screen.getByLabelText("API Key"), "sk-test");
    await userEvent.click(screen.getByRole("button", { name: "保存" }));

    expect(onSave).toHaveBeenCalledWith("sk-test");
    expect(
      await screen.findByText("已保存到本地配置文件"),
    ).toBeInTheDocument();
  });

  it("shows save failures", async () => {
    render(
      <ProviderKeyDialog
        provider={provider}
        busy={false}
        onSave={vi.fn().mockRejectedValue(new Error("boom"))}
        onClose={vi.fn()}
      />,
    );

    await userEvent.type(screen.getByLabelText("API Key"), "sk-test");
    await userEvent.click(screen.getByRole("button", { name: "保存" }));

    expect(await screen.findByText("boom")).toBeInTheDocument();
  });

  it("notes that ollama keys are optional", () => {
    render(
      <ProviderKeyDialog
        provider={{ ...provider, presetKey: "ollama" }}
        busy={false}
        onSave={vi.fn()}
        onClose={vi.fn()}
      />,
    );
    expect(screen.getByText(/Ollama 可以留空/)).toBeInTheDocument();
  });

  it("keeps save disabled until a key is typed", () => {
    render(
      <ProviderKeyDialog
        provider={provider}
        busy={false}
        onSave={vi.fn()}
        onClose={vi.fn()}
      />,
    );
    expect(screen.getByRole("button", { name: "保存" })).toBeDisabled();
  });
});
