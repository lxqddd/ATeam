import { Outlet, useLocation } from "react-router-dom";
import { Panel } from "./Panel";
import { Rail } from "./Rail";
import { TitleBar } from "./TitleBar";
import { Workspace } from "./Workspace";
import { ConversationsPanel } from "../../pages/chat/ConversationsPanel";
import { useI18n } from "../../lib/useI18n";
import { useUiStore } from "../../stores/ui";

const meta: Record<string, { title: string; panel: string }> = {
  "/agents": { title: "shell.title.agents", panel: "shell.panel.agents" },
  "/chat": { title: "shell.title.chat", panel: "shell.panel.chat" },
  "/models": { title: "shell.title.models", panel: "shell.panel.models" },
  "/settings": { title: "shell.title.settings", panel: "shell.panel.settings" },
};

const settingsNav = [
  "shell.settings.appearance",
  "shell.settings.lead",
  "shell.settings.data",
  "shell.settings.diagnostics",
  "shell.settings.about",
];

function PanelBody({ path }: { path: string }) {
  const { t } = useI18n();
  if (path.startsWith("/chat")) {
    return <ConversationsPanel />;
  }
  if (path === "/settings") {
    return (
      <nav className="flex flex-col gap-1 px-1 py-1">
        {settingsNav.map((key) => (
          <div
            key={key}
            className="rounded-[10px] px-2 py-1.5 text-[13px] text-ink-muted"
          >
            {t(key)}
          </div>
        ))}
      </nav>
    );
  }

  const empty =
    path === "/agents"
      ? "shell.empty.agents"
      : path.startsWith("/chat")
        ? "shell.empty.chat"
        : "shell.empty.models";

  return (
    <div className="px-2 py-3">
      <div className="rounded-lg border border-dashed border-line px-3 py-4 text-center text-[12px] text-ink-subtle">
        {t(empty)}
      </div>
    </div>
  );
}

export function AppShell() {
  const { t } = useI18n();
  const collapsed = useUiStore((s) => s.panelCollapsed);
  const path = useLocation().pathname;
  const current = meta[path] ?? meta["/chat"];

  return (
    <div className="app-shell flex h-dvh flex-col bg-canvas-subtle text-ink">
      <TitleBar title={t(current.title)} />
      <div className="flex min-h-0 flex-1">
        <Rail />
        {!collapsed && (
          <Panel title={t(current.panel)}>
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
