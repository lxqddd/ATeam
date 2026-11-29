import { ThemeSwitcher } from "../../components/ThemeSwitcher";
import { useSettingsStore } from "../../stores/settings";
import { BackgroundSetting } from "./BackgroundSetting";
import { DataSettings } from "./DataSettings";
import { LeadModelSetting } from "./LeadModelSetting";

export function SettingsPage() {
  const settings = useSettingsStore((s) => s.settings);

  return (
    <div className="h-full overflow-y-auto p-6">
      <h1 className="text-lg font-semibold">设置</h1>
      <p className="mt-1 text-sm text-ink-muted">外观、主 Agent 与数据。</p>

      <section
        id="appearance"
        className="mt-6 rounded-xl border border-line bg-[var(--cd-settings-card-bg)] p-4"
      >
        <h2 className="text-sm font-medium">外观</h2>
        <p className="mt-1 text-xs text-ink-muted">
          主题会立即生效并保存在本地。
        </p>
        <ThemeSwitcher />
      </section>

      <section className="mt-4 rounded-xl border border-line bg-[var(--cd-settings-card-bg)] p-4">
        <h2 className="text-sm font-medium">图片背景</h2>
        <p className="mt-1 text-xs text-ink-muted">
          选择预设或上传图片，导入的图片会压缩后保存在本地。
        </p>
        {settings ? (
          <BackgroundSetting settings={settings} />
        ) : (
          <p className="mt-3 text-[12px] text-ink-subtle">加载中…</p>
        )}
      </section>

      <section className="mt-4 rounded-xl border border-line bg-[var(--cd-settings-card-bg)] p-4">
        <h2 className="text-sm font-medium">主 Agent</h2>
        <p className="mt-1 text-xs text-ink-muted">
          主 Agent 负责路由与兜底；未配置模型时无法发送消息。
        </p>
        <LeadModelSetting />
      </section>

      <section className="mt-4 rounded-xl border border-line bg-[var(--cd-settings-card-bg)] p-4">
        <h2 className="text-sm font-medium">数据</h2>
        <p className="mt-1 text-xs text-ink-muted">
          打开数据目录，或导出可迁移的完整数据与脱敏诊断包。
        </p>
        <DataSettings />
      </section>
    </div>
  );
}
