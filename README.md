<div align="center">
  <img src="design/marketing/port-tools-icon-rounded.png" width="104" alt="Port Tools icon">
  <h1>Port Tools</h1>
  <p><strong>Turn localhost ports into projects, apps, and service types.</strong></p>
  <p>A local-first macOS menu-bar control plane for the development services already running on your Mac.</p>
  <p><strong>English</strong> · <a href="README.zh-CN.md">简体中文</a></p>
  <p><a href="https://port-tools.popcornnn.xyz"><strong>port-tools.popcornnn.xyz</strong></a> · <a href="https://github.com/Popcornnnnnnnn/port-tools/releases/latest">Download v1.0.11</a></p>
  <p>macOS 14+ · Native SwiftUI · Self-contained Go core · Local only</p>
</div>

<p align="center">
  <img src="design/marketing/github-hero-unified.png" width="100%" alt="Port Tools in light and dark appearance with six local Web apps">
</p>

## Install with your AI agent (or DMG / Homebrew)

Download the [latest signed DMG](https://github.com/Popcornnnnnnnn/port-tools/releases/latest), run `brew install --cask Popcornnnnnnnn/tap/port-tools`, or send this to **Claude Code, Codex, Cursor, or any coding agent** to install (or build from source) and verify it for you:

```text
Install https://github.com/Popcornnnnnnnn/port-tools on my Mac (macOS 14+). Prefer Homebrew Cask (`brew install --cask Popcornnnnnnnn/tap/port-tools`) or the latest GitHub Release DMG — or build from source following the README if I ask — launch Port Tools, and tell me if System Settings approval is needed for the optional port-free `*.localhost` helper.
```

## `lsof` finds a PID. Port Tools finds the project behind it.

After a day of coding, `localhost:4178`, `localhost:4317`, and `localhost:7680` may all respond—but a port number does not tell you which repository, worktree, or application you are looking at.

Port Tools scans the listeners already running on your Mac and reconstructs their development context:

- repository, branch, and Git worktree;
- nearest application manifest and relative path;
- verified Web page versus supporting service;
- the local address you can actually open;
- whether the process can be stopped without guessing.

It turns a machine-level port table into a project-level map of your local development environment.

## Pain and solution, in the same place

| When this happens | Port Tools does this |
| --- | --- |
| “What project owns port `4178`?” | Follows process ancestry and working directories back to the repository, branch, worktree, and application. |
| “Why are there four `node` processes for one repo?” | Groups applications by project and separates visible Web pages from supporting services. |
| “The port changed again.” | Assigns a stable address such as `phone-studio.localhost`, with no port to remember. |
| “Can I safely kill this old server?” | Shows a reviewed stop plan, revalidates process identity, sends `SIGTERM`, and confirms that the listeners were released. |

## How it compares

Port Tools does not replace the tools developers already trust. It connects the context between them.

| Tool | Best at | What Port Tools adds |
| --- | --- | --- |
| [`lsof`](https://github.com/lsof-org/lsof) / `netstat` | Sockets, ports, and PIDs | Repository, worktree, application, Web classification, and a usable address |
| Activity Monitor | Process and resource inspection | A Web-service-first view organized around development projects |
| `kill-port` / [`fkill`](https://github.com/sindresorhus/fkill) | Freeing a port quickly | Ownership evidence, refusal rules, identity revalidation, and listener-release verification |
| [Portless](https://github.com/vercel-labs/portless) | Starting apps on stable named URLs | Discovery and classification of services that are already running |
| [Caddy](https://caddyserver.com/docs/caddyfile/directives/reverse_proxy) | Flexible reverse-proxy infrastructure | Automatic local inventory and project-aware route ownership |
| Docker Desktop | Container and published-port management | One view for host processes, worktrees, applications, and conservative Docker handling |

## One local workflow

1. **Discover** HTTP/HTTPS listeners without changing how your app was started.
2. **Identify** the process, repository, worktree, application, and service role.
3. **Name** the service with a persistent `*.localhost` address.
4. **Open or copy** the address directly from the menu bar.

Port-free addresses use a bundled, loopback-only macOS helper. Enabling them requires one approval in System Settings; after that, Port Tools routes every saved `*.localhost` name automatically. If port 80 is unavailable, the app explicitly falls back to `:17890`.
5. **Stop safely** only after reviewing and revalidating the target.

## How it works

The native SwiftUI menu-bar app talks to a bundled Go core over a private, owner-only Unix socket. The Go core discovers listeners, inspects process ancestry and working directories, reads Git and application-manifest evidence, probes HTTP/HTTPS behavior, persists aliases atomically, and runs a loopback-only reverse proxy.

Use **Re-probe service** from the service menu or details view when a running server changes what it serves. This refreshes its detected role while preserving your display preferences.

Port Tools stops current-user `~/Library/LaunchAgents/` LaunchAgents via `launchctl bootout` so `KeepAlive` services stop cleanly without automatically restarting in the current login session. It refuses Docker, system-wide or non-user `launchd` `KeepAlive` agents, other-user, shared-runtime, system, desktop app, and ambiguous project targets. For a standalone process, review the command and PID before confirming. Eligible targets receive an identity-bound plan token, are revalidated immediately before unloading or sending `SIGTERM`, and count as stopped only when their listeners stay released instead of being immediately restarted by a supervisor. If an owned unmanaged service ignores SIGTERM, a separate 3-second confirmation can issue a second single-use plan for SIGKILL only if the full process tree and listeners still match the original plan.

## Download

Download the signed Apple Silicon app from the [latest GitHub release](https://github.com/Popcornnnnnnnn/port-tools/releases/latest) and drag it from the DMG to Applications. macOS 14 or later is required.

<details>
<summary><strong>Build from source &amp; verification commands (for agents or contributors)</strong></summary>

## Build v1.0

Building requires Go and Xcode Command Line Tools. The resulting app is self-contained and does not require Python, Node.js, npm, Homebrew, Docker, or a separate proxy at runtime.

The checked-in Xcode project pins Sparkle 2.9.4. Regenerate it from `native/project.yml` after changing project structure:

```bash
cd native
xcodegen generate --spec project.yml
xcodebuild -project PortTools.xcodeproj -scheme PortTools -configuration Debug build
```

```bash
git clone https://github.com/Popcornnnnnnnn/port-tools.git
cd port-tools
native/trial/build.sh
open "native/.build/Port Tools.app"
```

Verify the bundle and its critical runtime paths:

```bash
python3 native/trial/verify.py
```

</details>

## v1.0 boundary

The current release is deliberately local and conservative:

- macOS 14 or later;
- Apple Silicon only for public Release builds;
- IPv4/IPv6 loopback proxy on an unprivileged port;
- no `/etc/hosts` edits, trusted local CA, or HTTPS listener on port 443;
- ordinary routing uses unprivileged port 17890; optional port-free HTTP uses the bundled loopback port-80 helper after approval in System Settings;
- force termination is limited to the separately confirmed, revalidated unmanaged-service path;
- no claim that code-level tests replace real menu-bar interaction testing.

## Engineering notes

- [Product requirements](docs/PRD-v0.1.md)
- [Architecture decision](docs/ADR-0001-production-architecture.md)
- [Technical spike](docs/technical-spike.md)
- [Packaging requirements](docs/packaging-requirements.md)
- [Release and notarization](docs/releasing.md)

Port Tools 1.0.11 is released. Remaining acceptance and maintenance are tracked in [Issues](https://github.com/Popcornnnnnnnn/port-tools/issues).


<!-- workspace-maintenance:start -->
## 维护与问题入口

代码与必要文档沿用 [GitHub 仓库](https://github.com/Popcornnnnnnnn/port-tools)；需跟进的问题统一从 [Issues](https://github.com/Popcornnnnnnnn/port-tools/issues) 接续，先查重，再记录进展与完成条件。
未完成开发的快照保存在 `archive/workspace-backup-20261010` 归档标签，便于恢复与接续；该标签不代表功能已验收。
项目功能与验收沿用已有记录。
<!-- workspace-maintenance:end -->
