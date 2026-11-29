# ATeam M0 脚手架实施计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 搭起可运行的 ATeam v4 桌面骨架：Wails v3 + React 19 + Tailwind 4 + nomi 主题 + SQLite + pi RPC 假进程流式演示。

**Architecture:** Wails v3 承载 Go 内核与 React 前端；Go 通过 Wails services 暴露方法、通过 events 推送流式事件；pi 以 `--mode rpc` 子进程运行，M0 用 `cmd/fakepi` 验证协议与事件链路。

**Tech Stack:** Go 1.26.x、Wails v3.1.x、React 19、TypeScript 5.9、Vite 8、Tailwind CSS 4、modernc.org/sqlite、Vitest + Testing Library。

## Global Constraints

- 本机环境：Go 1.26.2、Node 26.3.0、pnpm 10.17.1；Wails CLI 需安装 v3.1.x。
- 所有 Go 下载命令加 `GOPROXY=https://goproxy.cn`；模块路径 `github.com/lxqddd/ATeam`。
- 设计文档：`docs/superpowers/specs/2026-11-28-ateam-multi-agent-design.md`，实现与文档冲突时以文档为准。
- 不修改 `archive/*`、`ui/nomi-alignment` 分支；新代码只进 `master`。
- 主题令牌直接来自 nomi（MIT），保留来源注释；pi 为 MIT。
- 任何日志、错误、测试输出不得包含 API Key 明文。
- 打包保持未签名；M0 只做本地 `wails3 build` 验证，不做发布。
- 文本编码 UTF-8；Go 代码使用 `gofmt`；前端使用 Prettier 默认风格。
- 仓库为 pnpm workspace monorepo：`apps/desktop`（Wails + React）、`packages/shared`（共享 TS 类型）；根目录 ESLint 9 flat config。
- 所有 `frontend/` 路径均指 `apps/desktop/frontend/`；`main.go` 在 `apps/desktop/`，`go.mod` 在仓库根目录。

> **结构更新（2026-11-28）**：按用户要求改为 pnpm workspace monorepo。脚手架与 Wails 项目在 `apps/desktop/`，共享 TS 包在 `packages/shared/`；`go.mod` 在仓库根目录；根目录使用 ESLint 9 flat config。下文未特别标注的 `frontend/` 均指 `apps/desktop/frontend/`。

## 后续里程碑（本计划之外）

M0 完成后，以下里程碑各自单独写计划；M0 的 Task 8 结束前先完成设计文档第 14 节的四项验证。

- **M1 供应商与 Agent**：供应商 CRUD、预设目录、auth.json、供应商级连通性测试（DeepSeek 优先）、模型拉取、`models.json` 生成；主 Agent 模型设置；Agent CRUD、头像、供应商→模型级联、工具档位；对应页面。
- **M2 团队会话**：Team/Conversation/Message 持久化；真实 pi RPC 会话续接；`@` 提及；内置主 Agent 路由与兜底；并行、停止、重试、换人、软删除、队列、未读、四步引导；会话页与团队面板。
- **M3 打磨**：图片主题；Markdown/代码/工具渲染；上下文占用；文案抽离；未签名打包。

## M0 结束时的文件结构

```text
ATeam/
├── apps/
│   └── desktop/
│       ├── main.go
│       ├── Taskfile.yml
│       ├── build/                      # Wails 构建资源
│       └── frontend/
│           ├── package.json
│           ├── vite.config.ts
│           ├── vitest.config.ts
│           ├── tsconfig.json
│           ├── index.html
│           ├── bindings/               # wails3 生成
│           └── src/
│               ├── main.tsx
│               ├── App.tsx
│               ├── routes.tsx
│               ├── test-setup.ts
│               ├── styles/{tokens.css,main.css}
│               ├── lib/{theme.ts,theme.test.ts,api.ts,events.ts}
│               ├── stores/{theme.ts,ui.ts}
│               ├── components/shell/{AppShell.tsx,TitleBar.tsx,Rail.tsx,Panel.tsx,Workspace.tsx}
│               └── pages/{agents,chat,models,settings}/*.tsx
├── packages/
│   └── shared/
│       ├── package.json
│       ├── tsconfig.json
│       └── src/index.ts
├── cmd/fakepi/main.go          # 假 pi RPC 进程
├── internal/
│   ├── app/{paths.go,logging.go,paths_test.go,logging_test.go}
│   ├── api/{settings.go,chat.go,api_test.go}
│   ├── store/{store.go,settings.go,migrations/0001_init.sql,store_test.go,settings_test.go}
│   ├── pihost/{client.go,protocol.go,client_test.go}
│   └── agent/{runner.go,runner_test.go}
├── go.mod
├── package.json
├── pnpm-workspace.yaml
├── eslint.config.mjs
├── tsconfig.base.json
├── LICENSE
└── docs/
```

---

### Task 1: 初始化 Wails + React + Tailwind 工程

**Files:**
- Create: `go.mod`、`apps/desktop/main.go`、`apps/desktop/Taskfile.yml`、`apps/desktop/build/`、`apps/desktop/frontend/`、根目录 `package.json`、`pnpm-workspace.yaml`、`eslint.config.mjs`、`tsconfig.base.json`、`packages/shared/`、`LICENSE`
- Modify: `apps/desktop/frontend/package.json`、`apps/desktop/frontend/vite.config.ts`、`apps/desktop/frontend/tsconfig.json`、`apps/desktop/frontend/index.html`、`apps/desktop/frontend/src/main.tsx`
- Test: `pnpm lint`、`pnpm typecheck`、`cd apps/desktop && wails3 build`

**Interfaces:**
- Consumes: 无
- Produces: 可运行的 Wails 窗口；`frontend/src/main.tsx` 挂载 `<App/>`；`frontend/bindings/` 由 CLI 生成。

- [ ] **Step 1: 安装 Wails CLI**

```bash
GOPROXY=https://goproxy.cn GOSUMDB=off go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
wails3 version
```

Expected: 输出版本号 `v3.1.0`（或 `3.1.0`）。

- [ ] **Step 2: 在临时目录生成 React 模板并放入 monorepo**

```bash
rm -rf /tmp/ateam-scaffold
mkdir -p /tmp/ateam-scaffold
(cd /tmp/ateam-scaffold && GOPROXY=https://goproxy.cn GOSUMDB=off wails3 init -n ATeam -t react -p main -mod github.com/lxqddd/ATeam -d . -skipgomodtidy)
mkdir -p apps/desktop packages/shared
cp -R /tmp/ateam-scaffold/ATeam/build apps/desktop/
cp -R /tmp/ateam-scaffold/ATeam/frontend apps/desktop/
cp /tmp/ateam-scaffold/ATeam/main.go apps/desktop/main.go
cp /tmp/ateam-scaffold/ATeam/Taskfile.yml apps/desktop/Taskfile.yml
cp /tmp/ateam-scaffold/ATeam/go.mod ./go.mod
cp /tmp/ateam-scaffold/ATeam/go.sum ./go.sum
cp /tmp/ateam-scaffold/ATeam/frontend/.npmrc .npmrc
git show ui/nomi-alignment:LICENSE > LICENSE
```

Expected: `apps/desktop/` 下出现 Wails 项目与 `frontend/`；仓库根目录出现 `go.mod`、`go.sum`、`.npmrc`、`LICENSE`。

- [ ] **Step 3: 替换模板演示代码**

`apps/desktop/main.go`：

```go
package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app := application.New(application.Options{
		Name:        "ATeam",
		Description: "Local-first multi-agent collaboration workspace",
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:  "ATeam",
		Width:  1440,
		Height: 900,
		URL:    "/",
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 44,
			TitleBar:                application.MacTitleBarHiddenInset,
			Backdrop:                application.MacBackdropTranslucent,
		},
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

删除模板自带的 `greetservice.go` 及其测试（若存在），删除 `main.go` 中的 `time` 事件与 `GreetService` 引用。

从旧仓库提取 Apache-2.0 许可证：

```bash
git show ui/nomi-alignment:LICENSE > LICENSE
head -3 LICENSE
```

Expected: 输出包含 `Apache License` 与 `Version 2.0`。

- [ ] **Step 4: 升级前端依赖并加入 Tailwind**

```bash
cd apps/desktop/frontend
pnpm add react@^19 react-dom@^19
pnpm add -D tailwindcss @tailwindcss/vite @types/react@^19 @types/react-dom@^19
pnpm add -D @vitejs/plugin-react@^6 typescript@^5.9 vite@^8
```

在仓库根目录安装 ESLint 工具链：

```bash
pnpm add -Dw eslint@^9.39.0 @eslint/js@^9.39.0 typescript-eslint eslint-plugin-react eslint-plugin-react-hooks eslint-plugin-react-refresh globals typescript
```

Expected: `pnpm-lock.yaml` 生成，无 peer dependency 错误；ESLint 9 与 `eslint-plugin-react` 兼容。

- [ ] **Step 5: 配置 Vite、Tailwind 与 Vitest**

`frontend/vite.config.ts`：

```ts
import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";
import wails from "@wailsio/runtime/plugins/vite";

export default defineConfig({
  server: {
    host: "127.0.0.1",
    port: Number(process.env.WAILS_VITE_PORT) || 9245,
    strictPort: true,
  },
  plugins: [react(), tailwindcss(), wails("./bindings")],
});
```

`frontend/vitest.config.ts`：

```ts
import { defineConfig } from "vitest/config";
import react from "@vitejs/plugin-react";

