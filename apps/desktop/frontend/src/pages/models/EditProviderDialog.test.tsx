import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import type { Provider } from "../../../bindings/github.com/lxqddd/ATeam/internal/store/models";
import { EditProviderDialog } from "./EditProviderDialog";

const provider: Provider = {
  id: "p1",
  kind: "custom",
  presetKey: "",
  providerKey: "custom-p1",
  name: "Acme",
  baseUrl: "https://api.acme.dev",
  apiType: "openai-completions",
  envVar: "",
  compatJson: "{}",
  enabled: true,
  createdAt: "",
  updatedAt: "",
};

describe("EditProviderDialog", () => {
  it("saves the trimmed form and closes", async () => {
    const onSave = vi.fn().mockResolvedValue(undefined);
    const onClose = vi.fn();
    render(
      <EditProviderDialog
        provider={provider}
        busy={false}
        onSave={onSave}
        onClose={onClose}
      />,
    );

    const nameInput = screen.getByDisplayValue("Acme");
    await userEvent.clear(nameInput);
    await userEvent.type(nameInput, "  Acme 2  ");
    await userEvent.click(screen.getByRole("button", { name: "保存" }));

    expect(onSave).toHaveBeenCalledWith({
      kind: "custom",
      presetKey: "",
      providerKey: "custom-p1",
      name: "Acme 2",
      baseUrl: "https://api.acme.dev",
      apiType: "openai-completions",
      envVar: "",
      compatJson: "{}",
      enabled: true,
    });
    expect(onClose).toHaveBeenCalled();
  });

  it("locks the base URL for preset providers", () => {
    render(
      <EditProviderDialog
        provider={{ ...provider, kind: "preset", presetKey: "deepseek" }}
        busy={false}
        onSave={vi.fn()}
        onClose={vi.fn()}
      />,
    );
    expect(screen.getByDisplayValue("https://api.acme.dev")).toBeDisabled();
  });

  it("shows save failures and keeps the dialog open", async () => {
    const onClose = vi.fn();
    render(
      <EditProviderDialog
        provider={provider}
        busy={false}
        onSave={vi.fn().mockRejectedValue(new Error("boom"))}
        onClose={onClose}
      />,
    );
    await userEvent.click(screen.getByRole("button", { name: "保存" }));

    expect(await screen.findByText("boom")).toBeInTheDocument();
    expect(onClose).not.toHaveBeenCalled();
  });

  it("disables save when the name is blank", async () => {
    render(
      <EditProviderDialog
        provider={provider}
        busy={false}
        onSave={vi.fn()}
        onClose={vi.fn()}
      />,
    );
    await userEvent.clear(screen.getByDisplayValue("Acme"));
    expect(screen.getByRole("button", { name: "保存" })).toBeDisabled();
  });
});
