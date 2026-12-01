import { Outlet, useLocation, useNavigate } from "react-router-dom";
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
  { id: "appearance", key: "shell.settings.appearance" },
  { id: "lead", key: "shell.settings.lead" },
  { id: "data", key: "shell.settings.data" },
  { id: "diagnostics", key: "shell.settings.diagnostics" },
  { id: "about", key: "shell.settings.about" },
];

function SettingsNav() {
  const { t } = useI18n();
  const navigate = useNavigate();
  const hash = useLocation().hash;
  const activeID = hash ? hash.slice(1) : "appearance";

  return (
    <nav className="flex flex-col gap-1 px-1 py-1">
      {settingsNav.map(({ id, key }) => (
        <button
          key={id}
          type="button"
          aria-current={activeID === id ? "true" : undefined}
          className={[
            "rounded-[10px] px-2 py-1.5 text-left text-[13px]",
            activeID === id
              ? "bg-[var(--cd-color-nav-bg)] text-ink"
              : "text-ink-muted hover:bg-[var(--cd-color-nav-bg)]",
          ].join(" ")}
          onClick={() => navigate(`/settings#${id}`)}
        >
          {t(key)}
        </button>
      ))}
    </nav>
  );
}

function PanelBody({ path }: { path: string }) {
  const { t } = useI18n();
  if (path.startsWith("/chat")) {
    return <ConversationsPanel />;
  }
  if (path === "/settings") {
    return <SettingsNav />;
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