export default defineConfig({
  plugins: [react()],
  test: {
    environment: "jsdom",
    globals: true,
    setupFiles: ["./src/test-setup.ts"],
  },
});
```

`frontend/src/test-setup.ts`：

```ts
import "@testing-library/jest-dom/vitest";
```

`frontend/src/styles/main.css`：

```css
@import "tailwindcss";
```

`frontend/src/main.tsx`：

```tsx
import React from "react";
import ReactDOM from "react-dom/client";
import { App } from "./App";
import "./styles/main.css";

ReactDOM.createRoot(document.getElementById("root")!).render(
  <React.StrictMode>
    <App />
  </React.StrictMode>,
);
```

`frontend/src/App.tsx`（临时占位，Task 3 替换）：

```tsx
export function App() {
  return <div className="p-6 text-sm">ATeam</div>;
}
```

`frontend/index.html`：把 `<title>` 改为 `ATeam`，确认存在 `<div id="root"></div>` 与 `<script type="module" src="/src/main.tsx"></script>`。

- [ ] **Step 6: 构建验证**

```bash
pnpm install
pnpm lint
pnpm typecheck
pnpm build:frontend
GOPROXY=https://goproxy.cn GOSUMDB=off go mod tidy
GOPROXY=https://goproxy.cn GOSUMDB=off go build ./apps/desktop
(cd apps/desktop && GOPROXY=https://goproxy.cn GOSUMDB=off wails3 build)
```

Expected: ESLint 与 TypeScript 通过；`apps/desktop/frontend/dist` 生成；`apps/desktop/bin/ateam` 生成。`go build ./...` 会误扫 `apps/desktop/build/ios` 的 Wails 平台辅助包，因此 Go 构建目标是 `./apps/desktop`。

- [ ] **Step 7: 提交**

```bash
git add go.mod go.sum package.json pnpm-workspace.yaml pnpm-lock.yaml eslint.config.mjs tsconfig.base.json .npmrc .gitignore LICENSE apps packages
git commit -m "chore: scaffold Wails v3 + React 19 + Tailwind 4 monorepo"
```

---

### Task 2: nomi 主题令牌与主题运行时

**Files:**
- Create: `frontend/src/styles/tokens.css`、`frontend/src/lib/theme.ts`、`frontend/src/lib/theme.test.ts`、`frontend/src/stores/theme.ts`
- Modify: `frontend/src/styles/main.css`、`frontend/index.html`

**Interfaces:**
- Consumes: Task 1 的 Vite/Tailwind 配置
- Produces:
  - `type ThemeId = "light" | "dark" | "sunset" | "cream" | "mist" | "ink" | "graphite"`
  - `type ThemePref = "system" | ThemeId`
  - `resolveTheme(pref: ThemePref, prefersDark: boolean): ThemeId`
  - `useThemeStore`：`{ pref, resolved, setPref(pref), syncSystem() }`

- [ ] **Step 1: 写失败测试**

`frontend/src/lib/theme.test.ts`：

```ts
import { describe, expect, it } from "vitest";
import { isDark, resolveTheme, THEMES } from "./theme";

describe("resolveTheme", () => {
  it("returns explicit theme as-is", () => {
    expect(resolveTheme("sunset", true)).toBe("sunset");
  });

  it("resolves system dark to graphite", () => {
    expect(resolveTheme("system", true)).toBe("graphite");
  });

  it("resolves system light to cream", () => {
    expect(resolveTheme("system", false)).toBe("cream");
  });

  it("marks the three dark themes", () => {
    expect(THEMES.filter(isDark)).toEqual(["dark", "ink", "graphite"]);
  });
});
```

- [ ] **Step 2: 运行测试确认失败**

```bash
cd frontend && pnpm vitest run src/lib/theme.test.ts
```

Expected: FAIL，提示找不到 `./theme`。

- [ ] **Step 3: 实现主题解析**

`frontend/src/lib/theme.ts`：

```ts
export const THEMES = [
  "light",
  "dark",
  "sunset",
  "cream",
  "mist",
  "ink",
  "graphite",
] as const;

export type ThemeId = (typeof THEMES)[number];
export type ThemePref = "system" | ThemeId;

const DARK: ReadonlySet<ThemeId> = new Set(["dark", "ink", "graphite"]);

export function resolveTheme(pref: ThemePref, prefersDark: boolean): ThemeId {
  if (pref === "system") return prefersDark ? "graphite" : "cream";
  return pref;
}

export function isDark(theme: ThemeId): boolean {
  return DARK.has(theme);
}

export function isValidPref(value: unknown): value is ThemePref {
  return (
    value === "system" ||
    (typeof value === "string" && (THEMES as readonly string[]).includes(value))
  );
}
```

- [ ] **Step 4: 运行测试确认通过**

```bash
cd frontend && pnpm vitest run src/lib/theme.test.ts
```

Expected: 4 tests PASS。

- [ ] **Step 5: 引入 nomi 令牌**

```bash
mkdir -p frontend/src/styles
curl -fsSL https://raw.githubusercontent.com/lxqddd/nomi-ai/main/packages/ui/src/tokens.css -o frontend/src/styles/tokens.css
printf '/* Adapted from lxqddd/nomi-ai packages/ui/src/tokens.css (MIT). */\n' | cat - frontend/src/styles/tokens.css > /tmp/ateam-tokens.css
mv /tmp/ateam-tokens.css frontend/src/styles/tokens.css
```

Expected: 文件包含 `[data-theme='sunset']`、`[data-theme='graphite']`、`html[data-chat-bg]`。

- [ ] **Step 6: 配置 Tailwind 令牌映射与基础样式**

`frontend/src/styles/main.css`：

```css
@import "tailwindcss";
@import "./tokens.css";

@custom-variant dark (&:where(.dark, .dark *));

@theme inline {
  --color-canvas: var(--cd-color-bg);
  --color-canvas-subtle: var(--cd-color-bg-subtle);
  --color-surface: var(--cd-color-surface);
  --color-raised: var(--cd-color-surface-raised);
  --color-sunken: var(--cd-color-surface-sunken);
  --color-ink: var(--cd-color-text);
  --color-ink-muted: var(--cd-color-text-muted);
  --color-ink-subtle: var(--cd-color-text-subtle);
  --color-line: var(--cd-color-border);
  --color-line-subtle: var(--cd-color-border-subtle);
  --color-accent: var(--cd-color-accent);
  --color-accent-strong: var(--cd-color-accent-strong);
  --color-accent-soft: var(--cd-color-accent-soft);
  --color-danger: var(--cd-color-danger);
  --color-success: var(--cd-color-success);
  --color-warning: var(--cd-color-warning);
  --color-info: var(--cd-color-info);
  --radius-xs: var(--cd-radius-xs);
  --radius-sm: var(--cd-radius-sm);
  --radius-md: var(--cd-radius-md);
  --radius-lg: var(--cd-radius-lg);
  --radius-xl: var(--cd-radius-xl);
  --font-sans: var(--cd-font-sans);
  --font-mono: var(--cd-font-mono);
}

@layer base {
  html,
  body,
  #root {
    height: 100%;
  }

  body {
    margin: 0;
    background: var(--cd-panel-bg-subtle);
    color: var(--cd-color-text);
    font: var(--cd-text-body);
    -webkit-font-smoothing: antialiased;
  }

  ::selection {
    background: var(--cd-color-selected-bg);
    color: var(--cd-color-selected-text);
  }

  :focus-visible {
    outline: 2px solid var(--cd-color-accent-strong);
    outline-offset: 2px;
  }
}
```

- [ ] **Step 7: 主题 store 与首帧脚本**

`frontend/src/stores/theme.ts`：

```ts
import { create } from "zustand";
import {
  isDark,
  isValidPref,
  resolveTheme,
  type ThemeId,
  type ThemePref,
} from "../lib/theme";

const STORAGE_KEY = "ateam.theme";

function systemPrefersDark(): boolean {
  return window.matchMedia?.("(prefers-color-scheme: dark)").matches ?? false;
}

function storedPref(): ThemePref {
  const raw = localStorage.getItem(STORAGE_KEY);
  return isValidPref(raw) ? raw : "light";
}

export function applyTheme(theme: ThemeId) {
  const root = document.documentElement;
  root.dataset.theme = theme;
  root.classList.toggle("dark", isDark(theme));
  root.style.colorScheme = isDark(theme) ? "dark" : "light";
}

type ThemeState = {
  pref: ThemePref;
  resolved: ThemeId;
  setPref: (pref: ThemePref) => void;
  syncSystem: () => void;
};

export const useThemeStore = create<ThemeState>((set, get) => ({
  pref: storedPref(),
  resolved: resolveTheme(storedPref(), systemPrefersDark()),
  setPref: (pref) => {
    localStorage.setItem(STORAGE_KEY, pref);
    const resolved = resolveTheme(pref, systemPrefersDark());
    applyTheme(resolved);
    set({ pref, resolved });
  },
  syncSystem: () => {
    if (get().pref !== "system") return;
    const resolved = resolveTheme("system", systemPrefersDark());
    applyTheme(resolved);
    set({ resolved });
  },
}));

applyTheme(useThemeStore.getState().resolved);
```

在 `frontend/index.html` 的 `<head>` 中加入首帧脚本：

```html
<script>
  (function () {
    try {
      var pref = localStorage.getItem("ateam.theme") || "light";
      var dark = window.matchMedia("(prefers-color-scheme: dark)").matches;
      var theme = pref === "system" ? (dark ? "graphite" : "cream") : pref;
      document.documentElement.dataset.theme = theme;
      document.documentElement.classList.toggle(
        "dark",
        theme === "dark" || theme === "ink" || theme === "graphite",
      );
      document.documentElement.style.colorScheme =
        theme === "dark" || theme === "ink" || theme === "graphite" ? "dark" : "light";
    } catch (e) {}
  })();
