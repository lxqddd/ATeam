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
