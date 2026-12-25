<p align="center">
  <img src="assets/icon-128.png" width="96" alt="SpaceHop icon">
</p>

<h1 align="center">SpaceHop</h1>

<p align="center">
  Hold Space, press a key, and it is done.<br>
  A fast, single-binary, key-driven launcher for Windows.
</p>

<p align="center">
  <a href="https://github.com/Jaaayden/spacehop/releases/latest"><img src="https://img.shields.io/github/v/release/Jaaayden/spacehop?style=flat-square&color=84CC16&label=release" alt="Latest release"></a>
  <a href="https://github.com/Jaaayden/spacehop/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/Jaaayden/spacehop/ci.yml?branch=main&style=flat-square&label=CI" alt="CI status"></a>
  <a href="#install"><img src="https://img.shields.io/badge/platform-Windows%2010%20%7C%2011%20(x64%20%7C%20ARM64)-0078D4?style=flat-square" alt="Platform: Windows 10 or 11 (x64, ARM64)"></a>
  <a href="#acknowledgements"><img src="https://img.shields.io/badge/Go-1.22%2B%20(stdlib%20only)-00ADD8?style=flat-square" alt="Go 1.22+ stdlib only"></a>
  <a href="./LICENSE"><img src="https://img.shields.io/badge/License-MITNC--1.1-red.svg?style=flat-square" alt="License: MITNC-1.1"></a>
</p>

<p align="center">
  <b>English</b> | <a href="./README.zh-CN.md">简体中文</a>
</p>

<p align="center">
  <a href="#install">Install</a> ·
  <a href="#first-steps">First steps</a> ·
  <a href="#features">Features</a> ·
  <a href="#privacy-security-and-updates">Privacy &amp; Updates</a> ·
  <a href="#command-line">Command line</a> ·
  <a href="#contributing">Contributing</a> ·
  <a href="#license">License</a>
</p>

<p align="center">
  <img src="assets/settings-en.png" width="760" alt="SpaceHop settings window in English dark theme showing the interactive keyboard map and shortcut list">
  <br>
  <em>Settings window (dark theme, English): interactive keyboard map, leader keys, and searchable shortcut list.</em>
</p>

`Space › N` opens Notepad, `Space › F › D` opens Downloads, `Space › W › H` puts the window on the left half.
Tap Space and it types a space as always; hold it and it leads a shortcut. SpaceHop tells the two apart.

## Why SpaceHop

- **Small & standalone**: a single executable under 5 MB (~4.6 MB x64, ~4.2 MB ARM64; CI enforces `< 10 MB`). No installer, no administrator rights, no external runtime, and zero third-party Go dependencies.
- **Fast & quiet**: the low-level keyboard hook usually handles a key event in under a millisecond; Start-menu `.lnk` shortcuts are parsed directly instead of resolved by the shell; when idle it does not poll.
- **Native UI**: drawn directly by the program with no WebView or web technologies; Chinese / English and dark / light / follow Windows.
- **Typing-safe**: quick taps type normally, fast overlapping keystrokes pass through, unbound keys are replayed untouched, and full-screen games or listed apps disable interception automatically.
- **Clean & transparent**: never records what you type; configuration is plain, hot-reloaded JSON with automatic backups; the only network request is a daily update check you can turn off.

| Spec | Value | Notes |
| --- | --- | --- |
| Current version | `0.3.3` | Tracked in [`VERSION`](./VERSION); see [`CHANGELOG.md`](./CHANGELOG.md) |
| Architectures | Windows 10 / 11 (`amd64`, `arm64`) | Built with `CGO_ENABLED=0` |
| Binary size | ~4.6 MB (`amd64`), ~4.2 MB (`arm64`) | Local build reference; CI enforces `< 10 MB` per `.exe` |
| Dependencies | None (Go 1.22+ stdlib + Win32 API) | Uses Windows WinHTTP and a compact SHA-256 to stay small |
| `.lnk` launch speedup | 380–480 ms → 100–180 ms | Key press to window open in test VM ([`CHANGELOG.md`](./CHANGELOG.md), v0.2.2) |
| Activity log | In-memory only (latest 300 entries) | Never written to disk; keystroke text is not recorded |

## Install

| Platform | Asset | Notes |
| --- | --- | --- |
| Windows 10 / 11 (x64) | `SpaceHop-amd64.exe` | Standard PC / Intel / AMD |
| Windows 10 / 11 (ARM64) | `SpaceHop-arm64.exe` | Windows on ARM devices |
| Checksums | `SHA256SUMS.txt` | Published alongside every GitHub Release |