</script>
```

- [ ] **Step 8: 验证并提交**

```bash
cd frontend && pnpm vitest run src/lib/theme.test.ts && pnpm build
cd .. && git add frontend
git commit -m "feat(theme): port nomi tokens and add theme runtime"
```

---

### Task 3: 应用外壳与路由

**Files:**
- Create: `frontend/src/App.tsx`、`frontend/src/components/shell/{AppShell,TitleBar,Rail,Panel,Workspace}.tsx`、`frontend/src/stores/ui.ts`、`frontend/src/pages/{agents/AgentsPage,chat/ChatPage,models/ModelsPage,settings/SettingsPage}.tsx`、`frontend/src/components/shell/AppShell.test.tsx`
- Modify: `frontend/src/main.tsx`（已引用 App）

**Interfaces:**
- Consumes: `useThemeStore`、Tailwind 令牌
- Produces:
  - 路由：`/agents`、`/chat`、`/models`、`/settings`，默认重定向 `/chat`
  - `useUiStore`：`{ panelCollapsed, togglePanel() }`，持久化键 `ateam.sidebar.collapsed`
  - 外壳组件：`AppShell` 使用 `<Outlet/>` 渲染页面

- [ ] **Step 1: 写外壳测试**

`frontend/src/components/shell/AppShell.test.tsx`：

```tsx
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { createMemoryRouter, RouterProvider } from "react-router-dom";
import { describe, expect, it } from "vitest";
import { AppShell } from "./AppShell";

function renderAt(path: string) {
  const router = createMemoryRouter(
    [
      {
        element: <AppShell />,
        children: [
          { path: "/agents", element: <div>agents-page</div> },
          { path: "/chat", element: <div>chat-page</div> },
          { path: "/models", element: <div>models-page</div> },
          { path: "/settings", element: <div>settings-page</div> },
        ],
      },
    ],
    { initialEntries: [path] },
  );
  return render(<RouterProvider router={router} />);
}

describe("AppShell", () => {
  it("renders navigation entries", () => {
    renderAt("/chat");
    expect(screen.getByRole("link", { name: "Agents" })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Chat" })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Models" })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Settings" })).toBeInTheDocument();
  });

  it("toggles the side panel", async () => {
    renderAt("/chat");
    const toggle = screen.getByRole("button", { name: "收起侧栏" });
    await userEvent.click(toggle);
    expect(screen.queryByTestId("side-panel")).not.toBeInTheDocument();
  });
});
```

需要先加 `@testing-library/user-event`：

```bash
cd frontend && pnpm add -D @testing-library/user-event
```

- [ ] **Step 2: 运行测试确认失败**

```bash
cd frontend && pnpm vitest run src/components/shell/AppShell.test.tsx
```

Expected: FAIL，找不到 `AppShell`。

- [ ] **Step 3: 实现 UI store**

`frontend/src/stores/ui.ts`：

```ts
import { create } from "zustand";

const STORAGE_KEY = "ateam.sidebar.collapsed";

type UiState = {
  panelCollapsed: boolean;
  togglePanel: () => void;
};

export const useUiStore = create<UiState>((set, get) => ({
  panelCollapsed: localStorage.getItem(STORAGE_KEY) === "1",
  togglePanel: () => {
    const next = !get().panelCollapsed;
    localStorage.setItem(STORAGE_KEY, next ? "1" : "0");
    set({ panelCollapsed: next });
  },
}));
```

- [ ] **Step 4: 实现外壳组件**

`frontend/src/components/shell/TitleBar.tsx`：

```tsx
import type { CSSProperties } from "react";
import { PanelLeftClose, PanelLeftOpen } from "lucide-react";
import { useUiStore } from "../../stores/ui";

const drag: CSSProperties = { "--wails-draggable": "drag" } as CSSProperties;
const noDrag: CSSProperties = { "--wails-draggable": "no-drag" } as CSSProperties;

export function TitleBar() {
  const collapsed = useUiStore((s) => s.panelCollapsed);
  const toggle = useUiStore((s) => s.togglePanel);
  return (
    <header className="flex h-11 shrink-0 items-center gap-2 px-3" style={drag}>
      <button
        type="button"
        aria-label={collapsed ? "展开侧栏" : "收起侧栏"}
        className="grid size-7 place-items-center rounded-md text-ink-muted hover:bg-[var(--cd-color-nav-bg)]"
        style={noDrag}
        onClick={toggle}
      >
        {collapsed ? <PanelLeftOpen size={16} /> : <PanelLeftClose size={16} />}
      </button>
      <span className="text-[13px] font-medium text-ink">ATeam</span>
    </header>
  );
}
```

`frontend/src/components/shell/Rail.tsx`：

```tsx
import { Bot, MessagesSquare, Plug, Settings } from "lucide-react";
import { NavLink } from "react-router-dom";

const items = [
  { to: "/agents", label: "Agents", icon: Bot },
  { to: "/chat", label: "Chat", icon: MessagesSquare },
  { to: "/models", label: "Models", icon: Plug },
  { to: "/settings", label: "Settings", icon: Settings },
];

export function Rail() {
  return (
    <nav className="flex w-[52px] shrink-0 flex-col items-center gap-1 py-2">
      {items.map(({ to, label, icon: Icon }) => (
        <NavLink
          key={to}
          to={to}
          aria-label={label}
          title={label}
          className={({ isActive }) =>
            [
              "grid size-9 place-items-center rounded-[10px]",
              isActive
                ? "bg-[var(--cd-color-nav-bg)] text-ink"
                : "text-ink-muted hover:bg-[var(--cd-color-nav-bg)]",
            ].join(" ")
          }
        >
          <Icon size={18} />
        </NavLink>
      ))}
    </nav>
  );
}
```

`frontend/src/components/shell/Panel.tsx`：

```tsx
import type { ReactNode } from "react";

export function Panel({ children }: { children?: ReactNode }) {
  return (
    <aside
      data-testid="side-panel"
      className="my-2 w-[260px] shrink-0 overflow-hidden rounded-l-[var(--cd-radius-xl)] border border-r-0 border-[var(--cd-panel-border)] bg-[var(--cd-panel-bg)]"
    >
      <div className="flex h-11 items-center px-4 text-[12px] font-medium tracking-wide text-ink-subtle">
        ATeam
      </div>
      <div className="px-2">{children}</div>
    </aside>
  );
}
```

`frontend/src/components/shell/Workspace.tsx`：

```tsx
import type { ReactNode } from "react";

export function Workspace({ children }: { children: ReactNode }) {
  return (
    <main className="my-2 mr-2 ml-0 min-w-0 flex-1 overflow-hidden rounded-[var(--cd-radius-xl)] border border-[var(--cd-panel-border)] bg-surface shadow-[var(--cd-shadow-sm)]">
      {children}
    </main>
  );
}
```

`frontend/src/components/shell/AppShell.tsx`：

```tsx
import { Outlet, useLocation } from "react-router-dom";
import { Panel } from "./Panel";
import { Rail } from "./Rail";
import { TitleBar } from "./TitleBar";
import { Workspace } from "./Workspace";
import { useUiStore } from "../../stores/ui";

const panelTitle: Record<string, string> = {
  "/agents": "Agents",
  "/chat": "会话",
  "/models": "模型供应商",
  "/settings": "设置",
};

export function AppShell() {
  const collapsed = useUiStore((s) => s.panelCollapsed);
  const path = useLocation().pathname;
  return (
    <div className="flex h-dvh flex-col bg-canvas-subtle text-ink">
      <TitleBar />
      <div className="flex min-h-0 flex-1">
        <Rail />
        {!collapsed && (
          <Panel>
            <div className="px-2 py-1 text-[12px] font-medium text-ink-subtle">
              {panelTitle[path] ?? ""}
            </div>
          </Panel>
        )}
        <Workspace>
          <Outlet />
        </Workspace>
      </div>
    </div>
  );
}
```

- [ ] **Step 5: 实现页面占位与路由**

`frontend/src/pages/agents/AgentsPage.tsx`：

```tsx
export function AgentsPage() {
  return <div className="p-6 text-sm text-ink-muted">Agent 定义页</div>;
}
```

`frontend/src/pages/chat/ChatPage.tsx`：

```tsx
export function ChatPage() {
  return <div className="p-6 text-sm text-ink-muted">Team 会话页</div>;
}
```

`frontend/src/pages/models/ModelsPage.tsx`：

```tsx
export function ModelsPage() {
  return <div className="p-6 text-sm text-ink-muted">模型供应商页</div>;
}
```

`frontend/src/pages/settings/SettingsPage.tsx`：

```tsx
import { THEMES, type ThemeId } from "../../lib/theme";
import { useThemeStore } from "../../stores/theme";

const labels: Record<ThemeId, string> = {
  light: "浅色",
  dark: "深色",
  sunset: "日落橙",
  cream: "奶油",
  mist: "冷雾",
  ink: "暖墨",
  graphite: "石墨",
};

export function SettingsPage() {
  const pref = useThemeStore((s) => s.pref);
  const setPref = useThemeStore((s) => s.setPref);
  return (
    <div className="p-6">
      <h1 className="text-[18px] font-semibold">设置</h1>
      <section className="mt-4">
        <h2 className="text-[13px] font-medium text-ink-muted">外观</h2>
        <div className="mt-2 flex flex-wrap gap-2">
          <button
            type="button"
            className={`rounded-md border px-3 py-1.5 text-[13px] ${
              pref === "system" ? "border-accent text-accent-strong" : "border-line"
            }`}
            onClick={() => setPref("system")}
          >
            跟随系统
          </button>
          {THEMES.map((theme) => (
            <button
              key={theme}
              type="button"
              className={`rounded-md border px-3 py-1.5 text-[13px] ${
                pref === theme ? "border-accent text-accent-strong" : "border-line"
              }`}
              onClick={() => setPref(theme)}
            >
              {labels[theme]}
            </button>
          ))}
        </div>
      </section>
    </div>
  );
}
```

`frontend/src/App.tsx`：

```tsx
import { HashRouter, Navigate, Route, Routes } from "react-router-dom";
import { AppShell } from "./components/shell/AppShell";
import { AgentsPage } from "./pages/agents/AgentsPage";
import { ChatPage } from "./pages/chat/ChatPage";
import { ModelsPage } from "./pages/models/ModelsPage";
import { SettingsPage } from "./pages/settings/SettingsPage";

