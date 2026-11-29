# 0001: Store provider API keys in auth.json

## Status

Accepted (2026-11-29). Supersedes the keychain-first decision in
`docs/superpowers/specs/2026-11-28-ateam-multi-agent-design.md` section 4.4.

## Context

Provider API keys were originally written to the OS keychain with a `0600`
`secrets.json` fallback. That made the key store opaque, hard to back up, and
different from opencode, which keeps provider credentials in a plain JSON file
under its data directory. The user asked ATeaM to follow opencode and keep keys
in the application's config file.

## Decision

- Store provider API keys in `<appData>/auth.json`.
- File mode is `0600`; the directory is `0700`.
- Format follows opencode's legacy auth file, keyed by provider:

  ```json
  {
    "deepseek": { "type": "api", "key": "sk-..." }
  }
  ```

- Writes are atomic: write a `0600` temp file in the same directory, `fsync`,
  then rename over `auth.json`.
- Unknown entries are preserved when adding or removing a key.
- Keys are still injected into pi only as provider environment variables;
  `models.json` contains `$ENV_VAR` references. Keys never enter SQLite,
  `ateam.log`, full-data exports, or diagnostic bundles.
- Existing installs migrate lazily: when a key is missing from `auth.json`, the
  old keychain entry or `secrets.json` value is copied into `auth.json` and the
  legacy entry is removed.
- Changing a provider's `provider_key` moves its auth entry to the new key.

## Consequences

- Users can inspect and back up provider credentials with the rest of the app
  data, at the cost of relying on filesystem permissions rather than the OS
  keychain.
- Exports and diagnostics must continue to exclude `auth.json`.
- The provider key is unique and human-readable; it is the auth file key while
  the provider UUID remains the database identity.
