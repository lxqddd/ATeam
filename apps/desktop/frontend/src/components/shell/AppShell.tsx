import { Outlet, useLocation } from "react-router-dom";
import { Panel } from "./Panel";
import { Rail } from "./Rail";
import { TitleBar } from "./TitleBar";
import { Workspace } from "./Workspace";
import { ConversationsPanel } from "../../pages/chat/ConversationsPanel";
import { useUiStore } from "../../stores/ui";

const meta: Record<string, { title: string; panel: string }> = {
  "/agents": { title: "Agents", panel: "Agents" },
  "/chat": { title: "会话", panel: "会话" },
  "/models": { title: "模型供应商", panel: "供应商" },
  "/settings": { title: "设置", panel: "设置" },
};

function PanelBody({ path }: { path: string }) {
  if (path.startsWith("/chat")) {
    return <ConversationsPanel />;
  }
  if (path === "/settings") {
    return (
      <nav className="flex flex-col gap-1 px-1 py-1">
        {["外观", "主 Agent", "数据", "诊断", "关于"].map((label) => (
          <div
            key={label}
            className="rounded-[10px] px-2 py-1.5 text-[13px] text-ink-muted"
          >
            {label}
          </div>
        ))}
      </nav>
    );
  }

  const empty =
    path === "/agents"
      ? "还没有 Agent"
      : path.startsWith("/chat")
        ? "还没有会话"
        : "还没有供应商";

  return (
    <div className="px-2 py-3">
      <div className="rounded-lg border border-dashed border-line px-3 py-4 text-center text-[12px] text-ink-subtle">
        {empty}
      </div>
    </div>
  );
}

export function AppShell() {
  const collapsed = useUiStore((s) => s.panelCollapsed);
  const path = useLocation().pathname;
  const current = meta[path] ?? meta["/chat"];

  return (
    <div className="app-shell flex h-dvh flex-col bg-canvas-subtle text-ink">
      <TitleBar title={current.title} />
      <div className="flex min-h-0 flex-1">
        <Rail />
        {!collapsed && (
          <Panel title={current.panel}>
            <PanelBody path={path} />
          </Panel>
        )}
        <Workspace joined={!collapsed}>
          <Outlet />
        </Workspace>
      </div>
    </div>
  );
}
