# Packaging and the pi sidecar

ATeam bundles the official pi standalone runtime so a new machine does not need
Node, npm, or a global `pi` install.

## Runtime

- pi version: `1.7.0` (pinned in `apps/desktop/Taskfile.yml`).
- Source: `earendil-works/pi` GitHub release asset `pi-<os>-<arch>.tar.gz`.
- The standalone is built with Bun and needs no Node runtime.
- `task pi:fetch` downloads the asset, verifies it against `SHA256SUMS`, and
  extracts it to `apps/desktop/build/pi-runtime/<platform>/pi`.
- `wails3 build` copies it to `bin/pi-runtime`; `wails3 package` also copies it
  into `ATeam.app/Contents/Resources/pi-runtime`.
- Resolution order in the app: `ATEAM_PI_BIN`, `pi` on `PATH`, then the bundled
  runtime next to the executable or in `Contents/Resources`.

## Measured size (macOS arm64, 2026-11-29)

| Artifact | Size |
|---|---|
| `pi-darwin-arm64.tar.gz` | 46 MB |
| unpacked pi runtime | 107 MB |
| `bin/ateam` | 14 MB |
| `bin/pi-runtime` | 107 MB |
| `bin/ateam.app` | 122 MB |

Cold `ATEAM_CHECK_PI=1 bin/ateam` (starts the bundled pi and asks for its
version) takes about 0.28s wall time.

## Commands

```bash
cd apps/desktop
wails3 build
wails3 package
wails3 task pi:smoke
ATEAM_CHECK_PI=1 bin/ateam
```

`pi:smoke` starts the bundled runtime in RPC mode, calls `get_state`, and fails
unless pi returns a successful response.

## Licenses

The packaged bundle ships the application license and third-party notices:

- `wails3 package` copies the repository-root `LICENSE` (Apache-2.0) and
  `THIRD_PARTY_NOTICES.md` (pi and nomi acknowledgements) into
  `ATeam.app/Contents/Resources/`.
- Verify a packaged bundle with:

```bash
ls "bin/ateam.app/Contents/Resources/LICENSE" \
   "bin/ateam.app/Contents/Resources/THIRD_PARTY_NOTICES.md"
```

## Signing

Packaging uses an ad-hoc signature only. Developer ID signing and notarization
remain deferred; the generated `.app` is intended for local use.

## Limitations

- The current bundle is arm64 macOS. A universal build would need the matching
  pi runtime copied per architecture.
- The full pi distribution includes its own docs and assets; no API keys or
  user data are copied into the bundle. Provider keys stay in
  `<appData>/auth.json` (mode 0600) outside the app.
