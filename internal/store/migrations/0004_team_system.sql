ALTER TABLE teams ADD COLUMN is_system INTEGER NOT NULL DEFAULT 0;

UPDATE teams SET is_system=1 WHERE id='__local__';
