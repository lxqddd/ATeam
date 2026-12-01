import type { Agent } from "../../../bindings/github.com/lxqddd/ATeam/internal/store/models";
import type { ToolConfirmationPayload } from "../../lib/events";

export type Member = Pick<Agent, "id" | "name" | "role" | "avatarPath">;

export type TeamMember = Member & { enabled: boolean };

export type PendingConfirmation = ToolConfirmationPayload & {
  agentName: string;
};