1. Download `SpaceHop-amd64.exe` (or `SpaceHop-arm64.exe` for ARM) from [Releases][releases-latest].
2. Put it in a permanent, user-writable folder (avoid `Program Files` if you want in-app updates) and run it. A tray icon appears; the first run opens the settings window.
3. Optional — start at login: **Settings › General › Start with Windows**.

> [!NOTE]
> SpaceHop does not require an installer or administrator rights. Because the executable is not code-signed, Windows SmartScreen may show a warning on first run — choose **More info › Run anyway**.

## First steps

<table>
  <tr>
    <td valign="top" width="275">
      <p align="center">
        <img src="assets/hint.png" width="250" alt="SpaceHop hint window in dark theme listing available shortcut keys under Space">
        <br>
        <em>Hint window preview (dark theme, sample bilingual entries).</em>
      </p>
    </td>
    <td valign="top">
      <p>Hold Space for about half a second and the hint window lists the keys you can press. These shortcuts come built in:</p>
      <table>
        <thead>
          <tr><th>Keys</th><th>Action</th></tr>
        </thead>
        <tbody>
          <tr><td><code>Space › E</code></td><td>Open File Explorer</td></tr>
          <tr><td><code>Space › N</code></td><td>Open or switch to Notepad</td></tr>
          <tr><td><code>Space › F › D</code></td><td>Open the Downloads folder</td></tr>
          <tr><td><code>Space › F › H</code></td><td>Open your home folder</td></tr>
          <tr><td><code>Space › W › H / L / K / J</code></td><td>Window left half / right half / maximized / centred (repeatable)</td></tr>
          <tr><td><code>Space › Tab</code></td><td>Switch to the previous window</td></tr>
          <tr><td><code>Space › ,</code></td><td>Open settings</td></tr>
        </tbody>
      </table>
      <p>While the hint is showing: <code>Esc</code> cancels, <code>Backspace</code> goes up a level, and <code>/</code> searches every shortcut. Click any key on the keyboard map in Settings to create or edit a shortcut.</p>
    </td>
  </tr>
</table>

## Features

**Typing is left alone**

- A quick tap of Space types a space; in fast typing, the next key landing on a held Space passes through without triggering a shortcut
- A key with no shortcut bound is typed as usual together with the space
- `Shift / Ctrl / Alt / Win + Space` are untouched; hold-Space-and-drag (panning a canvas) keeps working
- Automatically disabled in exclusive full-screen games and in any apps you exclude

**Shortcuts**

- One key, or a sequence of up to 8 keys; multiple shortcuts can run without releasing the leader
- Each shortcut can be limited to specific apps or excluded from them
- Prefix actions: `Space › G` runs something while `Space › G › H` stays reachable
- After running: return to the top level, stay on the current level (to repeat), or finish
- Conflicts are flagged on save: identical keys in overlapping scopes, or a shorter shortcut blocking a longer one

<details>
<summary><b>Leader keys</b>: Space is only the default; four kinds can live side by side</summary>

| Kind | Example | How it works |
| --- | --- | --- |
| Hold · quick tap kept | Space, a letter | Tap to type as usual, hold for shortcuts |
| Hold · dedicated key | CapsLock, F12 | Ready on press; the key loses its original function |
| Tap · combination | Alt+S | Press and release it, then press the trigger keys |
| Tap · single modifier | Right Ctrl | Tap it alone, then the trigger keys; or run an action with no trigger key |

</details>

<details>
<summary><b>Actions</b>: twelve kinds</summary>

| Action | What it does |
| --- | --- |
| Open app | Start it, or switch to it when running; when already in front, cycle its windows, minimize, switch back, or launch a new copy; arguments; rotate multiple apps on one key |
| Open URL | In the default browser or one you choose |
| File / folder | Optionally with an app you choose |
| Run file | Scripts, batch files, executables, with arguments |
| Run command | `cmd` or PowerShell, optionally without a window |
| Keystroke | Any combination; holding the trigger key repeats it |
| Insert text | Typed, or pasted with the clipboard restored; supports `{{cursor}}`, `{{clipboard}}`, `{{date}}`, `{{time}}` |
| Menu command | Run an item of the front window's menu bar, such as `File->Save As...` |
| Window | Halves, thirds, quarters, maximize, centre, restore, minimize, next display, close, custom position, switch to previous or same-app window |
| Input method | Switch to a language's input method, or the next one |
| Notification | Shows a tray notification; clicking it can open a URL |
| System | Lock, sleep, display off, show desktop, open settings, pause / resume SpaceHop |

</details>

<details>
<summary><b>Hint window and housekeeping</b></summary>

