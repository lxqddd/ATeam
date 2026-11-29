ALTER TABLE conversation_agent_state
  ADD COLUMN tools_confirmed INTEGER NOT NULL DEFAULT 0;
