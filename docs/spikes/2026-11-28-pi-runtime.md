# pi 运行时可行性 spike

| 项 | 内容 |
|---|---|
| 日期 | 2026-11-28 |
| 环境 | macOS arm64、Node 26.3.0、pi 1.7.0 |
| 关联 ticket | #49 |
| 结论 | **GO**：RPC 满足多 Agent 会话、人设、工具与模型目录需求；分发体积是主要风险 |

## 1. 安装与分发

- 官方安装器 `https://pi.dev/install.sh` 是 **npm 安装器**：检查/安装 Node 与 npm，再安装 `@earendil-works/pi-coding-agent`；没有提供平台 standalone 二进制下载。
- npm 包信息：`version = 1.7.0`，`dist.unpackedSize = 25,006,804`（约 25 MB）。
- 实际安装体积：`node_modules/@earendil-works/pi-coding-agent` 约 27 MB；完整 `node_modules` 约 163 MB。
- 结论：随应用分发需要 **Node + 裁剪后的 pi 依赖树**；完整依赖树约 163 MB，必须在 M1 做裁剪或评估 pi 源码的 standalone 构建（`scripts/build-binaries.sh`）。

## 2. RPC 验证

用本地 mock 的 OpenAI-compatible 服务 + `models.json` 自定义 provider 验证：

```json
{
  "providers": {
    "fake": {
      "baseUrl": "http://127.0.0.1:8099/v1",
      "api": "openai-completions",
      "apiKey": "test",
      "models": [
        {
          "id": "fake-model",
          "name": "Fake Model",
          "reasoning": false,
          "input": ["text"],
          "contextWindow": 128000,
          "maxTokens": 1024
        }
      ]
    }
  }
}
```

### 2.1 人设与工具生效

首轮命令带 `--system-prompt PERSONA-ONE --tools read`。mock 服务收到的请求：

```text
model: fake-model
stream: true
messages:
  system PERSONA-ONE
  user hello one
tools: ["read"]
```

说明 `--system-prompt` 与 `--tools` 在 RPC 模式下确实作用于请求。

### 2.2 会话创建与续接

- 首轮 `get_state` 返回 `sessionFile`：`/tmp/pi-spike/sessions/<timestamp>_<uuid>.jsonl`。
- 首轮 `get_messages` 返回 3 条消息（system、user、assistant）。
- 第二轮使用 `--session <file> --system-prompt PERSONA-TWO --tools read`：
  - `get_messages` 仍返回上轮历史；
  - 新请求的 system 变为 `PERSONA-TWO`，历史包含上轮 user/assistant，tools 仍为 `["read"]`。
- 结论：`--session` 续接可用；每轮可以用新的 `--system-prompt` 覆盖请求中的 system 消息，历史保留。

### 2.3 模型目录

`get_available_models` 返回自定义 provider 的完整元数据：

```json
{
  "id": "fake-model",
  "provider": "fake",
  "api": "openai-completions",
  "baseUrl": "http://127.0.0.1:8099/v1",
  "contextWindow": 128000,
  "maxTokens": 1024
}
```

说明模型供应商页可以用该接口获取模型列表与上下文/输出上限。

### 2.4 完成事件

- `agent_end` 只是单次低层运行结束；之后仍可能有重试、压缩或队列消息。
- `agent_settled` 是完整结束信号，payload 形如 `{"aborted":false}`。
- 已将 Runner 的完成判定改为只认 `agent_settled`。

### 2.5 其他可用参数

pi 1.7.0 支持 `--agent-dir <dir>`，可替代仅依赖 `PI_CODING_AGENT_DIR` 环境变量；设计文档已改为优先使用 `--agent-dir`。

## 3. 结论与后续

- **GO**：继续以 pi RPC 作为 Agent 底座。
- M1 打包：评估 Node + 裁剪依赖与 pi standalone 构建两条路线，给出应用体积与启动开销。
- M2 运行时：使用 `--agent-dir`、`--session`、`--system-prompt`、`--tools`；以 `agent_settled` 作为完成信号；用 `get_state` 记录 `sessionFile`。
- 供应商页：`get_available_models` 作为模型目录来源之一。

## 4. 证据文件

- mock 请求：`/tmp/pi-spike/request-1.json`、`/tmp/pi-spike/request-2.json`
- session 文件：`/tmp/pi-spike/sessions/*.jsonl`
- mock 服务：`/tmp/pi-spike/mock/main.go`
- RPC 客户端：`/tmp/pi-spike/rpc_client.py`