export function App() {
  return (
    <HashRouter>
      <Routes>
        <Route element={<AppShell />}>
          <Route index element={<Navigate to="/chat" replace />} />
          <Route path="/agents" element={<AgentsPage />} />
          <Route path="/chat" element={<ChatPage />} />
          <Route path="/models" element={<ModelsPage />} />
          <Route path="/settings" element={<SettingsPage />} />
        </Route>
      </Routes>
    </HashRouter>
  );
}
```

- [ ] **Step 6: 运行测试与构建**

```bash
cd frontend && pnpm vitest run src/components/shell/AppShell.test.tsx && pnpm build
```

Expected: 2 tests PASS；构建成功。

- [ ] **Step 7: 提交**

```bash
git add frontend
git commit -m "feat(shell): add nomi-style app shell and routing"
```

---

### Task 4: 应用数据目录与日志

**Files:**
- Create: `internal/app/paths.go`、`internal/app/paths_test.go`、`internal/app/logging.go`、`internal/app/logging_test.go`

**Interfaces:**
- Consumes: 无
- Produces:
  - `app.Dirs{Root, DB, Pi, Sessions, Avatars, Backgrounds string}`
  - `app.EnsureDirs() (Dirs, error)`、`app.EnsureDirsAt(root string) (Dirs, error)`
  - `app.NewLogger(root string) (*slog.Logger, func() error, error)`
  - `app.Redact(secret string) string`

- [ ] **Step 1: 写失败测试**

`internal/app/paths_test.go`：

```go
package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEnsureDirsAt(t *testing.T) {
	root := filepath.Join(t.TempDir(), "ATeam")
	dirs, err := EnsureDirsAt(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{dirs.Root, dirs.Pi, dirs.Sessions, dirs.Avatars, dirs.Backgrounds} {
		info, err := os.Stat(path)
		if err != nil || !info.IsDir() {
			t.Fatalf("expected directory %s, got err=%v", path, err)
		}
	}
	if dirs.DB != filepath.Join(root, "ateam.db") {
		t.Fatalf("unexpected db path: %s", dirs.DB)
	}
}
```

`internal/app/logging_test.go`：

```go
package app

import "testing"

func TestRedact(t *testing.T) {
	if got := Redact("sk-1234567890abcdef"); got != "sk-1***ef" {
		t.Fatalf("unexpected redaction: %s", got)
	}
	if got := Redact("short"); got != "***" {
		t.Fatalf("unexpected short redaction: %s", got)
	}
}
```

- [ ] **Step 2: 运行测试确认失败**

```bash
GOPROXY=https://goproxy.cn go test ./internal/app/
```

Expected: FAIL，`undefined: EnsureDirsAt` / `undefined: Redact`。

- [ ] **Step 3: 实现路径与日志**

`internal/app/paths.go`：

```go
package app

import (
	"fmt"
	"os"
	"path/filepath"
)

type Dirs struct {
	Root        string
	DB          string
	Pi          string
	Sessions    string
	Avatars     string
	Backgrounds string
}

func DataDir(base string) string {
	return filepath.Join(base, "ATeam")
}

func EnsureDirs() (Dirs, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return Dirs{}, fmt.Errorf("resolve user config dir: %w", err)
	}
	return EnsureDirsAt(DataDir(base))
}

func EnsureDirsAt(root string) (Dirs, error) {
	dirs := Dirs{
		Root:        root,
		DB:          filepath.Join(root, "ateam.db"),
		Pi:          filepath.Join(root, "pi"),
		Sessions:    filepath.Join(root, "pi", "sessions"),
		Avatars:     filepath.Join(root, "avatars"),
		Backgrounds: filepath.Join(root, "backgrounds"),
	}
	for _, dir := range []string{dirs.Root, dirs.Pi, dirs.Sessions, dirs.Avatars, dirs.Backgrounds} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return Dirs{}, fmt.Errorf("create %s: %w", dir, err)
		}
	}
	return dirs, nil
}
```

`internal/app/logging.go`：

```go
package app

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
)

func NewLogger(root string) (*slog.Logger, func() error, error) {
	path := filepath.Join(root, "ateam.log")
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, nil, err
	}
	writer := io.MultiWriter(os.Stderr, file)
	handler := slog.NewJSONHandler(writer, &slog.HandlerOptions{Level: slog.LevelInfo})
	return slog.New(handler), file.Close, nil
}

