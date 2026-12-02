import { useEffect, useState } from "react";
import { useParams, useNavigate } from "react-router-dom";
import { ChevronDown, Eye, FolderOpen, Gauge, Wrench, X } from "lucide-react";
import * as ChatService from "../../../bindings/github.com/lxqddd/ATeam/internal/chat/chatservice";
import { TRANSCRIPT_VIEWS, type TranscriptView } from "../../lib/transcriptView";
import { useI18n } from "../../lib/useI18n";
import { useTranscriptView } from "../../lib/useTranscriptView";
import { useSettingsStore } from "../../stores/settings";
import { useUiStore } from "../../stores/ui";
import { AgentAvatar } from "./AgentAvatar";
import { MessageComposer } from "./MessageComposer";
import { MessageList } from "./MessageList";
import { NewConversationDialog } from "./NewConversationDialog";
import { TeamPanel } from "./TeamPanel";
import { TeamsDialog } from "./TeamsDialog";
import { ToolConfirmDialog } from "./ToolConfirmDialog";
import { ToolLogsDialog } from "./ToolLogsDialog";
import { UsageDialog } from "./UsageDialog";
import { FALLBACK_CONVERSATION_ID } from "./messageUtils";
import { useChatSession } from "./useChatSession";

export function ChatPage() {
  const { t } = useI18n();
  const params = useParams<{ conversationId?: string }>();
  const routeConversationID = params.conversationId;

  const [defaultConversationID, setDefaultConversationID] = useState("");
  const [rerouteFor, setRerouteFor] = useState<string | null>(null);
  const [toolLogsOpen, setToolLogsOpen] = useState(false);
  const [usageOpen, setUsageOpen] = useState(false);

  const navigate = useNavigate();
  const settings = useSettingsStore((s) => s.settings);
  const settingsLoaded = useSettingsStore((s) => s.loaded);
  const needsLeadModel = settingsLoaded && !settings?.leadModelId;
  const setupDialog = useUiStore((s) => s.setupDialog);
  const openSetupDialog = useUiStore((s) => s.openSetupDialog);
  const closeSetupDialog = useUiStore((s) => s.closeSetupDialog);
  const refreshSidebar = useUiStore((s) => s.refreshSidebar);

  const conversationID = routeConversationID ?? defaultConversationID;
  const transcriptView = useTranscriptView(conversationID);
  const {
    title,
    workspacePath,
    messages,
    members,
    teamMembers,
    agentStatuses,
    loading,
    error,
    dismissError,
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
  } = useChatSession(conversationID);

  useEffect(() => {
    if (routeConversationID) return;
    let cancelled = false;
    ChatService.DefaultConversationID()
      .then((id) => {
        if (!cancelled) {
          setDefaultConversationID(id || FALLBACK_CONVERSATION_ID);
        }
      })
      .catch(() => {
        if (!cancelled) setDefaultConversationID(FALLBACK_CONVERSATION_ID);
      });
    return () => {
      cancelled = true;
    };
  }, [routeConversationID]);

  let lastUserMessageID: string | undefined;
  for (let index = messages.length - 1; index >= 0; index -= 1) {
    if (messages[index].role === "user") {
      lastUserMessageID = messages[index].id;
      break;
    }
  }
  const pendingConfirmation = pendingConfirmations[0];

  return (
    <div className="flex h-full min-h-0">
      <div className="flex min-w-0 flex-1 flex-col">
        <header className="flex items-center justify-between border-b border-line-subtle px-6 py-3">
          <div className="min-w-0 flex-1">
            <h1 className="truncate text-[15px] font-semibold text-ink">
              {title ||
                (members.length > 0
                  ? t("chat.teamTitle")
                  : t("chat.defaultTitle"))}
            </h1>
            <div className="mt-0.5 flex min-w-0 flex-wrap items-center gap-x-2 gap-y-1 text-[11px] text-ink-subtle">
              <span className="shrink-0">
                {members.length > 0
                  ? t("chat.membersHint", { count: members.length })
                  : t("chat.leadOnly")}
              </span>
              {workspacePath !== null && (
                <span
                  className="inline-flex min-w-0 items-center gap-1"
                  title={workspacePath || t("chat.workspaceDefault")}
                  aria-label={`${t("chat.workspace")}: ${workspacePath || t("chat.workspaceDefault")}`}
                >
                  <FolderOpen size={11} className="shrink-0" />
                  <span
                    className={
                      workspacePath ? "truncate font-mono" : "truncate"
                    }
                  >
                    {workspacePath || t("chat.workspaceDefault")}
                  </span>
                </span>
              )}
            </div>
          </div>
          <div className="flex shrink-0 items-center gap-2 whitespace-nowrap">
            {members.length > 0 && (
              <div className="flex items-center -space-x-1.5">
                {members.slice(0, 6).map((member) => (
                  <span key={member.id} title={member.name}>
                    <AgentAvatar
                      name={member.name}
                      avatarPath={member.avatarPath}
                      size={24}
                    />
                  </span>
                ))}
              </div>
            )}
            <label
              className="flex items-center gap-1 rounded-md border border-line px-2 py-1 text-[11px] text-ink-muted hover:bg-[var(--cd-color-nav-bg)]"
              title={
                transcriptView.hasOverride
                  ? t("transcript.override")
                  : t("transcript.followWith", {
                      view: t(`transcript.view.${transcriptView.globalView}`),
                    })
              }
            >
              <Eye size={12} className="shrink-0" />
              <select
                aria-label={t("transcript.label")}
                className="cursor-pointer bg-transparent text-[11px] text-ink-muted outline-none"
                value={transcriptView.hasOverride ? transcriptView.view : ""}
                onChange={(event) => {
                  const value = event.target.value;
                  if (value === "") transcriptView.followGlobal();
                  else transcriptView.setView(value as TranscriptView);
                }}
              >
                <option value="">{t("transcript.follow")}</option>
                {TRANSCRIPT_VIEWS.map((option) => (
                  <option key={option} value={option}>
                    {t(`transcript.view.${option}`)}
                  </option>
                ))}
              </select>
              <ChevronDown size={11} className="shrink-0 text-ink-subtle" />
            </label>
            <button
              type="button"
              className="flex items-center gap-1 rounded-md border border-line px-2 py-1 text-[11px] text-ink-muted hover:bg-[var(--cd-color-nav-bg)]"
              onClick={() => setUsageOpen(true)}
            >
              <Gauge size={12} />
              {t("chat.usage")}
            </button>
            <button
              type="button"
              className="flex items-center gap-1 rounded-md border border-line px-2 py-1 text-[11px] text-ink-muted hover:bg-[var(--cd-color-nav-bg)]"
              onClick={() => setToolLogsOpen(true)}
            >
              <Wrench size={12} />
              {t("chat.tools")}
            </button>
          </div>
        </header>

        <MessageList
          conversationID={conversationID}
          messages={messages}
          loading={loading}
          members={members}
          agentName={agentName}
          agentAvatar={agentAvatar}
          streamingIDs={streamingIDs}
          routingIDs={routingIDs}
          liveParts={liveParts}
          liveThinking={liveThinking}
          runEnds={runEnds}
          rerouteFor={rerouteFor}
          lastUserMessageID={lastUserMessageID}
          onToggleReroute={(messageID) =>
            setRerouteFor((current) =>
              current === messageID ? null : messageID,
            )
          }
          onStop={(messageID) => void stop(messageID)}
          onRetry={(messageID) => void retry(messageID)}
          onResend={(messageID) => void resend(messageID)}
          onRemove={(messageID) => void remove(messageID)}
          onReroute={(messageID, agentID) => {
            setRerouteFor(null);
            void reroute(messageID, agentID);
          }}
          onOpenSetup={openSetupDialog}
        />

        <div className="border-t border-line-subtle p-3">
          {error && (
            <div className="mb-2 flex items-start justify-between gap-2 rounded-lg border border-[var(--cd-color-danger-border)] bg-[var(--cd-color-danger-soft)] px-3 py-2 text-[12px] text-danger">
              <span>{error}</span>
              <button
                type="button"
                aria-label={t("chat.error.close")}
                onClick={dismissError}
              >
                <X size={13} />
              </button>
            </div>
          )}
          <MessageComposer
            members={members}
            streaming={streamingIDs.size > 0}
            needsLeadModel={needsLeadModel}
            onSend={send}
          />
        </div>
      </div>
      {teamMembers.length > 0 && (
        <TeamPanel
          teamMembers={teamMembers}
          agentStatuses={agentStatuses}
          workspacePath={workspacePath}
          onEdit={() => openSetupDialog("teams")}
        />
      )}

      {pendingConfirmation && (
        <ToolConfirmDialog
          confirmation={pendingConfirmation}
          onResolve={(allow) => void resolveConfirmation(allow)}
        />
      )}
      <UsageDialog
        open={usageOpen}
        conversationID={conversationID}
        agentName={agentName}
        refreshKey={usageRefresh}
        onClose={() => setUsageOpen(false)}
      />
      <ToolLogsDialog
        open={toolLogsOpen}
        conversationID={conversationID}
        agentName={agentName}
        onClose={() => setToolLogsOpen(false)}
      />
      <TeamsDialog
        open={setupDialog === "teams"}
        onClose={closeSetupDialog}
        onChanged={() => {
          refreshSidebar();
          refreshMembers();
        }}
      />
      <NewConversationDialog
        open={setupDialog === "conversation"}
        onClose={closeSetupDialog}
        onNeedTeam={() => openSetupDialog("teams")}
        onCreated={(createdID) => {
          closeSetupDialog();
          refreshSidebar();
          navigate(`/chat/${createdID}`);
        }}
      />
    </div>
  );
}