- Hint window: modern or classic style, dark, light, or following Windows; draggable anywhere; adjustable delay or turned off; familiar shortcuts (run 20+ times) dim automatically
- Export and import shortcuts (merge or replace; skip or overwrite duplicates), or copy/paste them through the clipboard
- Every save creates a backup; restore with one click in Settings › General
- Activity log: inspect how each key event was judged (kept in memory only; typed text is not recorded)

</details>

## Privacy, Security and Updates

### Local data on disk

SpaceHop stores all user state in `%APPDATA%\SpaceHop\` (overrideable via the `SPACEHOP_DIR` environment variable):

| File / folder | Purpose |
| --- | --- |
| `config.json` | Plain JSON configuration. Edit and save it directly — SpaceHop reloads changes automatically and keeps the previous valid config if there is an error |
| `config.json.bak` | The version immediately before the last save |
| `backups\` | Dated automatic backups (written at most once every 10 minutes; newest 30 kept) |
| `stats.json` | Per-shortcut run counts (only existing binding IDs) used to dim familiar shortcuts and show stats on About |
| `update.json` | Update check state (last check timestamp, latest version seen, last notified version) |
| `spacehop.log` | Diagnostic log (rotated to `spacehop.log.old` above 1 MB) |
| `welcomed` | Empty marker file indicating the first-run settings window has already been shown |

The **Activity** log is never written to disk — it keeps at most the latest 300 decision entries in memory and does not record typed content.

### Network scope & telemetry

- **Zero telemetry**: no analytics, crash uploads, keystrokes, or configuration data leave your machine.
- **Only one outbound check**: on release builds (`vX.Y.Z`), SpaceHop checks GitHub for a newer release roughly once a day (timer wakes every 6 hours and queries the server only when at least 20 hours have passed without a known update).
- **Strict host allowlist via WinHTTP**: requests use Windows WinHTTP with system certificates and proxy settings (`HTTPS_PROXY` / `ALL_PROXY` env vars first, then Windows Internet Settings). Only HTTPS `GET` requests to `github.com`, `api.github.com`, and `*.githubusercontent.com` are allowed (up to 5 redirects, each validated against the allowlist).
- **Opt out**: disable automatic checks in **Settings › About › Check for updates automatically** (sets `"noUpdateCheck": true` in `config.json`).

### Verification, SmartScreen & update safety

When an update is available, SpaceHop notifies you and adds **Update** to the tray menu. Nothing is downloaded, replaced, or restarted until you click:

1. Downloads the matching `.exe` (capped at 64 MB) and `SHA256SUMS.txt` from the release.
2. Verifies the SHA-256 digest against `SHA256SUMS.txt` and checks the Windows PE `MZ` header; any failure deletes the temporary file.
3. Runs a quick start-up probe (`--probe`, 15 s timeout) before touching the current binary.
4. Renames the running `.exe` to `.old`, moves the new binary in place, and starts it with `--after-update <pid>`. If the new version fails to start, it automatically rolls back to `.old`; once healthy, `.old` / `.bad` / `.new` are cleaned up.

- **Non-writable directories**: if SpaceHop lives in a read-only or protected folder (such as `Program Files`), it reports the permission error without modifying files and links to the Releases page for manual download.
- **SmartScreen & signing boundary**: releases are not code-signed, so SmartScreen may prompt on first run. `SHA256SUMS.txt` protects against corrupted or tampered downloads, not against a compromised release source.

## Command line

While SpaceHop is running, invoke the executable again with an argument to control it from scripts, launchers, or AI agents. Commands are forwarded to the running instance via a single-instance mutex (`Local\SpaceHop.Instance`) and `WM_COPYDATA`; if SpaceHop is not running, only no-argument launch or `--settings` starts it.

| Argument | Effect |
| --- | --- |
| `--settings` | Open the settings window |
| `--toggle` | Pause / resume SpaceHop (also `--enable`, `--disable`) |
| `--run "<name or id>"` | Execute a shortcut's action by display name or binding ID |
| `--reload` | Re-read `config.json` immediately |
| `--update` | Check for updates and install a newer release if available |
| `--quit` | Quit the running instance |

**Scripting / AI automation example (PowerShell):**

```powershell
# Inspect or edit %APPDATA%\SpaceHop\config.json (plain JSON), then reload
.\SpaceHop-amd64.exe --reload

