import { ThemeSwitcher } from "../../components/ThemeSwitcher";
import { LeadModelSetting } from "./LeadModelSetting";

export function SettingsPage() {
  return (
    <div className="h-full overflow-y-auto p-6">
      <h1 className="text-lg font-semibold">设置</h1>
      <p className="mt-1 text-sm text-ink-muted">外观、主 Agent 与数据。</p>

      <section
        id="appearance"
        className="mt-6 rounded-xl border border-line bg-surface p-4"
      >
        <h2 className="text-sm font-medium">外观</h2>
        <p className="mt-1 text-xs text-ink-muted">
          主题会立即生效并保存在本地。
        </p>
        <ThemeSwitcher />
      </section>

      <section className="mt-4 rounded-xl border border-line bg-surface p-4">
        <h2 className="text-sm font-medium">主 Agent</h2>
        <p className="mt-1 text-xs text-ink-muted">
          主 Agent 负责路由与兜底；未配置模型时无法发送消息。
        </p>
        <LeadModelSetting />
      </section>

      <section className="mt-4 rounded-xl border border-line bg-surface p-4">
        <h2 className="text-sm font-medium">数据</h2>
        <p className="mt-1 text-xs text-ink-muted">
          数据目录与导出将在后续里程碑提供。
        </p>
      </section>
    </div>
  );
}
