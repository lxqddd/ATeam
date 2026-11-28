# Wails 媒体文件服务 spike

| 项 | 内容 |
|---|---|
| 日期 | 2026-11-28 |
| 环境 | Wails v3.1.0、macOS arm64、server mode |
| 关联 ticket | #50 |
| 结论 | **GO**：用 Wails 资源路由提供头像/背景图，不需要 data URL 兜底 |

## 1. 方案

`application.NewServiceWithOptions(&handler, application.ServiceOptions{Route: "/media/avatars"})` 可以把一个 `http.Handler` 挂到内嵌资源服务器的指定前缀上。头像与背景图分别挂载：

```go
avatars := media.NewHandler("/media/avatars", dirs.Avatars)
backgrounds := media.NewHandler("/media/backgrounds", dirs.Backgrounds)
```

`internal/media.Handler` 只读、按前缀剥离路径、拒绝 `..`、隐藏目录，并用 `http.ServeContent` 输出正确 Content-Type。

## 2. 验证

用 Wails server mode（与桌面 webview 共用资源服务器）启动应用：

- `GET /media/avatars/smoke.png` → **200**，31,495 bytes，`Content-Type: image/png`。
- `GET /media/avatars/../ateam.db`（`--path-as-is`）→ **307** 重定向，未被当作文件返回；处理器自身也会拒绝含 `..` 的路径。
- 处理器单元测试覆盖：带前缀、已剥离前缀、路径穿越、目录访问。

## 3. 结论与后续

- 头像与背景图统一走 `/media/avatars/...`、`/media/backgrounds/...`；前端直接 `<img src="/media/avatars/<file>">`。
- 资源处理器可用，**不需要**绑定返回 data URL 的兜底；保留该兜底作为异常环境备注。
- 只挂载这两个目录，不暴露 `ateam.db`、`pi/` 或 `secrets.json`。
- M1 头像上传、M3 背景图直接复用该处理器。

## 4. 证据

- 处理器：`internal/media/handler.go`
- 测试：`internal/media/handler_test.go`
- server 模式：`wails3 task build:server` 后运行 `bin/ateam-server`
- 验收：`curl http://127.0.0.1:8080/media/avatars/smoke.png`
