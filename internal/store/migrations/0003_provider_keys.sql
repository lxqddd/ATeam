ALTER TABLE providers ADD COLUMN provider_key TEXT NOT NULL DEFAULT '';
ALTER TABLE providers ADD COLUMN compat_json TEXT NOT NULL DEFAULT '{}';

CREATE UNIQUE INDEX idx_providers_key ON providers(provider_key) WHERE provider_key <> '';
