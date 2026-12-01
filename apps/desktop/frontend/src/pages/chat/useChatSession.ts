import { useEffect, useMemo, useState } from "react";
import * as AgentService from "../../../bindings/github.com/lxqddd/ATeam/internal/api/agentservice";
import * as ConversationService from "../../../bindings/github.com/lxqddd/ATeam/internal/api/conversationservice";
import * as TeamService from "../../../bindings/github.com/lxqddd/ATeam/internal/api/teamservice";
import * as ChatService from "../../../bindings/github.com/lxqddd/ATeam/internal/chat/chatservice";
import type { Message } from "../../../bindings/github.com/lxqddd/ATeam/internal/chat/models";
import type { Agent } from "../../../bindings/github.com/lxqddd/ATeam/internal/store/models";
import type { MessagePart } from "../../lib/events";
import { useI18n } from "../../lib/useI18n";
import { useUiStore } from "../../stores/ui";
import { agentDisplayName, errorText } from "./messageUtils";
import type { Member, PendingConfirmation, TeamMember } from "./types";
import { useChatActions } from "./useChatActions";
import { useChatEvents } from "./useChatEvents";

export function useChatSession(conversationID: string) {
  const { t } = useI18n();
  const refreshSidebar = useUiStore((s) => s.refreshSidebar);
  const lastRename = useUiStore((s) => s.lastRename);

  const [loadedTitle, setLoadedTitle] = useState("");
  const [workspacePath, setWorkspacePath] = useState<string | null>(null);
  const [messages, setMessages] = useState<Message[]>([]);
  const [members, setMembers] = useState<Member[]>([]);
  const [teamMembers, setTeamMembers] = useState<TeamMember[]>([]);
  const [agentStatuses, setAgentStatuses] = useState<Record<string, string>>(
    {},
  );
  const [membersVersion, setMembersVersion] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [canMarkRead, setCanMarkRead] = useState(false);
  const [streamingIDs, setStreamingIDs] = useState<Set<string>>(new Set());
  const [routingIDs, setRoutingIDs] = useState<Set<string>>(new Set());
  const [liveParts, setLiveParts] = useState<Record<string, MessagePart[]>>({});
  const [liveThinking, setLiveThinking] = useState<Record<string, string>>({});
  const [runEnds, setRunEnds] = useState<Record<string, number>>({});
  const [usageRefresh, setUsageRefresh] = useState(0);
  const [pendingConfirmations, setPendingConfirmations] = useState<
    PendingConfirmation[]
  >([]);

  const memberByID = useMemo(
    () => new Map(members.map((member) => [member.id, member])),
    [members],
  );

  function agentName(agentID?: string): string {
    return agentDisplayName(memberByID, agentID, t);
  }

  function agentAvatar(agentID?: string): string | undefined {
    if (!agentID) return undefined;
    return memberByID.get(agentID)?.avatarPath;
  }

  // A sidebar rename lands in the ui store before the conversation reloads;
  // prefer it so the header updates immediately.
  const title =
    lastRename && lastRename.id === conversationID
      ? lastRename.title
      : loadedTitle;

  useEffect(() => {
    if (!conversationID) return;
    let cancelled = false;

    async function load() {
      const [rows, conversation] = await Promise.all([
        ChatService.GetMessages(conversationID),
        ConversationService.GetConversation(conversationID).catch(() => null),
      ]);
      if (cancelled) return;
      const loaded = rows ?? [];
      setMessages(loaded);
      setStreamingIDs(
        new Set(
          loaded
            .filter(
              (message) =>
                message.role === "agent" && message.status === "streaming",
            )
            .map((message) => message.id),
        ),
      );
      if (conversation) {
        setLoadedTitle(conversation.title ?? "");
        setWorkspacePath(conversation.workspacePath ?? "");
        setCanMarkRead(conversation.teamId !== "__local__");
        const seeded: Record<string, string> = {};
        for (const message of loaded) {
          if (
            message.role === "agent" &&
            message.status === "streaming" &&
            message.agentId
          ) {
            seeded[message.agentId] = "thinking";
          }
        }
        setAgentStatuses(seeded);
        const [team, agents] = await Promise.all([
          TeamService.GetTeam(conversation.teamId).catch(() => null),
          AgentService.ListAgents().catch(() => [] as Agent[]),
        ]);
        if (cancelled) return;
        const memberIDs = new Set(team?.memberIds ?? []);
        const rows = (agents ?? []).filter((agent) =>
          memberIDs.has(agent.id),
        );
        setTeamMembers(
          rows.map((agent) => ({
            id: agent.id,
            name: agent.name,
            role: agent.role,
            avatarPath: agent.avatarPath,
            enabled: agent.enabled,
          })),
        );
        setMembers(
          rows
            .filter((agent) => agent.enabled)
            .map((agent) => ({
              id: agent.id,
              name: agent.name,
              role: agent.role,
              avatarPath: agent.avatarPath,
            })),
        );
        if (conversation.teamId !== "__local__") {
          void ConversationService.MarkConversationRead(conversationID, 0)
            .then(() => refreshSidebar())
            .catch(() => {});
        }
      }
    }

    const timer = window.setTimeout(() => {
      if (cancelled) return;
      setLoading(true);
      setError("");
      setLoadedTitle("");
      setWorkspacePath(null);
      setMessages([]);
      setMembers([]);
      setTeamMembers([]);
      setAgentStatuses({});
      setStreamingIDs(new Set());
      setRoutingIDs(new Set());
      setLiveParts({});
      setLiveThinking({});
      setRunEnds({});
      setPendingConfirmations([]);
      setCanMarkRead(false);
      void load()
        .catch((cause) => {
          if (!cancelled) setError(errorText(cause));
        })
        .finally(() => {
          if (!cancelled) setLoading(false);
        });
    }, 0);

    return () => {
      cancelled = true;
      window.clearTimeout(timer);
    };
  }, [conversationID, refreshSidebar, membersVersion]);

  useChatEvents({
    conversationID,
    memberByID,
    canMarkRead,
    refreshSidebar,
    setMessages,
    setStreamingIDs,
    setLiveThinking,
    setLiveParts,
    setRunEnds,
    setUsageRefresh,
    setAgentStatuses,
    setRoutingIDs,
    setPendingConfirmations,
    setError,
  });

  const { send, stop, retry, resend, remove, reroute, resolveConfirmation } =
    useChatActions({
      conversationID,
      setMessages,
      setError,
      pendingConfirmations,
      setPendingConfirmations,
    });

  function refreshMembers() {
    setMembersVersion((version) => version + 1);
  }

  return {
    title,
    workspacePath,
    messages,
    members,
    teamMembers,
    agentStatuses,
    membersVersion,
    loading,
    error,
    dismissError: () => setError(""),
    streamingIDs,
    routingIDs,
    liveParts,
    liveThinking,
    runEnds,
    usageRefresh,
    pendingConfirmations,
    agentName,
    agentAvatar,
    send,
    stop,
    retry,
    resend,
    remove,
    reroute,
    resolveConfirmation,
    refreshMembers,
  };
}
