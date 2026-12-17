<div align="center">
  <img src="design/marketing/port-tools-icon-rounded.png" width="104" alt="Port Tools 图标">
  <h1>Port Tools</h1>
  <p><strong>把 localhost 端口还原成项目、应用和服务类型。</strong></p>
  <p>一个本地优先的 macOS 菜单栏工具，用来理解这台 Mac 上已经运行的开发服务。</p>
  <p><a href="README.md">English</a> · <strong>简体中文</strong></p>
  <p><a href="https://port-tools.popcornnn.xyz"><strong>port-tools.popcornnn.xyz</strong></a> · <a href="https://github.com/Popcornnnnnnnn/port-tools/releases/latest">下载 v1.0.10</a></p>
  <p>macOS 14+ · 原生 SwiftUI · 自包含 Go 核心 · 仅在本机运行</p>
</div>

<p align="center">
  <img src="design/marketing/github-hero-unified.png" width="100%" alt="Port Tools 深色与浅色界面，同时展示六个本地 Web 应用">
</p>

## 让 AI Agent 帮你安装（或直接下载 DMG / Homebrew）

直接下载[最新已签名 DMG](https://github.com/Popcornnnnnnnn/port-tools/releases/latest)、运行 `brew install --cask Popcornnnnnnnn/tap/port-tools`，或者把下面这段话发给 **Claude Code、Codex、Cursor 或任意编程 Agent**，让它帮你装好（或从源码构建）并验证：

```text
帮我在 Mac（macOS 14+）上安装 https://github.com/Popcornnnnnnnn/port-tools。优先通过 Homebrew Cask（`brew install --cask Popcornnnnnnnn/tap/port-tools`）或最新 GitHub Release DMG 安装（若我要求则按 README 从源码构建），启动 Port Tools，并在需要我于系统设置中批准可选的 `*.localhost` 无端口 helper 时提示我。
```

## `lsof` 找到 PID，Port Tools 找到 PID 背后的项目

开发一天之后，`localhost:4178`、`localhost:4317` 和 `localhost:7680` 可能都能打开，但端口号不会告诉你它们分别属于哪个 repository、worktree 和 application。

Port Tools 扫描 Mac 上已经运行的监听端口，并尝试还原它们的开发上下文：

- repository、branch 和 Git worktree；
- 最近的 application manifest 和相对路径；
- 已验证的 Web 页面或 supporting service；
- 真正可以打开的本地地址；
- 是否能够在不猜测的情况下安全停止进程。

它把操作系统层面的端口表，变成一张项目层面的本地开发环境地图。

## 痛点和解决方式放在一起

| 遇到的问题 | Port Tools 的处理方式 |
| --- | --- |
| “`4178` 到底属于哪个项目？” | 沿进程父子关系和工作目录定位 repository、branch、worktree 与 application。 |
| “为什么一个仓库跑出了四个 `node`？” | 按项目和应用组织服务，并区分可见 Web 页面与 supporting service。 |
| “端口又变了。” | 为应用分配 `phone-studio.localhost` 这样的无端口稳定地址。 |
| “这个旧服务可以安全结束吗？” | 展示停止计划，重新验证进程身份，只发送 `SIGTERM`，并确认监听端口已经释放。 |

无端口地址由 App 内置、仅监听本机回环地址的 macOS helper 提供。首次启用需要在系统设置中批准一次；之后 Port Tools 会自动维护所有 `*.localhost` 地址。如果端口 80 不可用，产品会明确退回 `:17890`。

## 和常见工具有什么区别

Port Tools 不打算替代开发者已经信任的工具，而是连接它们之间缺少的项目上下文。

| 工具 | 最擅长解决 | Port Tools 补充的部分 |
| --- | --- | --- |
| [`lsof`](https://github.com/lsof-org/lsof) / `netstat` | socket、端口和 PID | repository、worktree、application、Web 类型和可直接访问的地址 |
| Activity Monitor | 查看进程及资源占用 | 只关注开发 Web 服务，并围绕项目而不是 PID 组织信息 |
| `kill-port` / [`fkill`](https://github.com/sindresorhus/fkill) | 快速释放端口 | 归属证据、拒绝规则、身份复核和端口释放确认 |
| [Portless](https://github.com/vercel-labs/portless) | 用稳定域名启动应用 | 发现并识别那些已经通过其他命令、IDE 或 Agent 启动的服务 |
| [Caddy](https://caddyserver.com/docs/caddyfile/directives/reverse_proxy) | 灵活的反向代理基础设施 | 自动维护本地服务清单，并建立具有项目语义的路由归属 |
| Docker Desktop | 容器及其发布端口 | 将宿主机进程、worktree、application 和保守的 Docker 处理放在同一个视图中 |

## 一条完整的本地工作流

1. **发现**已经运行的 HTTP/HTTPS 服务，不要求改变原来的启动方式。
2. **识别**进程、repository、worktree、application 和服务角色。
3. **命名**并持久化一个稳定的 `*.localhost` 地址。
4. **打开或复制**菜单栏中可以直接访问的地址。
5. **安全停止**经过审查和重新验证的目标。

## 技术原理

原生 SwiftUI 菜单栏界面通过私有、仅当前用户可访问的 Unix socket 与内置 Go 核心通信。Go 核心负责发现监听端口、检查进程树和工作目录、读取 Git 与 application manifest 证据、探测 HTTP/HTTPS 行为、原子化保存别名，并运行仅绑定 loopback 的反向代理。

如果运行中的服务从 API 切换成网页，可以在服务菜单或详情页选择**重新探测服务**。探测会更新自动识别结果，并保留手动设置的显示方式。

对当前用户 `~/Library/LaunchAgents/` 下的 LaunchAgent，Port Tools 在停止时会默认通过 `launchctl bootout` 在当前登录会话中卸载它，确保启用 `KeepAlive` 的服务停止后不会自动重启。Port Tools 仍会拒绝停止 Docker、系统级或非当前用户的 `launchd` `KeepAlive` 代理、其他用户的进程、共享运行时、系统服务、桌面应用和同时匹配多个项目的进程。对于独立进程，请先核对命令和 PID。确认后，Port Tools 会重新验证进程与 LaunchAgent 身份，执行卸载或发送 `SIGTERM`，并在短暂停留复检后确认监听端口未立即被父进程或守护进程重启。如果未托管服务没有响应，只有进程树和监听端口仍与原计划一致时，才能在单独的 3 秒倒计时后确认发送 `SIGKILL`。

## 下载

从 [GitHub 最新版本](https://github.com/Popcornnnnnnnn/port-tools/releases/latest) 下载已签名的 Apple Silicon 安装包，并将 DMG 中的应用拖入“应用程序”。需要 macOS 14 或更高版本。

<details>
<summary><strong>从源码构建与验证命令（供 Agent 或贡献者参考）</strong></summary>

## 构建 v1.0

构建需要 Go 和 Xcode Command Line Tools。生成的应用是自包含的，运行时不需要 Python、Node.js、npm、Homebrew、Docker 或独立代理。

正式 Xcode 工程固定使用 Sparkle 2.9.4；调整工程结构后可从 `native/project.yml` 重新生成：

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

验证应用包和关键运行链路：

```bash
python3 native/trial/verify.py
```

</details>

## v1.0 边界

当前版本刻意保持本地化和保守策略：

- macOS 14 或更高版本；
- 正式 Release 仅支持 Apple Silicon；
- IPv4/IPv6 loopback 上的非特权端口代理；
- 不修改 `/etc/hosts`，不安装本地受信任 CA，不在 443 端口提供 HTTPS；
- 普通路由使用非特权端口 17890；可选的无端口 HTTP 地址由内置 helper 在系统设置批准后监听本机回环端口 80；
- 强制结束仅限独立确认并再次复核的 unmanaged 服务；
- 代码和自动测试不能代替真实的菜单栏交互验收。

## 工程资料

- [产品需求](docs/PRD-v0.1.md)
- [架构决策](docs/ADR-0001-production-architecture.md)
- [技术验证](docs/technical-spike.md)
- [打包要求](docs/packaging-requirements.md)
- [发布与公证流程](docs/releasing.md)

Port Tools 1.0.10 已发布。剩余验收和维护从 [Issues](https://github.com/Popcornnnnnnnn/port-tools/issues) 接续。
