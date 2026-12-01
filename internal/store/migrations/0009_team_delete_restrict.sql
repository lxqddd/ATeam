-- migrate:foreign_keys=off
-- Rebuild conversations so deleting a team no longer cascades into its
-- history. The app now deletes conversations explicitly after confirmation,
-- and this FK keeps a direct DELETE FROM teams from wiping them silently.
CREATE TABLE conversations_new (
  id TEXT PRIMARY KEY,
  team_id TEXT NOT NULL REFERENCES teams(id) ON DELETE RESTRICT,
  title TEXT NOT NULL,
  workspace_path TEXT NOT NULL DEFAULT '',
  archived INTEGER NOT NULL DEFAULT 0,
  last_read_seq INTEGER NOT NULL DEFAULT 0,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

INSERT INTO conversations_new (
  id, team_id, title, workspace_path, archived, last_read_seq,
  created_at, updated_at
)
SELECT id, team_id, title, workspace_path, archived, last_read_seq,
       created_at, updated_at
FROM conversations;

DROP TABLE conversations;

ALTER TABLE conversations_new RENAME TO conversations;
