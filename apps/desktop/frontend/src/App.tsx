import { lazy, Suspense, useEffect } from "react";
import { HashRouter, Navigate, Route, Routes } from "react-router-dom";
import { AppShell } from "./components/shell/AppShell";
import { useI18n } from "./lib/useI18n";
import { useSettingsStore } from "./stores/settings";

const AgentsPage = lazy(() =>
  import("./pages/agents/AgentsPage").then((module) => ({
    default: module.AgentsPage,
  })),
);
const ChatPage = lazy(() =>
  import("./pages/chat/ChatPage").then((module) => ({
    default: module.ChatPage,
  })),
);
const ModelsPage = lazy(() =>
  import("./pages/models/ModelsPage").then((module) => ({
    default: module.ModelsPage,
  })),
);
const SettingsPage = lazy(() =>
  import("./pages/settings/SettingsPage").then((module) => ({
    default: module.SettingsPage,
  })),
);

function PageLoading() {
  const { t } = useI18n();
  return (
    <div className="grid h-dvh place-items-center bg-canvas-subtle text-[12px] text-ink-subtle">
      {t("common.loading")}
    </div>
  );
}

export default function App() {
  const load = useSettingsStore((s) => s.load);

  useEffect(() => {
    void load();
  }, [load]);

  return (
    <HashRouter>
      <Suspense fallback={<PageLoading />}>
        <Routes>
          <Route element={<AppShell />}>
            <Route index element={<Navigate to="/chat" replace />} />
            <Route path="/agents" element={<AgentsPage />} />
            <Route path="/chat" element={<ChatPage />} />
            <Route path="/chat/:conversationId" element={<ChatPage />} />
            <Route path="/models" element={<ModelsPage />} />
            <Route path="/settings" element={<SettingsPage />} />
          </Route>
        </Routes>
      </Suspense>
    </HashRouter>
  );
}
