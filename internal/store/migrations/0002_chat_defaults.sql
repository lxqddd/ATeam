INSERT OR IGNORE INTO teams (id, name, created_at, updated_at)
VALUES ('__local__', '本地会话', datetime('now'), datetime('now'));

INSERT OR IGNORE INTO conversations (
  id, team_id, title, workspace_path, archived, last_read_seq, created_at, updated_at
) VALUES (
  '__default__', '__local__', '默认会话', '', 0, 0, datetime('now'), datetime('now')
);
