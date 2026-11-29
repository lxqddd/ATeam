import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { Check } from "lucide-react";
import * as AgentService from "../../../bindings/github.com/lxqddd/ATeam/internal/api/agentservice";
import * as ConversationService from "../../../bindings/github.com/lxqddd/ATeam/internal/api/conversationservice";
import * as ProviderService from "../../../bindings/github.com/lxqddd/ATeam/internal/api/providerservice";
import * as TeamService from "../../../bindings/github.com/lxqddd/ATeam/internal/api/teamservice";
import { useUiStore } from "../../stores/ui";

type Steps = {
  provider: boolean;
  agent: boolean;
  team: boolean;
  conversation: boolean;
};

const EMPTY: Steps = {
  provider: false,
  agent: false,
  team: false,
  conversation: false,
};

export function GettingStarted({
  onOpenTeams,
  onOpenConversation,
}: {
  onOpenTeams: () => void;
  onOpenConversation: () => void;
}) {
  const sidebarVersion = useUiStore((s) => s.sidebarVersion);
  const [steps, setSteps] = useState<Steps>(EMPTY);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    let cancelled = false;
    const timer = window.setTimeout(() => {
      if (cancelled) return;
      setLoading(true);
      Promise.all([
        ProviderService.ListProviders().catch(() => []),
        AgentService.ListAgents().catch(() => []),
        TeamService.ListTeams().catch(() => []),
        ConversationService.ListConversations(false).catch(() => []),
      ])
        .then(([providers, agents, teams, conversations]) => {
          if (cancelled) return;
          setSteps({
            provider: (providers ?? []).some((provider) => provider.enabled),
            agent: (agents ?? []).length > 0,
            team: (teams ?? []).some(
              (team) => (team.memberIds ?? []).length > 0,
            ),
            conversation: (conversations ?? []).length > 0,
          });
        })
        .finally(() => {
          if (!cancelled) setLoading(false);
        });
    }, 0);
    return () => {
      cancelled = true;
      window.clearTimeout(timer);
    };
  }, [sidebarVersion]);

  const doneCount = Object.values(steps).filter(Boolean).length;

  if (loading) {
    return <p className="text-center text-[12px] text-ink-subtle">加载中…</p>;
  }

  if (doneCount === 4) {
    return (
      <div className="flex h-full flex-col items-center justify-center gap-2 text-center">
        <h2 className="text-lg font-semibold">开始一段团队对话</h2>
        <p className="max-w-sm text-sm text-ink-muted">
          直接发送消息由主 Agent 分配，或输入 @ 指定成员。
        </p>
      </div>
    );
  }

  const stepClass = (done: boolean) =>
    [
      "flex items-center gap-3 rounded-lg border px-3 py-2 text-left text-[12px]",
      done
        ? "border-[var(--cd-color-success-border)] bg-[var(--cd-color-success-soft)] text-ink-muted"
        : "border-line bg-surface text-ink hover:bg-[var(--cd-color-nav-bg)]",
    ].join(" ");

  function marker(done: boolean, index: number) {
    return (
      <span
        className={[
          "grid size-5 shrink-0 place-items-center rounded-full text-[10px] font-semibold",
          done
            ? "bg-success text-[var(--cd-color-text-on-accent)]"
            : "bg-[var(--cd-color-neutral-soft)] text-ink-muted",
        ].join(" ")}
      >
        {done ? <Check size={11} /> : index}
      </span>
    );
  }

  return (
    <div className="flex h-full flex-col items-center justify-center gap-3">
      <div className="text-center">
        <h2 className="text-lg font-semibold">开始一段团队对话</h2>
        <p className="mt-1 text-[12px] text-ink-muted">
          完成下面四步，进度 {doneCount}/4
        </p>
      </div>
      <div className="w-full max-w-md space-y-2">
        {steps.provider ? (
          <div className={stepClass(true)}>
            {marker(true, 1)}
            <span className="flex-1">配置模型供应商</span>
            <Link to="/models" className="text-[11px] underline">
              查看
            </Link>
          </div>
        ) : (
          <Link to="/models" className={stepClass(false)}>
            {marker(false, 1)}
            <span className="flex-1">配置模型供应商</span>
            <span className="text-[11px] text-ink-subtle">去配置 →</span>
          </Link>
        )}

        {steps.agent ? (
          <div className={stepClass(true)}>
            {marker(true, 2)}
            <span className="flex-1">创建 Agent</span>
            <Link to="/agents" className="text-[11px] underline">
              查看
            </Link>
          </div>
        ) : (
          <Link to="/agents" className={stepClass(false)}>
            {marker(false, 2)}
            <span className="flex-1">创建 Agent</span>
            <span className="text-[11px] text-ink-subtle">去创建 →</span>
          </Link>
        )}

        <button
          type="button"
          className={`w-full ${stepClass(steps.team)}`}
          onClick={onOpenTeams}
        >
          {marker(steps.team, 3)}
          <span className="flex-1">组建团队（1–8 名成员）</span>
          <span className="text-[11px] text-ink-subtle">
            {steps.team ? "查看" : "去创建 →"}
          </span>
        </button>

        <button
          type="button"
          className={`w-full ${stepClass(steps.conversation)}`}
          onClick={onOpenConversation}
        >
          {marker(steps.conversation, 4)}
          <span className="flex-1">创建会话并选择工作目录</span>
          <span className="text-[11px] text-ink-subtle">
            {steps.conversation ? "查看" : "去创建 →"}
          </span>
        </button>
      </div>
      {steps.conversation && (
        <p className="text-[11px] text-ink-subtle">
          从左侧会话列表打开已有会话。
        </p>
      )}
    </div>
  );
}
