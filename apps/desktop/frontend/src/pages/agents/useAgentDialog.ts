import { useState } from "react";
import type {
  Agent,
  Model,
  Provider,
} from "../../../bindings/github.com/lxqddd/ATeam/internal/store/models";
import type { AgentInput } from "../../../bindings/github.com/lxqddd/ATeam/internal/api/models";

export function useAgentDialog({
  agent,
  providers,
  modelsByProvider,
  onSave,
  onClose,
  onPickAvatar,
  onClearAvatar,
}: {
  agent?: Agent;
  providers: Provider[];
  modelsByProvider: Record<string, Model[]>;
  onSave: (input: AgentInput) => Promise<void>;
  onClose: () => void;
  onPickAvatar?: () => Promise<Agent | null>;
  onClearAvatar?: () => Promise<Agent | null>;
}) {
  const editing = Boolean(agent);
  const initialProvider = agent
    ? providers.find((provider) =>
        (modelsByProvider[provider.id] ?? []).some(
          (model) => model.id === agent.modelId,
        ),
      )?.id ?? ""
    : "";
  const [name, setName] = useState(agent?.name ?? "");
  const [role, setRole] = useState(agent?.role ?? "");
  const [description, setDescription] = useState(agent?.description ?? "");
  const [systemPrompt, setSystemPrompt] = useState(agent?.systemPrompt ?? "");
  const [providerID, setProviderID] = useState(initialProvider);
  const [modelID, setModelID] = useState(agent?.modelId ?? "");
  const [thinking, setThinking] = useState(agent?.thinkingLevel ?? "off");
  const [tools, setTools] = useState(agent?.toolsLevel ?? "none");
  const [enabled, setEnabled] = useState(agent?.enabled ?? true);
  const [avatarPath, setAvatarPath] = useState(agent?.avatarPath ?? "");
  const [error, setError] = useState("");

  const selectedModels = (modelsByProvider[providerID] ?? []).filter(
    (model) => model.enabled,
  );
  const initial = name.trim().slice(0, 1).toUpperCase();

  async function submit() {
    setError("");
    try {
      await onSave({
        name: name.trim(),
        avatarPath,
        role: role.trim(),
        description: description.trim(),
        systemPrompt,
        modelId: modelID,
        thinkingLevel: thinking,
        toolsLevel: tools,
        enabled,
      });
      onClose();
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : String(cause));
    }
  }

  async function pickAvatar() {
    if (!onPickAvatar) return;
    setError("");
    try {
      const updated = await onPickAvatar();
      if (updated) setAvatarPath(updated.avatarPath);
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : String(cause));
    }
  }

  async function clearAvatar() {
    if (!onClearAvatar) return;
    setError("");
    try {
      const updated = await onClearAvatar();
      if (updated) setAvatarPath(updated.avatarPath);
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : String(cause));
    }
  }

  return {
    name,
    setName,
    role,
    setRole,
    description,
    setDescription,
    systemPrompt,
    setSystemPrompt,
    providerID,
    setProviderID,
    modelID,
    setModelID,
    thinking,
    setThinking,
    tools,
    setTools,
    enabled,
    setEnabled,
    avatarPath,
    error,
    editing,
    initial,
    selectedModels,
    submit,
    pickAvatar,
    clearAvatar,
  };
}