func Redact(secret string) string {
	if secret == "" {
		return ""
	}
	if len(secret) <= 8 {
		return "***"
	}
	return secret[:4] + "***" + secret[len(secret)-2:]
}
```

- [ ] **Step 4: 运行测试确认通过**

```bash
GOPROXY=https://goproxy.cn go test ./internal/app/
```

Expected: PASS。

- [ ] **Step 5: 提交**

```bash
git add internal/app
git commit -m "feat(app): add data directories and logger"
```

---

### Task 5: SQLite 存储与迁移

**Files:**
- Create: `internal/store/store.go`、`internal/store/migrations/0001_init.sql`、`internal/store/store_test.go`
- Modify: `go.mod`（加入 `modernc.org/sqlite`）

**Interfaces:**
- Consumes: `app.Dirs.DB`
- Produces:
  - `store.Open(path string) (*sql.DB, error)`：WAL、外键、busy_timeout
  - `store.Migrate(db *sql.DB) error`：按 `migrations/*.sql` 文件名前缀顺序执行，记录 `schema_migrations`

- [ ] **Step 1: 写失败测试**

`internal/store/store_test.go`：

```go
package store

import (
	"path/filepath"
	"testing"
)

func TestMigrateCreatesSchema(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}

	for _, table := range []string{
		"agents", "teams", "team_members", "conversations", "messages",
		"conversation_agent_state", "providers", "models", "app_settings",
	} {
		var name string
		err := db.QueryRow(`SELECT name FROM sqlite_master WHERE type='table' AND name=?`, table).Scan(&name)
		if err != nil {
			t.Fatalf("missing table %s: %v", table, err)
		}
	}

	var isSystem int
	if err := db.QueryRow(`SELECT is_system FROM agents WHERE id='__lead__'`).Scan(&isSystem); err != nil {
		t.Fatalf("missing seeded lead agent: %v", err)
	}
	if isSystem != 1 {
		t.Fatalf("lead agent is_system = %d, want 1", isSystem)
	}
}

func TestMigrateIsIdempotent(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(db); err != nil {
		t.Fatalf("second migrate failed: %v", err)
	}
}
```

- [ ] **Step 2: 运行测试确认失败**

```bash
GOPROXY=https://goproxy.cn go test ./internal/store/
```

Expected: FAIL，`undefined: Open`。

- [ ] **Step 3: 实现存储与迁移**

```bash
GOPROXY=https://goproxy.cn go get modernc.org/sqlite@v1.62.0
```

`internal/store/store.go`：

```go
package store

import (
	"database/sql"
	"embed"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"

	_ "modernc.org/sqlite"
)

//go:embed migrations/*.sql
var migrations embed.FS

func Open(path string) (*sql.DB, error) {
	u := url.URL{Scheme: "file", Path: path}
	query := u.Query()
	query.Add("_pragma", "journal_mode(WAL)")
	query.Add("_pragma", "foreign_keys(1)")
	query.Add("_pragma", "busy_timeout(5000)")
	u.RawQuery = query.Encode()

	db, err := sql.Open("sqlite", u.String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func Migrate(db *sql.DB) error {
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (
		version INTEGER PRIMARY KEY,
		applied_at TEXT NOT NULL
	)`); err != nil {
		return err
	}

	entries, err := migrations.ReadDir("migrations")
	if err != nil {
		return err
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".sql") {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)

	for _, name := range names {
		version, err := strconv.Atoi(strings.SplitN(name, "_", 2)[0])
		if err != nil {
			return fmt.Errorf("invalid migration name %s: %w", name, err)
		}
		var applied int
		if err := db.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE version=?`, version).Scan(&applied); err != nil {
			return err
		}
		if applied > 0 {
			continue
		}
		body, err := migrations.ReadFile("migrations/" + name)
		if err != nil {
			return err
		}
		tx, err := db.Begin()
		if err != nil {
			return err
		}
		if _, err := tx.Exec(string(body)); err != nil {
			tx.Rollback()
			return fmt.Errorf("apply %s: %w", name, err)
		}
		if _, err := tx.Exec(`INSERT INTO schema_migrations(version, applied_at) VALUES (?, datetime('now'))`, version); err != nil {
			tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}
```

`internal/store/migrations/0001_init.sql`：

```sql
CREATE TABLE providers (
  id TEXT PRIMARY KEY,
  kind TEXT NOT NULL CHECK (kind IN ('preset', 'custom')),
  preset_key TEXT,
  name TEXT NOT NULL,
  base_url TEXT NOT NULL DEFAULT '',
  api_type TEXT NOT NULL DEFAULT 'openai-completions',
  env_var TEXT NOT NULL DEFAULT '',
  enabled INTEGER NOT NULL DEFAULT 1,
  last_test_status TEXT NOT NULL DEFAULT '',
  last_test_model TEXT NOT NULL DEFAULT '',
  last_tested_at TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

CREATE UNIQUE INDEX idx_providers_preset ON providers(preset_key) WHERE preset_key IS NOT NULL;

CREATE TABLE models (
  id TEXT PRIMARY KEY,
  provider_id TEXT NOT NULL REFERENCES providers(id) ON DELETE CASCADE,
  model_key TEXT NOT NULL,
  display_name TEXT NOT NULL DEFAULT '',
  context_window INTEGER NOT NULL DEFAULT 128000,
  max_tokens INTEGER NOT NULL DEFAULT 16384,
  reasoning INTEGER NOT NULL DEFAULT 0,
  input_modalities TEXT NOT NULL DEFAULT '["text"]',
  cost_json TEXT NOT NULL DEFAULT '{}',
  enabled INTEGER NOT NULL DEFAULT 1
);

CREATE UNIQUE INDEX idx_models_provider_key ON models(provider_id, model_key);

CREATE TABLE agents (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  avatar_path TEXT NOT NULL DEFAULT '',
  role TEXT NOT NULL DEFAULT '',
  description TEXT NOT NULL DEFAULT '',
  system_prompt TEXT NOT NULL DEFAULT '',
  model_id TEXT REFERENCES models(id) ON DELETE SET NULL,
  thinking_level TEXT NOT NULL DEFAULT 'off',
  tools_level TEXT NOT NULL DEFAULT 'none' CHECK (tools_level IN ('none', 'readonly', 'full')),
  enabled INTEGER NOT NULL DEFAULT 1,
  is_system INTEGER NOT NULL DEFAULT 0,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

CREATE TABLE teams (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

CREATE TABLE team_members (
  team_id TEXT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
  agent_id TEXT NOT NULL REFERENCES agents(id) ON DELETE CASCADE,
  sort_order INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (team_id, agent_id)
);

CREATE TABLE conversations (
  id TEXT PRIMARY KEY,
  team_id TEXT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
  title TEXT NOT NULL,
  workspace_path TEXT NOT NULL DEFAULT '',
  archived INTEGER NOT NULL DEFAULT 0,
  last_read_seq INTEGER NOT NULL DEFAULT 0,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

CREATE TABLE messages (
  id TEXT PRIMARY KEY,
  conversation_id TEXT NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
  seq INTEGER NOT NULL,
  role TEXT NOT NULL CHECK (role IN ('user', 'agent', 'system')),
  agent_id TEXT REFERENCES agents(id) ON DELETE SET NULL,
  content_json TEXT NOT NULL DEFAULT '[]',
  content_text TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL DEFAULT 'done' CHECK (status IN ('pending', 'streaming', 'done', 'error', 'stopped', 'deleted')),
  route_json TEXT NOT NULL DEFAULT '',
  usage_json TEXT NOT NULL DEFAULT '',
  error TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

CREATE UNIQUE INDEX idx_messages_conv_seq ON messages(conversation_id, seq);

CREATE TABLE conversation_agent_state (
  conversation_id TEXT NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
  agent_id TEXT NOT NULL REFERENCES agents(id) ON DELETE CASCADE,
  pi_session_path TEXT NOT NULL DEFAULT '',
  last_delivered_seq INTEGER NOT NULL DEFAULT 0,
  last_active_at TEXT NOT NULL DEFAULT '',
  PRIMARY KEY (conversation_id, agent_id)
);

CREATE TABLE app_settings (
  key TEXT PRIMARY KEY,
  value TEXT NOT NULL
);

INSERT INTO agents (
  id, name, avatar_path, role, description, system_prompt, model_id,
  thinking_level, tools_level, enabled, is_system, created_at, updated_at
) VALUES (
  '__lead__', '主 Agent', '', 'lead', '内置主 Agent：负责路由与兜底',
  '', NULL, 'off', 'none', 1, 1, datetime('now'), datetime('now')
);
```

- [ ] **Step 4: 运行测试确认通过**

```bash
GOPROXY=https://goproxy.cn go test ./internal/store/
```

Expected: 2 tests PASS。

- [ ] **Step 5: 提交**

```bash
git add go.mod go.sum internal/store
git commit -m "feat(store): add sqlite schema and migration runner"
```

---

### Task 6: 设置存储与 Wails 设置服务

**Files:**
- Create: `internal/store/settings.go`、`internal/store/settings_test.go`、`internal/api/settings.go`、`internal/api/api_test.go`、`frontend/src/lib/api.ts`、`frontend/src/stores/settings.ts`
- Modify: `main.go`

**Interfaces:**
- Consumes: `store.Open`、`store.Migrate`、`app.EnsureDirs`、`app.NewLogger`
- Produces:
  - `store.SettingsRepo`：`Get(key) (string, bool, error)`、`Set(key, value) error`、`All() (map[string]string, error)`
  - `api.SettingsService`：`GetSettings() (Settings, error)`、`SetTheme(pref string) error`
  - `Settings{Theme, Locale, BackgroundPath, DataDir, Version string}`

- [ ] **Step 1: 写失败测试**

`internal/store/settings_test.go`：

```go
package store

import (
	"path/filepath"
	"testing"
)

func TestSettingsRoundtrip(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}

	repo := NewSettingsRepo(db)
	if err := repo.Set("theme", "sunset"); err != nil {
		t.Fatal(err)
	}
	value, ok, err := repo.Get("theme")
	if err != nil || !ok || value != "sunset" {
		t.Fatalf("unexpected get: value=%q ok=%v err=%v", value, ok, err)
	}
	all, err := repo.All()
	if err != nil || all["theme"] != "sunset" {
		t.Fatalf("unexpected all: %v err=%v", all, err)
	}
}
```

`internal/api/api_test.go`：

```go
package api

import (
	"path/filepath"
	"testing"

	"github.com/lxqddd/ATeam/internal/store"
)

func TestSetThemeValidation(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := store.Migrate(db); err != nil {
		t.Fatal(err)
	}

	svc := NewSettingsService(store.NewSettingsRepo(db), "test-data-dir")
	if err := svc.SetTheme("sunset"); err != nil {
		t.Fatal(err)
	}
	if err := svc.SetTheme("not-a-theme"); err == nil {
		t.Fatal("expected invalid theme error")
	}
	if err := svc.SetLeadModel("model-1"); err != nil {
		t.Fatal(err)
	}
	settings, err := svc.GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if settings.Theme != "sunset" {
		t.Fatalf("unexpected theme: %s", settings.Theme)
	}
	if settings.LeadModelID != "model-1" {
		t.Fatalf("unexpected lead model: %s", settings.LeadModelID)
	}
}
```

- [ ] **Step 2: 运行测试确认失败**

```bash
GOPROXY=https://goproxy.cn go test ./internal/store/ ./internal/api/
```

Expected: FAIL，`undefined: NewSettingsRepo` / `undefined: NewSettingsService`。

- [ ] **Step 3: 实现设置仓库与服务**

`internal/store/settings.go`：

```go
package store

import "database/sql"

type SettingsRepo struct {
	db *sql.DB
}

func NewSettingsRepo(db *sql.DB) *SettingsRepo {
	return &SettingsRepo{db: db}
}

func (r *SettingsRepo) Get(key string) (string, bool, error) {
	var value string
	err := r.db.QueryRow(`SELECT value FROM app_settings WHERE key=?`, key).Scan(&value)
	if err == sql.ErrNoRows {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return value, true, nil
}

func (r *SettingsRepo) Set(key, value string) error {
	_, err := r.db.Exec(
		`INSERT INTO app_settings(key, value) VALUES(?, ?)
		 ON CONFLICT(key) DO UPDATE SET value=excluded.value`,
		key, value,
	)
	return err
}

func (r *SettingsRepo) All() (map[string]string, error) {
	rows, err := r.db.Query(`SELECT key, value FROM app_settings`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	values := map[string]string{}
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			return nil, err
		}
		values[key] = value
	}
	return values, rows.Err()
}
```

`internal/api/settings.go`：

```go
package api

import (
	"fmt"

	"github.com/lxqddd/ATeam/internal/store"
)

var validThemes = map[string]bool{
	"system": true, "light": true, "dark": true, "sunset": true,
	"cream": true, "mist": true, "ink": true, "graphite": true,
}

type Settings struct {
	Theme          string `json:"theme"`
	Locale         string `json:"locale"`
	BackgroundPath string `json:"backgroundPath"`
	LeadModelID    string `json:"leadModelId"`
	DataDir        string `json:"dataDir"`
	Version        string `json:"version"`
}

type SettingsService struct {
	repo    *store.SettingsRepo
	dataDir string
}

func NewSettingsService(repo *store.SettingsRepo, dataDir string) *SettingsService {
	return &SettingsService{repo: repo, dataDir: dataDir}
}

func (s *SettingsService) GetSettings() (Settings, error) {
	values, err := s.repo.All()
	if err != nil {
		return Settings{}, err
	}
	theme := values["theme"]
	if !validThemes[theme] {
		theme = "light"
	}
	locale := values["locale"]
	if locale == "" {
		locale = "zh-CN"
	}
	return Settings{
		Theme:          theme,
		Locale:         locale,
		BackgroundPath: values["backgroundPath"],
		LeadModelID:    values["leadModelId"],
		DataDir:        s.dataDir,
		Version:        "0.1.0",
	}, nil
}

func (s *SettingsService) SetTheme(pref string) error {
	if !validThemes[pref] {
		return fmt.Errorf("invalid theme preference: %s", pref)
	}
	return s.repo.Set("theme", pref)
}

// SetLeadModel stores the global lead model. M0 only persists the value;
// M1 adds model existence and enabled checks once the models table is populated.
func (s *SettingsService) SetLeadModel(modelID string) error {
	return s.repo.Set("leadModelId", modelID)
}
```

- [ ] **Step 4: 在 main.go 中接线**

`main.go` 替换为：

```go
package main

import (
	"embed"
	"log"

	"github.com/lxqddd/ATeam/internal/api"
	"github.com/lxqddd/ATeam/internal/app"
	"github.com/lxqddd/ATeam/internal/store"
	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	dirs, err := app.EnsureDirs()
	if err != nil {
		log.Fatal(err)
	}
	logger, closeLog, err := app.NewLogger(dirs.Root)
	if err != nil {
		log.Fatal(err)
	}
	defer closeLog()
	logger.Info("starting ATeam", "dataDir", dirs.Root)

	db, err := store.Open(dirs.DB)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err := store.Migrate(db); err != nil {
		log.Fatal(err)
	}

	settings := api.NewSettingsService(store.NewSettingsRepo(db), dirs.Root)

	wailsApp := application.New(application.Options{
		Name:        "ATeam",
		Description: "Local-first multi-agent collaboration workspace",
		Logger:      logger,
		Services: []application.Service{
			application.NewService(settings),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	wailsApp.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:  "ATeam",
		Width:  1440,
		Height: 900,
		URL:    "/",
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 44,
			TitleBar:                application.MacTitleBarHiddenInset,
			Backdrop:                application.MacBackdropTranslucent,
		},
	})

	if err := wailsApp.Run(); err != nil {
		log.Fatal(err)
	}
}
```

- [ ] **Step 5: 生成绑定并接前端设置**

```bash
wails3 generate bindings -clean=true -ts
```

Expected: `frontend/bindings/github.com/lxqddd/ATeam/internal/api/` 下生成 `settingsservice.ts`（文件名以实际生成为准）。

`frontend/src/lib/api.ts`：

```ts
import { GetSettings, SetTheme } from "../../bindings/github.com/lxqddd/ATeam/internal/api/settingsservice";

export type AppSettings = {
  theme: string;
  locale: string;
  backgroundPath: string;
  leadModelId: string;
  dataDir: string;
  version: string;
};

export async function loadSettings(): Promise<AppSettings> {
  return GetSettings() as Promise<AppSettings>;
}

export async function saveTheme(pref: string): Promise<void> {
  await SetTheme(pref);
}
```

`frontend/src/stores/settings.ts`：

```ts
import { create } from "zustand";
import { loadSettings, saveTheme, type AppSettings } from "../lib/api";
import { useThemeStore } from "./theme";

type SettingsState = {
  loaded: boolean;
  settings: AppSettings | null;
  load: () => Promise<void>;
  setTheme: (pref: string) => Promise<void>;
};

export const useSettingsStore = create<SettingsState>((set) => ({
  loaded: false,
  settings: null,
  load: async () => {
    const settings = await loadSettings();
    set({ loaded: true, settings });
    useThemeStore.getState().setPref(settings.theme as never);
  },
  setTheme: async (pref) => {
    await saveTheme(pref);
    useThemeStore.getState().setPref(pref as never);
    set((state) => ({
      settings: state.settings ? { ...state.settings, theme: pref } : state.settings,
    }));
  },
}));
```

在 `frontend/src/App.tsx` 的组件体中加入：

```tsx
import { useEffect } from "react";
import { useSettingsStore } from "./stores/settings";
// ...
const load = useSettingsStore((s) => s.load);
useEffect(() => {
  void load();
}, [load]);
```

设置页的 `onClick` 改为 `void useSettingsStore.getState().setTheme(theme)`（保留本地 store 兜底）。

- [ ] **Step 6: 运行测试与构建**

```bash
GOPROXY=https://goproxy.cn go test ./internal/...
cd frontend && pnpm build
```

Expected: Go 测试 PASS；前端构建成功。

- [ ] **Step 7: 提交**

```bash
git add go.mod go.sum main.go internal/api internal/store frontend
git commit -m "feat(settings): add settings store, service, and bindings"
```

---

### Task 7: PiHost JSONL 客户端与假 pi 进程

**Files:**
- Create: `internal/pihost/protocol.go`、`internal/pihost/client.go`、`internal/pihost/client_test.go`、`cmd/fakepi/main.go`

**Interfaces:**
- Consumes: 无
- Produces:
  - `pihost.Spec{Bin, Args, Dir, Env}`
  - `pihost.Start(ctx, spec) (*Client, error)`
  - `Client.Prompt(ctx, text string) error`
  - `Client.Abort(ctx) error`
  - `Client.Events() <-chan json.RawMessage`
  - `Client.Close() error`

- [ ] **Step 1: 写失败测试**

`internal/pihost/client_test.go`：

```go
package pihost

import (
	"context"
	"encoding/json"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func startFake(t *testing.T) *Client {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "fakepi")
	cmd := exec.Command("go", "build", "-o", bin, "github.com/lxqddd/ATeam/cmd/fakepi")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build fakepi: %v\n%s", err, out)
	}
	client, err := Start(context.Background(), Spec{Bin: bin})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { client.Close() })
	return client
}

func TestPromptStreamsEvents(t *testing.T) {
	client := startFake(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Prompt(ctx, "hello"); err != nil {
		t.Fatal(err)
	}

	var deltas []string
	deadline := time.After(5 * time.Second)
	for {
		select {
		case raw := <-client.Events():
			var event struct {
				Type                  string `json:"type"`
				AssistantMessageEvent *struct {
					Type  string `json:"type"`
					Delta string `json:"delta"`
				} `json:"assistantMessageEvent"`
			}
			if err := json.Unmarshal(raw, &event); err != nil {
				t.Fatal(err)
			}
			if event.AssistantMessageEvent != nil && event.AssistantMessageEvent.Type == "text_delta" {
				deltas = append(deltas, event.AssistantMessageEvent.Delta)
			}
			if event.Type == "agent_settled" {
				if len(deltas) == 0 {
					t.Fatal("expected streaming deltas")
				}
				return
			}
		case <-deadline:
			t.Fatal("timeout waiting for agent_settled")
		}
	}
}

func TestAbort(t *testing.T) {
	client := startFake(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := client.Abort(ctx); err != nil {
		t.Fatal(err)
	}
}
```

- [ ] **Step 2: 运行测试确认失败**

```bash
GOPROXY=https://goproxy.cn go test ./internal/pihost/
```

Expected: FAIL，`undefined: Start`。

- [ ] **Step 3: 实现协议类型与客户端**

`internal/pihost/protocol.go`：

```go
package pihost

import "encoding/json"

type Spec struct {
	Bin  string
	Args []string
	Dir  string
	Env  map[string]string
}

type Command struct {
	ID                string `json:"id,omitempty"`
	Type              string `json:"type"`
	Message           string `json:"message,omitempty"`
	StreamingBehavior string `json:"streamingBehavior,omitempty"`
}

type Response struct {
	Type    string `json:"type"`
	ID      string `json:"id"`
	Command string `json:"command"`
	Success bool   `json:"success"`
	Error   string `json:"error"`
}

type envelope struct {
	Type string `json:"type"`
	ID   string `json:"id"`
}

type wireEvent = json.RawMessage
```

`internal/pihost/client.go`：

```go
package pihost

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"time"

	"github.com/google/uuid"
)

const maxLineBytes = 16 << 20

type Client struct {
	cmd       *exec.Cmd
	stdin     io.WriteCloser
	events    chan wireEvent
	responses map[string]chan Response
	mu        sync.Mutex
	writeMu   sync.Mutex
	done      chan struct{}
	err       error
}

func Start(ctx context.Context, spec Spec) (*Client, error) {
	cmd := exec.CommandContext(ctx, spec.Bin, spec.Args...)
	cmd.Dir = spec.Dir
	cmd.Env = append(os.Environ(), envSlice(spec.Env)...)

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}

	client := &Client{
		cmd:       cmd,
		stdin:     stdin,
		events:    make(chan wireEvent, 256),
		responses: map[string]chan Response{},
		done:      make(chan struct{}),
	}
	go func() {
		client.readLoop(stdout)
		close(client.events)
	}()
	go client.drainStderr(stderr)
	go client.waitLoop()
	return client, nil
}

func (c *Client) Events() <-chan wireEvent {
	return c.events
}

func (c *Client) Prompt(ctx context.Context, text string) error {
	return c.request(ctx, Command{Type: "prompt", Message: text})
}

func (c *Client) Abort(ctx context.Context) error {
	return c.request(ctx, Command{Type: "abort"})
}

func (c *Client) Close() error {
	c.mu.Lock()
	select {
	case <-c.done:
		c.mu.Unlock()
		return nil
	default:
	}
	c.mu.Unlock()
	_ = c.stdin.Close()
	select {
	case <-c.done:
	case <-time.After(2 * time.Second):
		_ = c.cmd.Process.Kill()
	}
	return c.err
}

func (c *Client) request(ctx context.Context, command Command) error {
	command.ID = uuid.NewString()
	response := make(chan Response, 1)
	c.mu.Lock()
	c.responses[command.ID] = response
	c.mu.Unlock()
	defer func() {
		c.mu.Lock()
		delete(c.responses, command.ID)
		c.mu.Unlock()
	}()

	payload, err := json.Marshal(command)
	if err != nil {
		return err
	}
	c.writeMu.Lock()
	_, err = c.stdin.Write(append(payload, '\n'))
	c.writeMu.Unlock()
	if err != nil {
		return err
	}

	select {
	case resp := <-response:
		if !resp.Success {
			return fmt.Errorf("%s rejected: %s", command.Type, resp.Error)
		}
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-c.done:
		if c.err != nil {
			return c.err
		}
		return errors.New("pi process exited")
	}
}

func (c *Client) readLoop(stdout io.Reader) {
	reader := bufio.NewReaderSize(stdout, 64*1024)
	for {
		line, err := readLine(reader)
		if len(line) > 0 {
			c.dispatch(line)
		}
		if err != nil {
			if !errors.Is(err, io.EOF) {
				c.setErr(err)
			}
			return
		}
	}
}

func (c *Client) dispatch(line []byte) {
	var env envelope
	if err := json.Unmarshal(line, &env); err != nil {
		return
	}
	if env.Type == "response" {
		var resp Response
		if err := json.Unmarshal(line, &resp); err != nil {
			return
		}
		c.mu.Lock()
		ch := c.responses[resp.ID]
		c.mu.Unlock()
		if ch != nil {
			select {
			case ch <- resp:
			default:
			}
		}
		return
	}
	select {
	case c.events <- wireEvent(append([]byte(nil), line...)):
	case <-c.done:
	}
}

func (c *Client) drainStderr(stderr io.Reader) {
	_, _ = io.Copy(io.Discard, stderr)
}

func (c *Client) waitLoop() {
	err := c.cmd.Wait()
	c.setErr(err)
	close(c.done)
}

func (c *Client) setErr(err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.err == nil {
		c.err = err
	}
}

func readLine(reader *bufio.Reader) ([]byte, error) {
	var buffer []byte
	for {
		chunk, err := reader.ReadSlice('\n')
		buffer = append(buffer, chunk...)
		if len(buffer) > maxLineBytes {
			return nil, fmt.Errorf("line exceeds %d bytes", maxLineBytes)
		}
		if err == nil {
			break
		}
		if errors.Is(err, bufio.ErrBufferFull) {
			continue
		}
		return buffer, err
	}
	// strip trailing \r\n or \n
	for len(buffer) > 0 && (buffer[len(buffer)-1] == '\n' || buffer[len(buffer)-1] == '\r') {
		buffer = buffer[:len(buffer)-1]
	}
	return buffer, nil
}

func envSlice(env map[string]string) []string {
	out := make([]string, 0, len(env))
	for key, value := range env {
		out = append(out, key+"="+value)
	}
	return out
}
```

需要加 `github.com/google/uuid`：

```bash
GOPROXY=https://goproxy.cn go get github.com/google/uuid@v1.6.0
```

- [ ] **Step 4: 实现假 pi 进程**

`cmd/fakepi/main.go`：

```go
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type command struct {
	ID      string `json:"id"`
	Type    string `json:"type"`
	Message string `json:"message"`
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 64*1024), 16<<20)
	enc := json.NewEncoder(os.Stdout)

	for scanner.Scan() {
		var cmd command
		if err := json.Unmarshal(scanner.Bytes(), &cmd); err != nil {
			continue
		}
		switch cmd.Type {
		case "prompt":
			respond(enc, cmd, true, "")
			stream(enc, cmd.Message)
		case "abort":
			respond(enc, cmd, true, "")
			emit(enc, map[string]any{"type": "agent_settled"})
		case "get_state":
			respond(enc, cmd, true, "")
			emit(enc, map[string]any{"type": "agent_settled"})
		default:
			respond(enc, cmd, false, "unsupported command")
		}
	}
}

func respond(enc *json.Encoder, cmd command, success bool, message string) {
	emit(enc, map[string]any{
		"id": cmd.ID, "type": "response", "command": cmd.Type,
		"success": success, "error": message,
	})
}

func stream(enc *json.Encoder, prompt string) {
	emit(enc, map[string]any{"type": "agent_start"})
	emit(enc, map[string]any{"type": "turn_start"})
	emit(enc, map[string]any{"type": "message_start", "message": map[string]any{"role": "assistant", "content": []any{}}})
	emit(enc, map[string]any{"type": "message_update", "assistantMessageEvent": map[string]any{"type": "text_start", "contentIndex": 0}})
	reply := fmt.Sprintf("Fake reply to: %s", strings.TrimSpace(prompt))
	for _, part := range split(reply) {
		emit(enc, map[string]any{"type": "message_update", "assistantMessageEvent": map[string]any{
			"type": "text_delta", "contentIndex": 0, "delta": part,
		}})
	}
	emit(enc, map[string]any{"type": "message_update", "assistantMessageEvent": map[string]any{
		"type": "text_end", "contentIndex": 0, "content": reply,
	}})
	emit(enc, map[string]any{"type": "message_end", "message": map[string]any{"role": "assistant", "content": []any{
		map[string]any{"type": "text", "text": reply},
	}}})
	emit(enc, map[string]any{"type": "turn_end", "message": map[string]any{"role": "assistant"}})
	emit(enc, map[string]any{"type": "agent_end", "messages": []any{}})
	emit(enc, map[string]any{"type": "agent_settled"})
}

func split(text string) []string {
	parts := make([]string, 0, len(text)/4+1)
	for len(text) > 0 {
		n := 4
		if len(text) < n {
			n = len(text)
		}
		parts = append(parts, text[:n])
		text = text[n:]
	}
	return parts
}

func emit(enc *json.Encoder, value any) {
	_ = enc.Encode(value)
}
```

- [ ] **Step 5: 运行测试确认通过**

```bash
GOPROXY=https://goproxy.cn go test ./internal/pihost/
```

Expected: 2 tests PASS。

- [ ] **Step 6: 提交**

```bash
git add go.mod go.sum internal/pihost cmd/fakepi
git commit -m "feat(pihost): add JSONL rpc client and fake pi process"
```

---

### Task 8: 假 Agent 流式回答端到端

**Files:**
- Create: `internal/agent/runner.go`、`internal/agent/runner_test.go`、`internal/api/chat.go`、`frontend/src/lib/events.ts`、`frontend/src/pages/chat/ChatPage.tsx`、`frontend/src/pages/chat/ChatPage.test.tsx`
- Modify: `main.go`

**Interfaces:**
- Consumes: `pihost.Client`
- Produces:
  - `agent.StreamEvent{Kind, Delta}`，`Kind` 取值 `text_delta` / `done` / `error`
  - `agent.Runner.Run(ctx, prompt string, emit func(StreamEvent)) error`
  - `api.ChatService.SendMessage(text string) (string, error)`
  - 事件：`conversation:message-created`、`conversation:message-delta`、`conversation:message-updated`

- [ ] **Step 1: 写 Runner 测试**

`internal/agent/runner_test.go`：

```go
package agent

import (
	"context"
	"encoding/json"
	"testing"
)

type fakeClient struct {
	events chan json.RawMessage
}

func (f *fakeClient) Prompt(context.Context, string) error { return nil }
func (f *fakeClient) Events() <-chan json.RawMessage       { return f.events }
func (f *fakeClient) Close() error                         { return nil }

func TestRunnerEmitsTextDeltas(t *testing.T) {
	events := make(chan json.RawMessage, 4)
	events <- json.RawMessage(`{"type":"message_update","assistantMessageEvent":{"type":"text_delta","delta":"Hello "}}`)
	events <- json.RawMessage(`{"type":"message_update","assistantMessageEvent":{"type":"text_delta","delta":"world"}}`)
	events <- json.RawMessage(`{"type":"agent_settled"}`)
	close(events)

	runner := NewRunner(&fakeClient{events: events})
	var got []string
	err := runner.Run(context.Background(), "hi", func(event StreamEvent) {
		if event.Kind == "text_delta" {
			got = append(got, event.Delta)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0] != "Hello " || got[1] != "world" {
		t.Fatalf("unexpected deltas: %#v", got)
	}
}
```

- [ ] **Step 2: 运行测试确认失败**

```bash
GOPROXY=https://goproxy.cn go test ./internal/agent/
```

Expected: FAIL，`undefined: NewRunner`。

- [ ] **Step 3: 实现 Runner**

`internal/agent/runner.go`：

```go
package agent

import (
	"context"
	"encoding/json"
	"fmt"
)

type StreamKind string

const (
	KindTextDelta StreamKind = "text_delta"
	KindDone      StreamKind = "done"
	KindError     StreamKind = "error"
)

type StreamEvent struct {
	Kind  StreamKind
	Delta string
	Err   error
}

type Client interface {
	Prompt(ctx context.Context, text string) error
	Events() <-chan json.RawMessage
	Close() error
}

type Runner struct {
	client Client
}

func NewRunner(client Client) *Runner {
	return &Runner{client: client}
}

func (r *Runner) Run(ctx context.Context, prompt string, emit func(StreamEvent)) error {
	if err := r.client.Prompt(ctx, prompt); err != nil {
		emit(StreamEvent{Kind: KindError, Err: err})
		return err
	}
	for {
		select {
		case raw, ok := <-r.client.Events():
			if !ok {
				emit(StreamEvent{Kind: KindDone})
				return nil
			}
			event, done, err := normalize(raw)
			if err != nil {
				emit(StreamEvent{Kind: KindError, Err: err})
				return err
			}
			if done {
				emit(StreamEvent{Kind: KindDone})
				return nil
			}
			if event != nil {
				emit(*event)
			}
		case <-ctx.Done():
			emit(StreamEvent{Kind: KindError, Err: ctx.Err()})
			return ctx.Err()
		}
	}
}

func normalize(raw json.RawMessage) (*StreamEvent, bool, error) {
	var envelope struct {
		Type                  string `json:"type"`
		AssistantMessageEvent *struct {
			Type  string `json:"type"`
			Delta string `json:"delta"`
		} `json:"assistantMessageEvent"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return nil, false, fmt.Errorf("decode pi event: %w", err)
	}
	switch envelope.Type {
	case "agent_settled", "agent_end":
		return nil, true, nil
	case "message_update":
		if envelope.AssistantMessageEvent != nil && envelope.AssistantMessageEvent.Type == "text_delta" {
			return &StreamEvent{Kind: KindTextDelta, Delta: envelope.AssistantMessageEvent.Delta}, false, nil
		}
	}
	return nil, false, nil
}
```

- [ ] **Step 4: 运行测试确认通过**

```bash
GOPROXY=https://goproxy.cn go test ./internal/agent/
```

Expected: PASS。

- [ ] **Step 5: 实现 ChatService 与事件**

`internal/api/chat.go`：

```go
package api

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/lxqddd/ATeam/internal/agent"
	"github.com/wailsapp/wails/v3/pkg/application"
)

type ChatService struct {
	newRunner func() (*agent.Runner, func(), error)
}

func NewChatService(newRunner func() (*agent.Runner, func(), error)) *ChatService {
	return &ChatService{newRunner: newRunner}
}

type Message struct {
	ID      string `json:"id"`
	Role    string `json:"role"`
	Content string `json:"content"`
	Status  string `json:"status"`
}

func (s *ChatService) emit(name string, data any) {
	if app := application.Get(); app != nil {
		app.Event.Emit(name, data)
	}
}

func (s *ChatService) SendMessage(text string) (string, error) {
	if text == "" {
		return "", fmt.Errorf("message is empty")
	}
	userID := uuid.NewString()
	agentID := uuid.NewString()

	s.emit("conversation:message-created", Message{
		ID: userID, Role: "user", Content: text, Status: "done",
	})
	s.emit("conversation:message-created", Message{
		ID: agentID, Role: "agent", Content: "", Status: "streaming",
	})

	go func() {
		runner, closeFn, err := s.newRunner()
		if err != nil {
			s.emit("conversation:message-updated", Message{
				ID: agentID, Role: "agent", Status: "error", Content: err.Error(),
			})
			return
		}
		defer closeFn()

		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()

		var content string
		err = runner.Run(ctx, text, func(event agent.StreamEvent) {
			switch event.Kind {
			case agent.KindTextDelta:
				content += event.Delta
				s.emit("conversation:message-delta", map[string]string{
					"messageId": agentID, "kind": "text", "delta": event.Delta,
				})
			case agent.KindError:
				s.emit("conversation:message-updated", Message{
					ID: agentID, Role: "agent", Status: "error", Content: event.Err.Error(),
				})
			}
		})
		if err != nil {
			return
		}
		s.emit("conversation:message-updated", Message{
			ID: agentID, Role: "agent", Status: "done", Content: content,
		})
	}()

	return userID, nil
}
```

`main.go` 中注册 ChatService（M0 使用假 pi 二进制）：

```go
chat := api.NewChatService(func() (*agent.Runner, func(), error) {
	client, err := pihost.Start(context.Background(), pihost.Spec{
		Bin:  "go",
		Args: []string{"run", "./cmd/fakepi"},
	})
	if err != nil {
		return nil, nil, err
	}
	return agent.NewRunner(client), func() { _ = client.Close() }, nil
})
```

将 `chat` 加入 `Services`。注意：`wailsApp` 必须在 `ChatService` 之前创建；把服务注册移到 `application.New` 之后再赋值不可行，因此改为先构造 `*application.App` 再 `Service`？Wails v3 的 Options.Services 在 New 时绑定。解决方式：`ChatService` 不持有 `*application.App`，而使用 `application.Get()` 延迟获取：

```go
type ChatService struct{ ... }
func (s *ChatService) emit(name string, data any) {
	if app := application.Get(); app != nil {
		app.Event.Emit(name, data)
	}
}
```

`NewChatService(newRunner)` 即可；`main.go` 在 `application.New` 的 `Services` 中注册 `application.NewService(chat)`。Runner 使用 `go run ./cmd/fakepi` 仅用于 M0 开发；打包时替换为随包 pi 二进制。

- [ ] **Step 6: 前端事件订阅与聊天占位**

`frontend/src/lib/events.ts`：

```ts
import { Events } from "@wailsio/runtime";

type MessagePayload = {
  id: string;
  role: "user" | "agent" | "system";
  content: string;
  status: string;
};

type Unsubscribe = () => void;

export function onMessageCreated(cb: (message: MessagePayload) => void): Unsubscribe {
  return Events.On("conversation:message-created", (event) => {
    cb(event.data as MessagePayload);
  });
}

export function onMessageDelta(cb: (data: { messageId: string; kind: string; delta: string }) => void): Unsubscribe {
  return Events.On("conversation:message-delta", (event) => {
    cb(event.data as { messageId: string; kind: string; delta: string });
  });
}

export function onMessageUpdated(cb: (message: MessagePayload) => void): Unsubscribe {
  return Events.On("conversation:message-updated", (event) => {
    cb(event.data as MessagePayload);
  });
}
```

若 `@wailsio/runtime` 未导出 `Unsubscribe`，将返回类型改为 `() => void`。

`frontend/src/pages/chat/ChatPage.tsx`：

```tsx
import { useEffect, useState } from "react";
import { Send } from "lucide-react";
import { onMessageCreated, onMessageDelta, onMessageUpdated } from "../../lib/events";
import { SendMessage } from "../../../bindings/github.com/lxqddd/ATeam/internal/api/chatservice";

type Message = { id: string; role: string; content: string; status: string };

export function ChatPage() {
  const [messages, setMessages] = useState<Message[]>([]);
  const [draft, setDraft] = useState("");

  useEffect(() => {
    const offCreated = onMessageCreated((message) => {
      setMessages((prev) => [...prev, message]);
    });
    const offDelta = onMessageDelta(({ messageId, delta }) => {
      setMessages((prev) =>
        prev.map((message) =>
          message.id === messageId ? { ...message, content: message.content + delta } : message,
        ),
      );
    });
    const offUpdated = onMessageUpdated((updated) => {
      setMessages((prev) =>
        prev.map((message) => (message.id === updated.id ? updated : message)),
      );
    });
    return () => {
      offCreated();
      offDelta();
      offUpdated();
    };
  }, []);

  async function submit() {
    const text = draft.trim();
    if (!text) return;
    setDraft("");
    await SendMessage(text);
  }

  return (
    <div className="flex h-full flex-col">
      <div className="flex-1 space-y-3 overflow-y-auto p-6">
        {messages.map((message) => (
          <div
            key={message.id}
            className={
              message.role === "user"
                ? "ml-auto max-w-[70%] rounded-lg bg-[var(--cd-color-user-msg)] px-3 py-2 text-[13px]"
                : "max-w-[80%] rounded-lg bg-sunken px-3 py-2 text-[13px]"
            }
          >
            {message.content}
          </div>
        ))}
      </div>
      <div className="border-t border-line-subtle p-3">
        <div className="flex items-end gap-2 rounded-lg border border-line bg-raised p-2">
          <textarea
            className="max-h-40 min-h-9 flex-1 resize-none bg-transparent px-1 py-1.5 text-[13px] outline-none"
            placeholder="发消息，输入 @ 指定 Agent（M2 启用）"
            value={draft}
            onChange={(event) => setDraft(event.target.value)}
            onKeyDown={(event) => {
              if (event.key === "Enter" && !event.shiftKey) {
                event.preventDefault();
                void submit();
              }
            }}
          />
          <button
            type="button"
            aria-label="发送"
            className="grid size-8 place-items-center rounded-md bg-accent text-white"
            onClick={() => void submit()}
          >
            <Send size={15} />
          </button>
        </div>
      </div>
    </div>
  );
}
```

`frontend/src/pages/chat/ChatPage.test.tsx`：

```tsx
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { ChatPage } from "./ChatPage";

vi.mock("../../lib/events", () => ({
  onMessageCreated: () => () => {},
  onMessageDelta: () => () => {},
  onMessageUpdated: () => () => {},
}));
vi.mock("../../../bindings/github.com/lxqddd/ATeam/internal/api/chatservice", () => ({
  SendMessage: vi.fn(async () => "id"),
}));

describe("ChatPage", () => {
  it("sends the draft", async () => {
    render(<ChatPage />);
    const input = screen.getByPlaceholderText(/发消息/);
    await userEvent.type(input, "hello");
    await userEvent.click(screen.getByRole("button", { name: "发送" }));
    expect(input).toHaveValue("");
  });
});
```

- [ ] **Step 7: 运行全部测试与构建**

```bash
GOPROXY=https://goproxy.cn go test ./internal/...
wails3 generate bindings -clean=true -ts
cd frontend && pnpm vitest run && pnpm build
cd .. && go build ./...
```

Expected: Go 测试 PASS；前端测试 PASS；构建成功。

- [ ] **Step 8: 手动验证**

```bash
wails3 dev
```

在窗口中打开 Chat，发送一条消息。Expected: 出现用户气泡；随后出现 Agent 气泡并以 4 字符为步长流式追加 `Fake reply to: ...`；结束后状态变为 done。

- [ ] **Step 9: 提交**

```bash
git add main.go internal/agent internal/api cmd/fakepi frontend
git commit -m "feat(chat): stream fake pi agent events end to end"
```

---

## 自检

- 覆盖设计文档 M0 范围：工程脚手架、nomi 令牌、主题运行时、外壳、数据目录、SQLite、设置服务、PiHost 协议、假 Agent 流式链路。
- 未包含 M1–M3 的实现细节；它们各自单独成计划，避免在 M0 验证项完成前写死接口。
- 所有步骤包含可执行命令、文件路径与预期结果；没有 TBD。
- 关键类型在后续任务中保持一致：`app.Dirs`、`store.Open/Migrate`、`pihost.Start/Prompt/Abort/Events`、`agent.Runner.Run`、`api.ChatService.SendMessage`。
