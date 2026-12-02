import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter } from "react-router-dom";
import { describe, expect, it, vi } from "vitest";
import type {
  Model,
  Provider,
} from "../../../bindings/github.com/lxqddd/ATeam/internal/store/models";
import { AgentModelSection } from "./AgentModelSection";

const provider: Provider = {
  id: "p1",
  kind: "custom",
  presetKey: "",
  providerKey: "custom-p1",
  name: "Acme",
  baseUrl: "https://api.acme.dev",
  apiType: "openai-completions",
  envVar: "",
  enabled: true,
  createdAt: "",
  updatedAt: "",
};

const model: Model = {
  id: "m1",
  providerId: "p1",
  modelKey: "acme-large",
  displayName: "",
  contextWindow: 128000,
  maxTokens: 4096,
  reasoning: false,
  inputModalities: '["text"]',
  costJson: "{}",
  enabled: true,
  source: "",
};

function renderSection(props: {
  providers?: Provider[];
  providerID?: string;
  setProviderID?: (value: string) => void;
  modelID?: string;
  setModelID?: (value: string) => void;
  selectedModels?: Model[];
  thinking?: string;
  setThinking?: (value: string) => void;
}) {
  return render(
    <MemoryRouter>
      <AgentModelSection
        providers={props.providers ?? []}
        providerID={props.providerID ?? ""}
        setProviderID={props.setProviderID ?? vi.fn()}
        modelID={props.modelID ?? ""}
        setModelID={props.setModelID ?? vi.fn()}
        selectedModels={props.selectedModels ?? []}
        thinking={props.thinking ?? "off"}
        setThinking={props.setThinking ?? vi.fn()}
      />
    </MemoryRouter>,
  );
}

describe("AgentModelSection", () => {
  it("links to the models page when no providers exist", () => {
    renderSection({ providers: [] });
    expect(screen.getByText(/还没有供应商/)).toBeInTheDocument();
    expect(screen.getByRole("link")).toHaveAttribute("href", "/models");
  });

  it("warns when the provider has no enabled models", () => {
    renderSection({ providers: [provider], providerID: "p1" });
    expect(
      screen.getByText("该供应商没有启用模型，请先到模型页拉取或添加。"),
    ).toBeInTheDocument();
  });

  it("resets the model when another provider is picked", async () => {
    const setProviderID = vi.fn();
    const setModelID = vi.fn();
    renderSection({
      providers: [provider],
      providerID: "",
      setProviderID,
      setModelID,
      selectedModels: [model],
    });

    await userEvent.selectOptions(
      screen.getByRole("combobox", { name: "供应商" }),
      "p1",
    );

    expect(setProviderID).toHaveBeenCalledWith("p1");
    expect(setModelID).toHaveBeenCalledWith("");
  });

  it("lists enabled models and updates the model and thinking selects", async () => {
    const setModelID = vi.fn();
    const setThinking = vi.fn();
    renderSection({
      providers: [provider],
      providerID: "p1",
      setModelID,
      selectedModels: [model],
      setThinking,
    });

    expect(screen.getByRole("option", { name: "acme-large" })).toBeInTheDocument();

    await userEvent.selectOptions(
      screen.getByRole("combobox", { name: "模型" }),
      "m1",
    );
    expect(setModelID).toHaveBeenCalledWith("m1");

    await userEvent.selectOptions(
      screen.getByRole("combobox", { name: "思考等级" }),
      "high",
    );
    expect(setThinking).toHaveBeenCalledWith("high");
  });
});