# Trigger an existing shortcut, pause/resume, or run an update check
.\SpaceHop-amd64.exe --run "Notepad"
.\SpaceHop-amd64.exe --toggle
.\SpaceHop-amd64.exe --update
```

> [!TIP]
> Set `SPACEHOP_DIR` to point SpaceHop at an isolated folder when testing configurations or automating experiments without touching your personal `%APPDATA%\SpaceHop\config.json`.

## Known limits & troubleshooting

<details>
<summary><b>Common limits and fixes</b></summary>

| Limit / Issue | Cause & Solution |
| --- | --- |
| Shortcuts do not fire in an admin window | Windows blocks low-level hooks from sending input to elevated windows (UIPI). Run SpaceHop as administrator too if you need it there. |
| Menu command does nothing | Requires a standard Win32 menu bar. For browsers, Office, VS Code, and other custom-drawn apps, use the **Keystroke** action instead. |
| Cannot pick a specific IME under one language | Windows only exposes switching input methods by language. When multiple IMEs share a language, SpaceHop cannot address one directly. |
| Hint search (`/`) does not accept Chinese input | Search matches key presses directly against names, keys, and target paths without going through an IME. Search Chinese entries by their keys or path. |
| Settings window keyboard / screen reader support | Settings is currently mouse-only (except text inputs and key recording) and does not yet support screen readers. |
| Manual `config.json` edit ignored or warning shown | SpaceHop validates on reload; invalid JSON leaves the previous valid config active. Fix the syntax or restore from `config.json.bak` / `backups\`. |
| In-app update fails with permission error | The executable is inside a non-writable folder (e.g., `Program Files`). Move it to a user-writable folder or download the new `.exe` from [Releases][releases-latest]. |

</details>

## Build from source

<details>
<summary><b>Build, test & architecture layout</b> (Go 1.22+, builds on macOS, Linux, or Windows)</summary>

No external tools or third-party Go modules are needed:

```sh
./build.sh
```

Executables and `SHA256SUMS.txt` are written to `dist/`. The release version is read from [`VERSION`](./VERSION) (or pass one explicitly: `./build.sh 1.2.3`). Icons and Windows resources are generated purely in Go by `tools/mkicon` and `tools/mkres`.

| Directory | Contents | Needs Windows |
| --- | --- | --- |
| `internal/engine` | Tap-vs-hold detection, sequences, search | No |
| `internal/ui`, `internal/raster` | Settings window logic and software renderer | No |
| `internal/config`, `internal/update`, `internal/lnk`, `internal/i18n` | Config, backups, updater, `.lnk` parser, localization | No |
| `internal/win` | Keyboard/mouse hooks, hint overlay, tray, WinHTTP, actions | Yes |

```sh
go test ./...                               # logic, UI, raster, updater, and config tests
dist\SpaceHop-amd64.exe --selftest out      # real desktop self-test on Windows
dist\SpaceHop-amd64.exe --selftest out ui   # settings window only; sends no keys
```

The self-test sends real keystrokes, verifies pass-through rules, captures screenshots of the hint window and settings pages, exercises actions against Notepad, and measures hook and redraw timings. [CI][ci-workflow] builds both architectures on every commit and runs the self-test on Windows. On macOS, `tools/vm.sh` runs the same self-test inside a Parallels VM.

</details>

## Contributing

Issues for bug reports and feature ideas are welcome. Pull requests are welcome too — for larger changes, please open an issue first to discuss the approach.

Before opening a PR, run the same checks as [CI][ci-workflow]:

```sh
test -z "$(gofmt -l .)"
go vet ./... && GOOS=windows GOARCH=amd64 go vet ./... && GOOS=windows GOARCH=arm64 go vet ./...
go test ./...
```

**Security**: please do not report potential security issues (such as updater verification, hook behavior, or command execution bugs) in public issues. Use GitHub Security Advisories if enabled, or contact the maintainer privately.

## Acknowledgements

- **Design inspiration**: holding Space as a leader key comes from [SpaceLauncher](https://spacelauncherapp.com/) on macOS. SpaceHop is an independently written Windows program and is not affiliated with it.
- **Dependencies**: zero third-party Go dependencies ([`go.mod`](./go.mod) declares only `go 1.22`). SpaceHop relies solely on the Go standard library, native Windows APIs (including WinHTTP), and in-repo Go generators (`tools/mkicon`, `tools/mkres`) plus a compact SHA-256 implementation (`internal/update/sha256.go`).

## License

Licensed under the [**MIT + No Capture License (`MITNC-1.1`)**](./LICENSE) (`SPDX-License-Identifier: LicenseRef-MITNC-1.1`, source-available — not OSI Open Source). Anyone except an Excluded Party may freely use, copy, modify, distribute, and use this software commercially, provided copyright, license notices, and Section 2 remain intact; AI labs that train on public works while applying asymmetric research restrictions or VIP gating are excluded from license rights and text-and-data-mining uses. Provided "as is", without warranty.

[releases-latest]: https://github.com/Jaaayden/spacehop/releases/latest
[ci-workflow]: https://github.com/Jaaayden/spacehop/actions/workflows/ci.yml
