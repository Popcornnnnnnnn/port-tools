(function () {
  'use strict';

  var I18N = {
    en: {
      'meta.title': 'Port Tools — Turn localhost ports into projects, apps, and service types',
      'nav.skip': 'Skip to main content',
      'nav.primaryAria': 'Primary navigation',
      'nav.demo': 'Interactive Demo',
      'nav.compare': 'Compare',
      'nav.architecture': 'Architecture',
      'nav.install': 'Install',
      'nav.studio': 'Studio',
      'nav.menuAria': 'Section navigation',
      'nav.mobileAria': 'Mobile section navigation',
      'controls.langLabel': '中文',
      'controls.langAria': '中文 — Switch language to Chinese',
      'controls.toLight': 'Switch to light theme',
      'controls.toDark': 'Switch to dark theme',
      'hero.eyebrow': 'macOS 14+ MENU BAR · APPLE SILICON · MIT',
      'hero.titleMid': ' finds a PID. ',
      'hero.titleEnd': 'Port\u00A0Tools finds the project behind it.',
      'hero.subPre': 'A local-first macOS menu-bar control plane for the development services already running on your Mac. Reconstruct repositories, Git worktrees, application manifests, stable ',
      'hero.subPost': ' routes, and identity-bound Safe Stop without changing how you start your apps.',
      'hero.ctaDownload': 'Download v1.0.11 (.dmg)',
      'hero.ctaDemo': 'Try Menu\u2011Bar Demo',
      'hero.ctaRepo': 'GitHub',
      'common.copy': 'Copy',
      'common.copied': 'Copied',
      'trust.t1Title': 'SwiftUI + Bundled Go Core',
      'trust.t1Sub': 'Private Unix socket · Zero runtime deps',
      'trust.t2Title': 'Stable *.localhost Routes',
      'trust.t2Sub': ':17890 default · Optional :80 helper',
      'trust.t3Title': 'Revalidated Safe Stop',
      'trust.t3Sub': 'Refuses Docker & ambiguous targets',
      'trust.t4Title': 'Local-Only · MIT',
      'trust.t4Sub': 'No accounts, telemetry, or /etc/hosts edits',
      'stage.aria': 'Port Tools real macOS app screenshots',
      'stage.lightAlt': 'Port Tools menu-bar popover in light appearance showing grouped local web projects',
      'stage.darkAlt': 'Port Tools menu-bar popover in dark appearance showing grouped local web projects',
      'stage.liveBadge': '● LIVE',
      'stage.projectsCount': '6 projects',
      'stage.caption': 'Real macOS popover captures',
      'stage.groupAria': 'Screenshot appearance preview',
      'stage.auto': 'Auto',
      'stage.light': 'Light',
      'stage.dark': 'Dark',
      'stage.compare': 'Compare',
      'wb.heading': 'Interactive Menu\u2011Bar Workbench',
      'wb.sub': 'Click any service to inspect reconstructed Git and manifest evidence, edit its *.localhost alias, toggle the port-free helper, or walk through Safe Stop, 3-second Force Stop, and Docker refusal.',
      'wb.popoverAria': 'Simulated Port Tools menu-bar popover',
      'wb.demoBadge': '● DEMO',
      'wb.reset': 'Reset demo',
      'wb.helperOn': 'Port-free addresses are active.',
      'wb.helperOff': 'Port-free addresses are off. Addresses use :17890.',
      'wb.helperBtnOn': 'Helper :80 ON',
      'wb.helperBtnOff': 'Helper :80 OFF',
      'wb.helperToggle': 'Port-free helper on port 80',
      'wb.searchLabel': 'Filter services and listeners',
      'wb.searchPlaceholder': 'Filter projects, services, or ports…',
      'wb.otherWeb': 'Other Web endpoints (read-only)',
      'wb.otherWeb1': 'Vite HMR status socket (loopback)',
      'wb.otherWeb2': 'Preview docs health endpoint (HTTP 404)',
      'wb.otherListeners': 'Other listeners (read-only)',
      'wb.otherLis1': 'redis-server (non-HTTP TCP)',
      'wb.otherLis2': 'postgres (non-HTTP TCP)',
      'wb.otherLis3': 'mDNSResponder (system)',
      'wb.updated': 'Simulated local snapshot',
      'wb.shortcutHint': 'Press / in workbench to search',
      'wb.empty': 'No services match that filter.',
      'wb.inspect': 'Inspect',
      'wb.inspectAria': 'Inspect {name}',
      'wb.selected': 'View inspector',
      'wb.selectedAria': 'View inspector for {name}',
      'wb.forceDemo': 'Force Stop demo',
      'wb.stop': 'Review stop',
      'wb.stopAria': 'Review stop for {name}',
      'wb.stopPolicy': 'View stop policy',
      'wb.stopPolicyAria': 'View stop policy for {name}',
      'wb.restart': 'Restart',
      'wb.restartAria': 'Restart {name}',
      'wb.rename': 'Edit alias',
      'wb.copyRouteAria': 'Copy address for {name}',
      'wb.renameAria': 'Edit alias for {name}',
      'wb.aliasInputAria': 'Alias for {name}',
      'wb.save': 'Save',
      'wb.cancel': 'Cancel',
      'wb.supportToggle': '1 supporting',
      'wb.supportAria': '1 supporting — Toggle supporting service details for {name}',
      'wb.supportDetail': 'Supporting API · 127.0.0.1:3001 · HTTP 200 application/json (kept separate from openable Web pages)',
      'wb.protectedDocker': 'Docker · Protected',
      'wb.shieldStoppedSr': 'Stopped',
      'wb.stoppedLabel': 'Stopped · listener released',
      'wb.aliasError': 'Use 1–39 lowercase letters, digits, or hyphens (start and end with a letter or digit).',
      'wb.aliasDup': 'That alias is already assigned to another service.',
      'ins.kicker': 'EVIDENCE INSPECTOR',
      'ins.kickerStop': 'SAFE STOP REVIEW',
      'ins.kickerForce': 'FORCE STOP REVIEW',
      'ins.kickerRefused': 'STOP REFUSED',
      'ins.badgeRunning': 'Verified Web Page',
      'ins.badgeStopped': 'Stopped',
      'ins.badgeIgnoresSigterm': 'Ignores SIGTERM Demo',
      'ins.pid': 'PID & Ancestry',
      'ins.repo': 'Git Repository',
      'ins.cwd': 'Working Directory',
      'ins.manifest': 'Manifest',
      'ins.bind': 'Bind Scope',
      'ins.probe': 'HTTP Probe',
      'ins.probeStoppedPrefix': 'Last probe before stop: ',
      'ins.route': 'Active Route',
      'ins.stopPolicy': 'Stop Policy',
      'ins.policyOwned': 'Eligible (current user, attributed)',
      'ins.policyForce': 'Eligible (ignores SIGTERM → demos 3s SIGKILL)',
      'ins.policyDocker': 'Refused (Docker published port)',
      'ins.copyRoute': 'Copy address',
      'ins.copyOrig': 'Copy original address',
      'ins.restartBtn': 'Restart service',
      'ins.stopTitle': 'Stop this service?',
      'ins.stopSub': 'This demo checks the service and its related processes again before simulating a stop request (SIGTERM).',
      'ins.planToken': 'Stop plan ID',
      'ins.pidOrder': 'Process IDs (PID) in stop order',
      'ins.verifyPort': 'Then check that the port is free',
      'ins.confirmStop': 'Stop service',
      'ins.stopping': 'Revalidating and stopping…',
      'ins.stopLog1': '1. Revalidated PID {pid} start time and command line.',
      'ins.stopLog2': '2. Sent SIGTERM to {pid}.',
      'ins.stopLog3': '3. Verified listener 127.0.0.1:{port} released.',
      'ins.stopLogFail': '3. Listener 127.0.0.1:{port} still bound after grace window (process ignored SIGTERM).',
      'ins.forceTitle': 'Force stop this service?',
      'ins.forceSub': 'A force stop (SIGKILL) ends the listed processes immediately. The demo checks each process and port again first.',
      'ins.forceCountdown': 'Force stop available in {n} s…',
      'ins.forceNow': 'Force stop now',
      'ins.forceDone': 'Second single-use plan revalidated PID {pid}, sent SIGKILL, and verified 127.0.0.1:{port} released.',
      'ins.refusedTitle': 'Cannot stop this service safely',
      'ins.refusedBody': 'Docker owns this published port. To free it, find the service in Docker Desktop and select Stop, or run docker compose stop <service> from its Compose project directory.',
      'ins.back': 'Back to evidence',
      'ins.backToList': 'Back to services',
      'ins.emptyTitle': 'No matching services',
      'ins.emptyBody': 'Clear or adjust your filter in the service list to inspect ownership evidence or test Safe Stop.',
      'wb.clearSearch': 'Clear search',
      'wb.searchCount': 'Projects: {projects} · Other Web: {web} · Other listeners: {listeners}',
      'ins.secondaryTitle': 'Matching endpoints and listeners',
      'ins.secondaryBody': 'Choose a matching endpoint or listener in the service list to see its details.',
      'ins.secondaryWeb': 'This endpoint does not serve a verified Web page. It is listed for reference without an alias or stop actions.',
      'ins.secondaryTcp': 'This TCP listener does not serve HTTP. It is listed for reference without an alias or stop actions.',
      'ins.secondarySystem': 'This listener belongs to a system service. It is listed for reference without an alias or stop actions.',
      'ins.open': 'Simulate opening',
      'ins.openHint': 'See which local address the app would open in your browser.',
      'ins.openPreview': 'In the app, Open would launch {url}. This address is simulated.',
      'msg.safeStopCanceled': 'Safe stop canceled',
      'msg.forceStopCanceled': 'Force stop canceled',
      'cmp.heading': 'Pain & Solution, in the Same Place',
      'cmp.sub': 'Port Tools does not replace the CLI and OS utilities developers already rely on. It connects the missing project context between them.',
      'cmp.p1Tag': 'OWNERSHIP',
      'cmp.p1Q': '“What project owns port 4178?”',
      'cmp.p1A': 'Follows process ancestry and working directories back to the repository, branch, Git worktree, and nearest application manifest.',
      'cmp.p2Tag': 'GROUPING',
      'cmp.p2Q': '“Why are there four node processes for one repo?”',
      'cmp.p2A': 'Groups applications by repository checkout and separates openable Web pages from background supporting services.',
      'cmp.p3Tag': 'ROUTING',
      'cmp.p3Q': '“The port changed again.”',
      'cmp.p3A': 'Assigns a persistent address such as phone-studio.localhost (or :17890 without the helper), so you never memorize random dev ports.',
      'cmp.p4Tag': 'SAFE STOP',
      'cmp.p4Q': '“Can I safely kill this old server?”',
      'cmp.p4A': 'Shows a reviewed stop plan, revalidates PID identity before SIGTERM, confirms listeners released, and refuses Docker or shared runtimes.',
      'cmp.caption': 'How Port Tools complements existing developer tools',
      'cmp.colTool': 'Tool',
      'cmp.colBest': 'Best at',
      'cmp.colAdd': 'What Port Tools adds',
      'cmp.r1Best': 'Sockets, ports, and PIDs',
      'cmp.r1Add': 'Repository, worktree, application manifest, Web classification, and a usable address',
      'cmp.r2Name': 'Activity Monitor',
      'cmp.r2Best': 'Process and resource inspection',
      'cmp.r2Add': 'A Web-service-first view organized around development projects',
      'cmp.r3Best': 'Freeing a port quickly',
      'cmp.r3Add': 'Ownership evidence, refusal rules, identity revalidation, and listener-release verification',
      'cmp.r4Best': 'Starting apps on stable named URLs',
      'cmp.r4Add': 'Discovery and classification of services that are already running',
      'cmp.r5Best': 'Flexible reverse-proxy infrastructure',
      'cmp.r5Add': 'Automatic local inventory and project-aware route ownership',
      'cmp.r6Best': 'Container and published-port management',
      'cmp.r6Add': 'One view for host processes, worktrees, applications, and conservative Docker handling',
      'arch.heading': 'One Local Workflow & Narrow Guardrails',
      'arch.sub': 'The native SwiftUI menu-bar app talks to a bundled Go core over a private, owner-only Unix socket—keeping scanning, probing, routing, and Safe Stop self-contained on your Mac.',
      'arch.w1Title': 'Discover',
      'arch.w1Body': 'Scan live HTTP/HTTPS listeners without changing how your app was started.',
      'arch.w2Title': 'Identify',
      'arch.w2Body': 'Match process trees and cwd to Git repo, worktree, manifest, and page title.',
      'arch.w3Title': 'Name',
      'arch.w3Body': 'Assign and persist a clean *.localhost route atomically across restarts.',
      'arch.w4Title': 'Open or Copy',
      'arch.w4Body': 'Jump straight to the page or copy either the alias or original :port URL.',
      'arch.w5Title': 'Stop Safely',
      'arch.w5Body': 'Revalidate target PIDs, send SIGTERM, and verify the socket was released.',
      'arch.c1Tag': 'IPC BOUNDARY',
      'arch.c1Title': 'Native SwiftUI + Bundled Go Core',
      'arch.c1Body': 'Communicates over a 0600 owner-only Unix socket (runtime/core.sock inside a 0700 directory). No Python, Node.js, Homebrew, or external proxy needed at runtime.',
      'arch.c2Tag': 'PORT-FREE HELPER',
      'arch.c2Title': 'Loopback-Only :80 Forwarding',
      'arch.c2Body': 'Optional SMAppService LaunchDaemon binds only 127.0.0.1:80 and [::1]:80 and forwards solely to 127.0.0.1:17890, falling back cleanly if busy or unapproved.',
      'arch.c3Tag': 'SAFE STOP',
      'arch.c3Title': 'Single-Use Plan & Refusal Policy',
      'arch.c3Body': 'Review the command and PID for standalone services. Ambiguous project matches are blocked. Force stop requires the same process tree and listeners after SIGTERM.',
      'arch.c4Tag': 'V1.0.6 FOOTPRINT',
      'arch.c4Title': 'Quiet Idle Scanning',
      'arch.c4Body': 'Stops re-probing already-classified live listeners, backs off HTTP 501 responses, batches process inspection, and runs background refreshes on a 5-minute cadence.',
      'arch.boundTitle': 'v1.0 Scope & Deliberate Boundaries',
      'arch.b1': 'macOS 14 Sonoma or later; public Release builds target Apple Silicon (arm64).',
      'arch.b2': 'Loopback-only IPv4/IPv6 proxy—no accounts, telemetry, or public tunnels.',
      'arch.b3': 'Zero /etc/hosts edits, zero trusted local CA installation, and no port 443 HTTPS listener.',
      'arch.b4': 'Ordinary routing uses :17890; port-free *.localhost requires one System Settings approval.',
      'inst.heading': 'Install, Build & v1.0.11 Release Notes',
      'inst.sub': 'Install via Homebrew Cask, download the signed and notarized Apple Silicon DMG, or build the self-contained bundle locally with Go and Xcode Command Line Tools.',
      'inst.tablistAria': 'Port Tools installation options',
      'inst.tab1': 'Homebrew Cask',
      'inst.tab2': 'Direct DMG (v1.0.11)',
      'inst.tab3': 'Build from Source',
      'inst.tab4': 'v1.0.11 Release Notes',
      'inst.barBrew': 'zsh · Homebrew Cask (Apple Silicon · macOS 14+)',
      'inst.barDmg': 'zsh · Signed & Notarized v1.0.11 DMG (10.2 MiB)',
      'inst.barBuild': 'zsh · Build & Verify Bundle Locally',
      'inst.codeAriaBrew': 'Homebrew Cask installation commands',
      'inst.codeAriaDmg': 'Direct DMG download and SHA-256 verification commands',
      'inst.codeAriaBuild': 'Build and verify Port Tools from source commands',
      'inst.dlLink': 'Download DMG',
      'inst.cBrew1': '# Install via personal Homebrew tap',
      'inst.cBrew2': '# Upgrade later (Sparkle built in)',
      'inst.cDmg1': '# Download DMG & verify SHA-256',
      'inst.cBuild1': '# Verify bundle & runtime paths',
      'inst.relTitle': 'Port Tools 1.0.11 (Released 2026-12-20)',
      'inst.rel1': 'HTML page title extraction now skips inline script, style, SVG, MathML, template, noscript, and comment blocks so literal <title> text inside scripts or icons never replaces the real page title.',
      'inst.rel2': 'Stopping a current-user launchd LaunchAgent unloads it for the current login session via launchctl bootout so KeepAlive services stay stopped.',
      'inst.rel3': 'System and global LaunchAgents remain protected, and supervisor respawns are detected instead of reporting a false stop.',
      'inst.relDmg': 'Download v1.0.11 DMG',
      'inst.relAll': 'All Releases',
      'inst.relFeed': 'Sparkle Update Feed',
      'footer.brand': 'Port Tools v1.0.11 · MIT',
      'footer.note': ' — Runs locally on your Mac. No accounts, telemetry, or /etc/hosts changes.',
      'footer.aria': 'Footer navigation',
      'footer.releases': 'Releases',
      'footer.updates': 'Updates',
      'footer.issues': 'Issues',
      'msg.themeDark': 'Dark theme enabled',
      'msg.themeLight': 'Light theme enabled',
      'msg.langSwitched': 'Switched to English',
      'msg.demoReset': 'Demo reset',
      'msg.stopped': '{name} stopped',
      'msg.restarted': '{name} restarted',
      'msg.forceStopped': '{name} force stopped',
      'msg.forceReady': 'Force stop is now available for {name}',
      'msg.sigtermIgnored': '{name} ignored SIGTERM and is still listening',
      'msg.aliasUpdated': '{name} route updated to {url}',
      'msg.copiedVal': 'Copied {val}',
      'msg.inspecting': 'Inspecting {name}',
      'msg.clipboardUnavailable': 'Clipboard permission unavailable',
      'msg.copyFallbackTitle': 'Clipboard unavailable — copy manually below:',
      'msg.copyFallbackInputAria': 'Text to copy manually',
      'msg.close': 'Close'
    },
    'zh-Hans': {
      'meta.title': 'Port Tools — 把 localhost 端口还原成项目、应用和服务类型',
      'nav.skip': '跳到正文',
      'nav.primaryAria': '主导航',
      'nav.demo': '交互演示',
      'nav.compare': '对比与方案',
      'nav.architecture': '技术边界',
      'nav.install': '安装与构建',
      'nav.studio': '工作室',
      'nav.menuAria': '页面导航',
      'nav.mobileAria': '移动端页面导航',
      'controls.langLabel': 'EN',
      'controls.langAria': 'EN — Switch language to English',
      'controls.toLight': '切换到浅色模式',
      'controls.toDark': '切换到深色模式',
      'hero.eyebrow': 'macOS 14+ 菜单栏 · APPLE SILICON · MIT',
      'hero.titleMid': ' 找到 PID，',
      'hero.titleEnd': 'Port\u00A0Tools 看清背后的项目',
      'hero.subPre': '本地优先的 macOS 菜单栏工具，无需改变启动方式，即可把运行中的 localhost 端口识别为对应仓库、Git worktree、应用清单与稳定的 ',
      'hero.subPost': ' 地址，并在关闭服务前提供身份复核的安全停止流程。',
      'hero.ctaDownload': '下载 v1.0.11 (.dmg)',
      'hero.ctaDemo': '体验菜单栏演示',
      'hero.ctaRepo': 'GitHub 仓库',
      'common.copy': '复制',
      'common.copied': '已复制',
      'trust.t1Title': '原生 SwiftUI + 内置 Go 核心',
      'trust.t1Sub': '私有 Unix socket · 运行时零外部依赖',
      'trust.t2Title': '稳定 *.localhost 路由',
      'trust.t2Sub': '默认 :17890 · 可选 :80 免端口 Helper',
      'trust.t3Title': '身份复核安全停止',
      'trust.t3Sub': '自动拒绝 Docker 与归属不明进程',
      'trust.t4Title': '仅限本机 · MIT 开源',
      'trust.t4Sub': '无账号、无遥测、不改 /etc/hosts',
      'stage.aria': 'Port Tools 真实 macOS 应用界面截图',
      'stage.lightAlt': '浅色外观下的 Port Tools 菜单栏弹窗截图，展示按项目分组的本地 Web 服务',
      'stage.darkAlt': '深色外观下的 Port Tools 菜单栏弹窗截图，展示按项目分组的本地 Web 服务',
      'stage.liveBadge': '● 运行中',
      'stage.projectsCount': '6 个项目',
      'stage.caption': '真实 macOS 菜单栏弹窗截图',
      'stage.groupAria': '截图外观切换',
      'stage.auto': '自动',
      'stage.light': '浅色',
      'stage.dark': '深色',
      'stage.compare': '双模式对比',
      'wb.heading': '交互式菜单栏工作台',
      'wb.sub': '点击任意服务查看还原出的 Git 与应用清单证据、修改 *.localhost 别名、切换免端口 Helper，或体验模拟安全停止、3 秒倒计时强制停止与 Docker 拒绝策略。',
      'wb.popoverAria': 'Port Tools 菜单栏弹窗交互模拟',
      'wb.demoBadge': '● 交互演示',
      'wb.reset': '重置演示',
      'wb.helperOn': '免端口 Helper 已启用（访问地址无需端口号）。',
      'wb.helperOff': '免端口 Helper 未启用，当前使用默认 :17890 回退端口。',
      'wb.helperBtnOn': 'Helper :80 已开启',
      'wb.helperBtnOff': 'Helper :80 已关闭',
      'wb.helperToggle': '80 端口免端口 Helper',
      'wb.searchLabel': '筛选服务与监听端口',
      'wb.searchPlaceholder': '筛选项目、服务或端口…',
      'wb.otherWeb': '其他 Web 端点（只读）',
      'wb.otherWeb1': 'Vite HMR 状态 socket（本机回环）',
      'wb.otherWeb2': '预览文档健康检查端点（HTTP 404）',
      'wb.otherListeners': '其他监听端口（只读）',
      'wb.otherLis1': 'redis-server（非 HTTP TCP）',
      'wb.otherLis2': 'postgres（非 HTTP TCP）',
      'wb.otherLis3': 'mDNSResponder（系统服务）',
      'wb.updated': '本地模拟快照',
      'wb.shortcutHint': '工作台内按 / 搜索',
      'wb.empty': '没有匹配当前筛选条件的服务。',
      'wb.inspect': '查看详情',
      'wb.inspectAria': '查看详情：{name}',
      'wb.selected': '查看详情',
      'wb.selectedAria': '查看 {name} 的详情',
      'wb.forceDemo': '强制停止演示',
      'wb.stop': '检查停止计划',
      'wb.stopAria': '检查停止计划：{name}',
      'wb.stopPolicy': '查看停止策略',
      'wb.stopPolicyAria': '查看停止策略：{name}',
      'wb.restart': '重启',
      'wb.restartAria': '重启：{name}',
      'wb.rename': '修改别名',
      'wb.copyRouteAria': '复制：{name} 地址',
      'wb.renameAria': '修改别名：{name}',
      'wb.aliasInputAria': '{name} 的本地别名',
      'wb.save': '保存',
      'wb.cancel': '取消',
      'wb.supportToggle': '1 个辅助服务',
      'wb.supportAria': '1 个辅助服务 — 切换 {name} 的辅助服务详情',
      'wb.supportDetail': '辅助服务 · 127.0.0.1:3001 · HTTP 200 application/json（与可打开 Web 页面分层展示）',
      'wb.protectedDocker': 'Docker · 受保护',
      'wb.shieldStoppedSr': '已停止',
      'wb.stoppedLabel': '已停止 · 监听端口已释放',
      'wb.aliasError': '请使用 1–39 位小写字母、数字或连字符（首尾须为字母或数字）。',
      'wb.aliasDup': '该别名已被其他服务占用。',
      'ins.kicker': '归属证据详情',
      'ins.kickerStop': '安全停止审查',
      'ins.kickerForce': '强制停止确认',
      'ins.kickerRefused': '拒绝停止',
      'ins.badgeRunning': '已验证 Web 页面',
      'ins.badgeStopped': '已停止',
      'ins.badgeIgnoresSigterm': '忽略 SIGTERM 演示',
      'ins.pid': 'PID 与进程树',
      'ins.repo': 'Git 仓库',
      'ins.cwd': '工作目录',
      'ins.manifest': '应用清单',
      'ins.bind': '监听范围',
      'ins.probe': 'HTTP 探测',
      'ins.probeStoppedPrefix': '停止前最后探测：',
      'ins.route': '当前路由',
      'ins.stopPolicy': '停止策略',
      'ins.policyOwned': '允许停止（当前用户且归属明确）',
      'ins.policyForce': '允许停止（模拟忽略 SIGTERM → 触发 3 秒 SIGKILL）',
      'ins.policyDocker': '拒绝停止（Docker 映射端口）',
      'ins.copyRoute': '复制地址',
      'ins.copyOrig': '复制原始地址',
      'ins.restartBtn': '重新启动演示服务',
      'ins.stopTitle': '停止此服务？',
      'ins.stopSub': '演示会先重新核对服务及其关联进程，再模拟发送停止请求（SIGTERM）。',
      'ins.planToken': '停止计划编号',
      'ins.pidOrder': '进程编号（PID）及停止顺序',
      'ins.verifyPort': '停止后检查端口是否已释放',
      'ins.confirmStop': '停止服务',
      'ins.stopping': '正在重新验证并停止…',
      'ins.stopLog1': '1. 已复核 PID {pid} 启动时间与命令行。',
      'ins.stopLog2': '2. 已向 {pid} 发送 SIGTERM。',
      'ins.stopLog3': '3. 已确认 127.0.0.1:{port} 监听端口释放。',
      'ins.stopLogFail': '3. 等待后 127.0.0.1:{port} 仍在监听（目标进程忽略了 SIGTERM）。',
      'ins.forceTitle': '强制停止此服务？',
      'ins.forceSub': '强制停止（SIGKILL）会立即结束列出的进程。演示会先逐一核对进程与端口。',
      'ins.forceCountdown': '{n} 秒后可强制停止…',
      'ins.forceNow': '立即强制停止',
      'ins.forceDone': '二次复核计划已核对 PID {pid} 并发送 SIGKILL，127.0.0.1:{port} 端口已确认释放。',
      'ins.refusedTitle': '无法安全停止此服务',
      'ins.refusedBody': '此映射端口由 Docker 管理。要释放端口，请在 Docker Desktop 中找到服务并选择停止，或在 Compose 项目目录运行 docker compose stop <service>。',
      'ins.back': '返回证据详情',
      'ins.backToList': '返回服务列表',
      'ins.emptyTitle': '没有匹配的服务',
      'ins.emptyBody': '清除或调整筛选关键词，即可继续查看归属证据或演示安全停止。',
      'wb.clearSearch': '清空搜索',
      'wb.searchCount': '搜索结果：{projects} 个项目 · {web} 个其他 Web 端点 · {listeners} 个其他监听端口',
      'ins.secondaryTitle': '匹配的端点与监听端口',
      'ins.secondaryBody': '在服务列表中选择匹配的端点或监听端口，即可查看详情。',
      'ins.secondaryWeb': '此端点未提供已验证的 Web 页面。此处仅供查看，不提供别名或停止操作。',
      'ins.secondaryTcp': '此 TCP 监听端口不提供 HTTP 服务。此处仅供查看，不提供别名或停止操作。',
      'ins.secondarySystem': '此监听端口属于系统服务。此处仅供查看，不提供别名或停止操作。',
      'ins.open': '模拟打开地址',
      'ins.openHint': '查看应用会在浏览器中打开哪个本地地址。',
      'ins.openPreview': '在应用中，「打开」会在浏览器中访问 {url}。这是模拟地址。',
      'msg.safeStopCanceled': '已取消安全停止',
      'msg.forceStopCanceled': '已取消强制停止',
      'cmp.heading': '痛点和解决方式，放在一起',
      'cmp.sub': 'Port Tools 不打算替代开发者已经信任的工具，而是补齐它们之间缺少的项目上下文。',
      'cmp.p1Tag': '归属识别',
      'cmp.p1Q': '“4178 端口到底是哪个项目开的？”',
      'cmp.p1A': '顺着进程祖先与工作目录追溯到仓库、分支、Git worktree 与最近的应用清单。',
      'cmp.p2Tag': '项目分组',
      'cmp.p2Q': '“为什么同一个仓库里有四个 node 进程？”',
      'cmp.p2A': '按仓库和 worktree 分组展示应用，并把可直接打开的 Web 页面与后台辅助服务区分开。',
      'cmp.p3Tag': '稳定路由',
      'cmp.p3Q': '“端口又变了，记不住。”',
      'cmp.p3A': '分配持久化地址，例如 phone-studio.localhost（未启用免端口 Helper 时使用 :17890），无需记住随机开发端口。',
      'cmp.p4Tag': '安全停止',
      'cmp.p4Q': '“这个旧服务现在能安全关掉吗？”',
      'cmp.p4A': '展示停止计划，在发送 SIGTERM 前复核进程身份并确认端口释放；Docker 与共享 runtime 一律拒绝。',
      'cmp.caption': 'Port Tools 与常见开发工具的协作定位',
      'cmp.colTool': '工具',
      'cmp.colBest': '最擅长解决',
      'cmp.colAdd': 'Port Tools 补充的部分',
      'cmp.r1Best': 'socket、端口和 PID',
      'cmp.r1Add': '仓库、worktree、应用清单、Web 类型和可直接访问的地址',
      'cmp.r2Name': '活动监视器',
      'cmp.r2Best': '查看进程及资源占用',
      'cmp.r2Add': '只聚焦开发 Web 服务，并围绕项目而不是孤立 PID 组织信息',
      'cmp.r3Best': '快速释放端口',
      'cmp.r3Add': '归属证据、拒绝规则、身份复核和端口释放确认',
      'cmp.r4Best': '用稳定域名启动应用',
      'cmp.r4Add': '直接发现并识别已经通过其他命令、IDE 或 Agent 启动的服务',
      'cmp.r5Best': '灵活的反向代理基础设施',
      'cmp.r5Add': '自动维护本地服务清单，并建立项目语义的路由归属',
      'cmp.r6Best': '容器及其映射端口管理',
      'cmp.r6Add': '把宿主机进程、worktree、应用和保守的 Docker 处理放在同一视图中',
      'arch.heading': '本地工作流与清晰边界',
      'arch.sub': '原生 SwiftUI 菜单栏界面通过私有、仅当前用户可访问的 Unix socket 与内置 Go 核心通信，扫描、探测、路由与安全停止完全在本地完成。',
      'arch.w1Title': '发现',
      'arch.w1Body': '扫描已在运行的 HTTP/HTTPS 服务，不要求修改原来的启动命令。',
      'arch.w2Title': '识别',
      'arch.w2Body': '根据进程树与 cwd 匹配 Git 仓库、worktree、应用清单与网页标题。',
      'arch.w3Title': '命名',
      'arch.w3Body': '原子化持久化 *.localhost 别名，重开项目后依然稳定。',
      'arch.w4Title': '打开或复制',
      'arch.w4Body': '在菜单栏直接打开，或一键复制别名地址与原始端口地址。',
      'arch.w5Title': '安全停止',
      'arch.w5Body': '再次核对进程身份后发送 SIGTERM，并确认监听端口真正释放。',
      'arch.c1Tag': 'IPC 边界',
      'arch.c1Title': '原生 SwiftUI + 内置 Go 核心',
      'arch.c1Body': '通过 0600 权限的私有 Unix socket（位于 0700 目录中的 runtime/core.sock）通信。运行时无需 Python、Node.js、Homebrew 或外部代理。',
      'arch.c2Tag': '免端口 Helper',
      'arch.c2Title': '仅监听回环的 :80 转发',
      'arch.c2Body': '可选 SMAppService LaunchDaemon 仅绑定 127.0.0.1:80 与 [::1]:80 并只转发至 127.0.0.1:17890；未批准或端口被占用时自动退回 :17890。',
      'arch.c3Tag': '安全停止',
      'arch.c3Title': '一次性计划与拒绝策略',
      'arch.c3Body': '停止独立服务前可核对命令和 PID。匹配多个项目时会拒绝停止。发送 SIGTERM 后，只有进程树和监听端口均未改变，才能确认强制停止。',
      'arch.c4Tag': 'V1.0.6 性能优化',
      'arch.c4Title': '低开销后台扫描',
      'arch.c4Body': '停止对已分类活动监听端口周期性重复 HTTP 探测，对 HTTP 501 进行退避，批量检查进程并将后台刷新节奏降至 5 分钟。',
      'arch.boundTitle': 'v1.0 范围与刻意保持的边界',
      'arch.b1': '支持 macOS 14 Sonoma 及以上系统；公开 Release 构建仅面向 Apple Silicon（arm64）。',
      'arch.b2': '仅在 IPv4/IPv6 loopback 上运行，无账号系统、无遥测、无公网穿透。',
      'arch.b3': '不修改 /etc/hosts、不安装受信任本地根证书、不监听 443 HTTPS 端口。',
      'arch.b4': '默认使用非特权端口 :17890；启用免端口 *.localhost 需在系统设置中批准一次。',
      'inst.heading': '安装、构建与 v1.0.11 更新说明',
      'inst.sub': '可通过 Homebrew Cask 安装、直接下载已签名公证的 Apple Silicon DMG，或使用 Go 与 Xcode Command Line Tools 在本地构建完整应用包。',
      'inst.tablistAria': 'Port Tools 安装方式',
      'inst.tab1': 'Homebrew Cask',
      'inst.tab2': '直接下载 DMG (v1.0.11)',
      'inst.tab3': '从源码构建',
      'inst.tab4': 'v1.0.11 更新日志',
      'inst.barBrew': 'zsh · Homebrew Cask（Apple Silicon · macOS 14+）',
      'inst.barDmg': 'zsh · 已签名并公证的 v1.0.11 DMG（10.2 MiB）',
      'inst.barBuild': 'zsh · 本地构建与校验应用包',
      'inst.codeAriaBrew': 'Homebrew Cask 安装命令',
      'inst.codeAriaDmg': '直接下载 DMG 与 SHA-256 校验命令',
      'inst.codeAriaBuild': '从源码本地构建与校验命令',
      'inst.dlLink': '直接下载 DMG',
      'inst.cBrew1': '# 通过个人 Homebrew tap 安装',
      'inst.cBrew2': '# 后续升级（应用内已集成 Sparkle 更新）',
      'inst.cDmg1': '# 下载 DMG 并校验 SHA-256',
      'inst.cBuild1': '# 校验应用包与运行路径',
      'inst.relTitle': 'Port Tools 1.0.11（2026-12-20 发布）',
      'inst.rel1': '优化网页 <title> 提取逻辑，自动跳过内联 script、style、SVG、MathML、template、noscript 与注释区块，不再把脚本注释或图标里的 <title> 文本误识别为服务标题。',
      'inst.rel2': '停止当前用户的 launchd LaunchAgent 时默认通过 launchctl bootout 在当前登录会话中卸载，避免 KeepAlive 服务自动重启。',
      'inst.rel3': '系统级和全局 LaunchAgent 保持受保护，并可识别被其他守护进程立即重启的监听端口。',
      'inst.relDmg': '下载 v1.0.11 DMG',
      'inst.relAll': '查看全部版本',
      'inst.relFeed': 'Sparkle 更新源',
      'footer.brand': 'Port Tools v1.0.11 · MIT',
      'footer.note': ' — 仅在本机运行。无账号、无遥测、不改 /etc/hosts。',
      'footer.aria': '页脚导航',
      'footer.releases': '版本发布',
      'footer.updates': '更新源',
      'footer.issues': '反馈问题',
      'msg.themeDark': '已切换为深色外观',
      'msg.themeLight': '已切换为浅色外观',
      'msg.langSwitched': '已切换为简体中文',
      'msg.demoReset': '演示已重置',
      'msg.stopped': '{name} 已停止',
      'msg.restarted': '{name} 已重启',
      'msg.forceStopped': '{name} 已强制停止',
      'msg.forceReady': '{name} 现在可以强制停止',
      'msg.sigtermIgnored': '{name} 忽略了 SIGTERM，端口仍在监听',
      'msg.aliasUpdated': '{name} 路由已更新为 {url}',
      'msg.copiedVal': '已复制 {val}',
      'msg.inspecting': '正在查看 {name} 的归属证据',
      'msg.clipboardUnavailable': '剪贴板权限不可用',
      'msg.copyFallbackTitle': '无法自动写入剪贴板，请手动复制：',
      'msg.copyFallbackInputAria': '待手动复制的文本',
      'msg.close': '关闭'
    }
  };

  var INITIAL_SERVICES = [
    {
      id: 'phone3d',
      name: 'Phone 3D UI Studio',
      repo: 'Popcornnnnnnnn/phone-3d-ui-studio',
      branch: 'main',
      alias: 'phone-studio',
      port: 5173,
      pid: 48210,
      ancestry: '48210 (node) ← 48195 (zsh) ← 4102 (Ghostty)',
      cwd: '~/Workspace/phone-3d-ui-studio',
      manifest: 'package.json (Vite · Three.js)',
      bind: '127.0.0.1:5173 (loopback)',
      bindZh: '127.0.0.1:5173（本机回环）',
      probe: '200 OK · text/html · "Phone 3D UI Studio"',
      stopPolicy: 'owned',
      hasSupporting: false
    },
    {
      id: 'reply',
      name: 'Reply Copilot',
      repo: 'Popcornnnnnnnn/reply-copilot',
      branch: 'feature/quick-reply',
      alias: 'reply',
      port: 3000,
      pid: 49104,
      ancestry: '49104 (next-server) ← 49080 (pnpm) ← 4102 (Ghostty)',
      cwd: '~/Workspace/reply-copilot',
      manifest: 'package.json (Next.js)',
      bind: '127.0.0.1:3000 (loopback)',
      bindZh: '127.0.0.1:3000（本机回环）',
      probe: '200 OK · text/html · "Reply Copilot"',
      stopPolicy: 'owned',
      hasSupporting: true
    },
    {
      id: 'ops',
      name: 'Ops Dashboard',
      repo: 'Popcornnnnnnnn/ops-dashboard',
      branch: 'release/v2',
      alias: 'ops',
      port: 4178,
      pid: 51388,
      ancestry: '51388 (ops-web) ← 1 (launchd · unmanaged)',
      ancestryZh: '51388 (ops-web) ← 1 (launchd · 未受托管)',
      cwd: '~/Workspace/ops-dashboard/.worktrees/release-v2',
      manifest: 'go.mod + web/package.json',
      bind: '127.0.0.1:4178 (loopback)',
      bindZh: '127.0.0.1:4178（本机回环）',
      probe: '200 OK · text/html · "Ops Dashboard"',
      stopPolicy: 'ignores-sigterm',
      hasSupporting: false
    },
    {
      id: 'pgadmin',
      name: 'Postgres Admin',
      repo: 'compose/local-stack',
      branch: 'docker',
      alias: 'pg-admin',
      port: 8080,
      pid: 19240,
      ancestry: '19240 (com.docker.backend · published port)',
      ancestryZh: '19240 (com.docker.backend · 容器映射端口)',
      cwd: 'Docker container · dpage/pgadmin4',
      cwdZh: 'Docker 容器 · dpage/pgadmin4',
      manifest: 'docker-compose.yml',
      bind: '0.0.0.0:8080 (all interfaces / LAN)',
      bindZh: '0.0.0.0:8080（全部网卡 / 局域网）',
      probe: '200 OK · text/html · "pgAdmin 4"',
      stopPolicy: 'refused-docker',
      hasSupporting: false
    },
    {
      id: 'api',
      name: 'API Playground',
      repo: 'Popcornnnnnnnn/api-playground',
      branch: 'dev',
      alias: 'api-playground',
      port: 8000,
      pid: 53012,
      ancestry: '53012 (uvicorn) ← 52990 (uv) ← 4102 (Ghostty)',
      cwd: '~/Workspace/api-playground',
      manifest: 'pyproject.toml (FastAPI)',
      bind: '127.0.0.1:8000 (loopback)',
      bindZh: '127.0.0.1:8000（本机回环）',
      probe: '200 OK · text/html · "API Playground — Swagger UI"',
      stopPolicy: 'owned',
      hasSupporting: false
    }
  ];

  var state = {
    lang: document.documentElement.lang === 'zh-Hans' ? 'zh-Hans' : 'en',
    helperEnabled: true,
    query: '',
    expandedGroups: {},
    renameInInspector: false,
    selectedId: 'phone3d',
    inspectorMode: 'inspect',
    editingId: null,
    renameDraft: null,
    renameError: null,
    supportExpanded: false,
    forceSeconds: 0,
    forceTimer: null,
    stopAttemptSeq: 0,
    demoSessionSeq: 0,
    stopTargetId: null,
    stopOpenerSelector: null,
    copyFallbackText: null,
    copyFallbackOpener: null,
    services: cloneServices()
  };

  var copyResetTimers = typeof WeakMap === 'function' ? new WeakMap() : null;
  var copyFallbackBox;

  function cloneServices() {
    return INITIAL_SERVICES.map(function (s) {
      return {
        id: s.id,
        name: s.name,
        repo: s.repo,
        branch: s.branch,
        alias: s.alias,
        port: s.port,
        pid: s.pid,
        ancestry: s.ancestry,
        ancestryZh: s.ancestryZh || null,
        cwd: s.cwd,
        cwdZh: s.cwdZh || null,
        manifest: s.manifest,
        bind: s.bind,
        bindZh: s.bindZh || null,
        probe: s.probe,
        stopPolicy: s.stopPolicy,
        hasSupporting: s.hasSupporting,
        stopped: false,
        stopping: false,
        stopTimer: null,
        stopLog: []
      };
    });
  }

  function serviceField(svc, field) {
    if (state.lang === 'zh-Hans' && svc[field + 'Zh']) return svc[field + 'Zh'];
    return svc[field];
  }

  function t(key, vars) {
    var dict = I18N[state.lang] || I18N.en;
    var val = Object.prototype.hasOwnProperty.call(dict, key) ? dict[key] : (I18N.en[key] || key);
    if (vars) {
      Object.keys(vars).forEach(function (k) {
        val = val.replace(new RegExp('\\{' + k + '\\}', 'g'), String(vars[k]));
      });
    }
    return val;
  }

  function formatSummary(projects, apps) {
    if (state.lang === 'zh-Hans') {
      return projects + ' 个项目 · ' + apps + ' 个 Web 应用';
    }
    var pUnit = projects === 1 ? 'project' : 'projects';
    var aUnit = apps === 1 ? 'Web app' : 'Web apps';
    return projects + ' ' + pUnit + ' · ' + apps + ' ' + aUnit;
  }

  function routeUrl(svc) {
    return 'http://' + svc.alias + '.localhost' + (state.helperEnabled ? '' : ':17890');
  }

  function announce(msg) {
    var region = document.getElementById('live-status');
    if (!region) return;
    region.textContent = '';
    window.setTimeout(function () {
      region.textContent = msg;
    }, 20);
  }

  function restoreButtonLabel(btn, prev) {
    if (copyResetTimers && copyResetTimers.has(btn)) {
      window.clearTimeout(copyResetTimers.get(btn));
      copyResetTimers.delete(btn);
    }
    var timerId = window.setTimeout(function () {
      if (copyResetTimers) copyResetTimers.delete(btn);
      if (btn.getAttribute('data-i18n')) {
        btn.textContent = t(btn.getAttribute('data-i18n'));
      } else {
        btn.textContent = prev;
      }
    }, 1500);
    if (copyResetTimers) copyResetTimers.set(btn, timerId);
  }

  function isFocusableVisible(el) {
    if (!el || !el.isConnected || el.disabled || typeof el.focus !== 'function') return false;
    if (typeof el.closest === 'function' && el.closest('[hidden]')) return false;
    return true;
  }

  function describeCopyOpener(btn) {
    if (!btn) return null;
    var selector = null;
    var fallback = '#wb-search';
    var copyTarget = typeof btn.getAttribute === 'function' ? btn.getAttribute('data-copy-target') : null;
    if (copyTarget) {
      selector = '[data-copy-target="' + copyTarget + '"]';
      fallback = copyTarget === 'brew-hero-cmd'
        ? '#main-content'
        : '#install [role="tab"][aria-selected="true"]';
    } else if (typeof btn.closest === 'function') {
      var insRoot = btn.closest('#wb-inspector');
      var act = typeof btn.getAttribute === 'function' ? btn.getAttribute('data-action') : null;
      if (insRoot && act) {
        selector = '#wb-inspector[data-service="' + state.selectedId + '"] [data-action="' + act + '"]';
        fallback = '#wb-inspector-heading';
      } else {
        var rowCard = btn.closest('[data-svc-id]');
        if (rowCard && act) {
          var sid = rowCard.getAttribute('data-svc-id');
          if (sid) {
            selector = '[data-svc-id="' + sid + '"] [data-action="' + act + '"]';
            fallback = '#wb-search';
          }
        }
      }
    }
    return { el: btn, selector: selector, fallback: fallback };
  }

  function hideCopyFallback(restoreFocus) {
    var box = copyFallbackBox;
    var opener = state.copyFallbackOpener;
    state.copyFallbackText = null;
    state.copyFallbackOpener = null;
    if (box) {
      box.hidden = true;
      box.removeAttribute('aria-labelledby');
      box.replaceChildren();
      if (box.parentElement !== document.body) document.body.appendChild(box);
    }
    if (!restoreFocus) return;
    var target = null;
    if (opener) {
      if (isFocusableVisible(opener.el)) {
        target = opener.el;
      } else if (opener.selector) {
        var reQueried = document.querySelector(opener.selector);
        if (isFocusableVisible(reQueried)) target = reQueried;
      }
      if (!target && opener.fallback) {
        var fbEl = document.querySelector(opener.fallback);
        if (isFocusableVisible(fbEl)) target = fbEl;
      }
    }
    if (!target) {
      var searchFallback = document.getElementById('wb-search');
      if (isFocusableVisible(searchFallback)) target = searchFallback;
    }
    if (target) target.focus();
  }

  function showCopyFallback(text, openerBtn, preserveFocus) {
    var box = copyFallbackBox;
    if (!box) return;
    state.copyFallbackText = text;
    if (openerBtn !== undefined && openerBtn !== null) {
      state.copyFallbackOpener = describeCopyOpener(openerBtn);
    }
    if (!placeCopyFallback()) return;

    if (preserveFocus && !box.hidden) {
      var existingTitle = document.getElementById('copy-fallback-title');
      var existingInp = box.querySelector('.copy-fallback-input');
      var existingClose = box.querySelector('.copy-fallback-close');
      if (existingTitle && existingInp && existingClose) {
        existingTitle.textContent = t('msg.copyFallbackTitle');
        existingClose.textContent = t('msg.close');
        existingInp.setAttribute('aria-label', t('msg.copyFallbackInputAria'));
        if (existingInp.value !== text) existingInp.value = text;
        return;
      }
    }

    box.replaceChildren();

    var titleSpan = createEl('span', 'copy-fallback-title', t('msg.copyFallbackTitle'));
    titleSpan.id = 'copy-fallback-title';
    box.appendChild(titleSpan);

    var lines = String(text).split('\n').length;
    var inp = createEl(lines > 1 ? 'textarea' : 'input', 'copy-fallback-input');
    inp.readOnly = true;
    inp.value = text;
    if (lines > 1) inp.rows = Math.min(6, lines);
    inp.setAttribute('aria-label', t('msg.copyFallbackInputAria'));
    inp.addEventListener('focus', function () {
      inp.select();
    });
    box.appendChild(inp);

    var closeBtn = createEl('button', 'row-btn copy-fallback-close', t('msg.close'));
    closeBtn.type = 'button';
    closeBtn.addEventListener('click', function () {
      hideCopyFallback(true);
    });
    box.appendChild(closeBtn);

    box.setAttribute('aria-labelledby', 'copy-fallback-title');
    box.hidden = false;
    if (!preserveFocus) {
      inp.focus();
      inp.select();
    }
  }

  function placeCopyFallback() {
    var opener = state.copyFallbackOpener;
    var target = opener && (opener.el.isConnected ? opener.el : (opener.selector && document.querySelector(opener.selector)));
    if (!target) {
      hideCopyFallback(false);
      return false;
    }
    var block = target.closest('.evidence-row, .primary-inspector-actions, .svc-route-row');
    if (block) {
      if (block.nextElementSibling !== copyFallbackBox) block.after(copyFallbackBox);
    } else if (copyFallbackBox.parentElement !== document.body) {
      document.body.appendChild(copyFallbackBox);
    }
    return true;
  }

  function legacyExecCopy(text) {
    if (typeof document.execCommand !== 'function') return false;
    var prevFocus = document.activeElement;
    var ta = document.createElement('textarea');
    ta.value = text;
    ta.setAttribute('readonly', '');
    ta.setAttribute('aria-hidden', 'true');
    ta.tabIndex = -1;
    ta.className = 'copy-scratch';
    document.body.appendChild(ta);
    var ok = false;
    try {
      ta.focus({ preventScroll: true });
      ta.select();
      ok = document.execCommand('copy');
    } catch (e) {
      ok = false;
    } finally {
      document.body.removeChild(ta);
      if (prevFocus && prevFocus.isConnected && typeof prevFocus.focus === 'function') {
        prevFocus.focus({ preventScroll: true });
      }
    }
    return ok;
  }

  function copyText(text, btn, restoreText) {
    var prev = restoreText || btn.textContent;
    function onCopied() {
      hideCopyFallback(false);
      btn.textContent = t('common.copied');
      announce(t('msg.copiedVal', { val: text }));
      restoreButtonLabel(btn, prev);
    }
    function onFailed() {
      if (legacyExecCopy(text)) {
        onCopied();
        return;
      }
      btn.textContent = prev;
      announce(t('msg.clipboardUnavailable'));
      showCopyFallback(text, btn, false);
    }
    if (!navigator.clipboard || typeof navigator.clipboard.writeText !== 'function') {
      onFailed();
      return;
    }
    try {
      navigator.clipboard.writeText(text).then(onCopied).catch(onFailed);
    } catch (e) {
      onFailed();
    }
  }

  function clearForceTimer() {
    if (state.forceTimer) {
      window.clearInterval(state.forceTimer);
      state.forceTimer = null;
    }
  }

  function clearAllPendingStops() {
    state.demoSessionSeq += 1;
    state.services.forEach(function (svc) {
      if (svc.stopTimer) {
        window.clearTimeout(svc.stopTimer);
        svc.stopTimer = null;
      }
      svc.stopping = false;
      svc.stopLog = [];
    });
  }

  function cancelStopFlow() {
    clearForceTimer();
    state.stopAttemptSeq += 1;
    state.stopTargetId = null;
    state.forceSeconds = 0;
    state.inspectorMode = 'inspect';
  }

  function dismissStopReview() {
    if (state.inspectorMode === 'stopping') return;
    var restore = state.stopOpenerSelector;
    var svc = selectedService();
    var mode = state.inspectorMode;
    cancelStopFlow();
    renderWorkbench(restore || (svc ? '[data-svc-id="' + svc.id + '"] [data-action="select"]' : null));
    if (mode === 'confirm-stop' || mode === 'force-stop') {
      var message = t(mode === 'force-stop' ? 'msg.forceStopCanceled' : 'msg.safeStopCanceled');
      announce(message);
      var notice = createEl('p', 'inspector-notice', message);
      notice.setAttribute('aria-hidden', 'true');
      var row = document.activeElement.closest('.svc-card');
      var anchor = row ? row.querySelector('.svc-head') : document.querySelector('#wb-inspector .inspector-head');
      if (anchor) {
        anchor.after(notice);
        var bounds = notice.getBoundingClientRect();
        if (isStackedWorkbench() && (bounds.top < 80 || bounds.bottom > window.innerHeight)) {
          notice.scrollIntoView({ behavior: 'instant', block: 'center' });
        }
      }
      window.setTimeout(function () { notice.remove(); }, 3500);
    }
  }

  function focusSelector(selector, opts) {
    var el = selector ? document.querySelector(selector) : null;
    if (el && typeof el.focus === 'function') {
      if (opts) el.focus(opts);
      else el.focus();
    }
  }

  function initThemeToggle() {
    var btn = document.getElementById('theme-toggle');
    var meta = document.querySelector('meta[name="color-scheme"]');
    if (!btn) return;
    var mq = window.matchMedia('(prefers-color-scheme: dark)');

    function currentTheme() {
      var explicit = document.documentElement.dataset.theme;
      if (explicit === 'light' || explicit === 'dark') return explicit;
      return mq.matches ? 'dark' : 'light';
    }

    btn.addEventListener('click', function () {
      var sys = mq.matches ? 'dark' : 'light';
      var next = currentTheme() === 'dark' ? 'light' : 'dark';
      try {
        if (next !== sys) {
          localStorage.setItem('port-tools.theme', next);
          document.documentElement.dataset.theme = next;
          if (meta) meta.content = next;
        } else {
          localStorage.removeItem('port-tools.theme');
          delete document.documentElement.dataset.theme;
          if (meta) meta.content = 'light dark';
        }
      } catch (e) {
        document.documentElement.dataset.theme = next;
        if (meta) meta.content = next;
      }
      announce(t(next === 'dark' ? 'msg.themeDark' : 'msg.themeLight'));
    });
  }

  function applyLanguage(lang) {
    state.lang = lang === 'zh-Hans' ? 'zh-Hans' : 'en';
    document.documentElement.lang = state.lang;
    document.title = t('meta.title');

    document.querySelectorAll('[data-i18n]').forEach(function (el) {
      var key = el.getAttribute('data-i18n');
      if (key) el.textContent = t(key);
    });
    document.querySelectorAll('[data-i18n-aria]').forEach(function (el) {
      var key = el.getAttribute('data-i18n-aria');
      if (key) el.setAttribute('aria-label', t(key));
    });
    document.querySelectorAll('[data-i18n-alt]').forEach(function (el) {
      var key = el.getAttribute('data-i18n-alt');
      if (key) el.setAttribute('alt', t(key));
    });
    document.querySelectorAll('[data-col-key]').forEach(function (el) {
      var key = el.getAttribute('data-col-key');
      if (key) el.setAttribute('data-col-label', t(key));
    });

    var searchInput = document.getElementById('wb-search');
    if (searchInput) searchInput.placeholder = t('wb.searchPlaceholder');

    var inspectorEl = document.getElementById('wb-inspector');
    var focusInInspector = Boolean(inspectorEl && document.activeElement && inspectorEl.contains(document.activeElement));

    syncHelperControls();
    renderWorkbench();
    if (focusInInspector) {
      focusSelector(state.inspectorMode !== 'inspect' ? '#wb-sheet-title' : '#wb-inspector-heading', { preventScroll: true });
    }
    if (state.copyFallbackText !== null) {
      showCopyFallback(state.copyFallbackText, null, true);
    }
  }

  function initLanguageToggle() {
    var btn = document.getElementById('lang-toggle');
    applyLanguage(state.lang);
    if (!btn) return;
    btn.addEventListener('click', function () {
      var next = state.lang === 'zh-Hans' ? 'en' : 'zh-Hans';
      try {
        localStorage.setItem('port-tools.lang', next);
      } catch (e) {}
      applyLanguage(next);
      announce(t('msg.langSwitched'));
    });
  }

  function initHeroStage() {
    var frame = document.getElementById('hero-shot-frame');
    var btns = Array.prototype.slice.call(document.querySelectorAll('[data-shot-btn]'));
    if (!frame || !btns.length) return;
    var lightFig = frame.querySelector('.shot-light');
    var darkFig = frame.querySelector('.shot-dark');

    function setMode(mode) {
      frame.setAttribute('data-shot-mode', mode);
      frame.classList.toggle('is-compare', mode === 'compare');
      if (mode === 'light') {
        lightFig.hidden = false;
        darkFig.hidden = true;
      } else if (mode === 'dark') {
        lightFig.hidden = true;
        darkFig.hidden = false;
      } else {
        lightFig.hidden = false;
        darkFig.hidden = false;
      }
      btns.forEach(function (b) {
        b.setAttribute('aria-pressed', b.getAttribute('data-shot-btn') === mode ? 'true' : 'false');
      });
    }

    btns.forEach(function (btn) {
      btn.addEventListener('click', function () {
        setMode(btn.getAttribute('data-shot-btn') || 'auto');
      });
    });
    setMode('auto');
  }

  function initTabs() {
    document.querySelectorAll('[data-tabs-widget]').forEach(function (widget) {
      var tabs = Array.prototype.slice.call(widget.querySelectorAll('[role="tab"]'));
      var panels = Array.prototype.slice.call(widget.querySelectorAll('[role="tabpanel"]'));

      function selectTab(targetTab, focusTab) {
        if (!targetTab) return;
        tabs.forEach(function (tab) {
          var isSel = tab === targetTab;
          tab.setAttribute('aria-selected', isSel ? 'true' : 'false');
          tab.tabIndex = isSel ? 0 : -1;
        });
        panels.forEach(function (panel) {
          var match = panel.getAttribute('aria-labelledby') === targetTab.id;
          if (match) {
            panel.removeAttribute('hidden');
            if (panel.id === 'inst-panel-notes') {
              panel.tabIndex = 0;
            } else {
              panel.removeAttribute('tabindex');
            }
          } else {
            panel.setAttribute('hidden', 'until-found');
            panel.removeAttribute('tabindex');
          }
        });
        if (focusTab) targetTab.focus();
      }

      tabs.forEach(function (tab, idx) {
        tab.addEventListener('click', function () {
          selectTab(tab, false);
        });
        tab.addEventListener('keydown', function (ev) {
          var nextIdx = -1;
          if (ev.key === 'ArrowRight') nextIdx = (idx + 1) % tabs.length;
          else if (ev.key === 'ArrowLeft') nextIdx = (idx - 1 + tabs.length) % tabs.length;
          else if (ev.key === 'Home') nextIdx = 0;
          else if (ev.key === 'End') nextIdx = tabs.length - 1;
          if (nextIdx >= 0) {
            ev.preventDefault();
            selectTab(tabs[nextIdx], true);
          }
        });
      });

      panels.forEach(function (panel) {
        panel.addEventListener('beforematch', function () {
          var owner = tabs.find(function (tab) {
            return tab.id === panel.getAttribute('aria-labelledby');
          });
          if (owner) selectTab(owner, false);
        });
      });
    });
  }

  function extractCommandText(el) {
    var clone = el.cloneNode(true);
    clone.querySelectorAll('.code-comment').forEach(function (node) {
      node.remove();
    });
    return (clone.textContent || '')
      .split('\n')
      .map(function (line) { return line.replace(/\s+$/, ''); })
      .filter(function (line, idx, arr) {
        if (line.trim() !== '') return true;
        return idx > 0 && idx < arr.length - 1 && arr[idx - 1].trim() !== '';
      })
      .join('\n')
      .trim();
  }

  function initStaticCopyButtons() {
    document.querySelectorAll('[data-copy-target]').forEach(function (btn) {
      btn.addEventListener('click', function () {
        var id = btn.getAttribute('data-copy-target');
        var el = id ? document.getElementById(id) : null;
        if (!el) return;
        copyText(extractCommandText(el), btn);
      });
    });
  }

  function syncHelperControls() {
    var statusEl = document.getElementById('wb-helper-status');
    var toggleEl = document.getElementById('wb-helper-toggle');
    if (statusEl) statusEl.textContent = t(state.helperEnabled ? 'wb.helperOn' : 'wb.helperOff');
    if (toggleEl) {
      toggleEl.setAttribute('aria-checked', String(state.helperEnabled));
      toggleEl.setAttribute('aria-label', t('wb.helperToggle'));
      toggleEl.title = t('wb.helperToggle');
      toggleEl.textContent = t(state.helperEnabled ? 'wb.helperBtnOn' : 'wb.helperBtnOff');
    }
  }

  function createEl(tag, className, text) {
    var el = document.createElement(tag);
    if (className) el.className = className;
    if (text !== undefined) el.textContent = text;
    return el;
  }

  function searchNeedle() {
    return state.query.trim().toLowerCase();
  }

  function filteredServices() {
    var q = searchNeedle();
    if (!q) return state.services;
    return state.services.filter(function (s) {
      var hay = [s.name, s.repo, s.branch, s.alias, String(s.port), s.manifest].join(' ').toLowerCase();
      return hay.indexOf(q) !== -1;
    });
  }

  var secondaryGroups = {
    'wb-toggle-web-other': 'wb-other-web-list',
    'wb-toggle-listeners': 'wb-other-listeners-list'
  };

  function selectedSecondary() {
    var button = document.querySelector('[data-secondary="' + state.selectedId + '"]');
    if (!button) return null;
    var english = I18N.en[button.querySelector('[data-i18n]').dataset.i18n];
    return (button.textContent + ' ' + english).toLowerCase().includes(searchNeedle()) ? button : null;
  }

  function renderSecondaryGroups() {
    var needle = searchNeedle();
    return Object.keys(secondaryGroups).map(function (id) {
      var button = document.getElementById(id);
      var list = document.getElementById(secondaryGroups[id]);
      var count = 0;
      Array.prototype.forEach.call(list.children, function (item) {
        var label = item.querySelector('[data-i18n]');
        var english = I18N.en[label.dataset.i18n] || '';
        item.hidden = Boolean(needle && !(item.textContent + ' ' + english).toLowerCase().includes(needle));
        var row = item.firstElementChild;
        if (row.dataset.secondary === state.selectedId) row.setAttribute('aria-current', 'true');
        else row.removeAttribute('aria-current');
        if (!item.hidden) count += 1;
      });
      var expanded = needle ? count > 0 : Boolean(state.expandedGroups[id]);
      button.hidden = Boolean(needle && !count);
      button.querySelector('.count-badge').textContent = count;
      button.setAttribute('aria-expanded', String(expanded));
      list.hidden = !expanded;
      return count;
    });
  }

  function clearSearch() {
    state.query = '';
    document.getElementById('wb-search').value = '';
    reconcileVisibleSelection();
    renderWorkbench('#wb-search');
  }

  function selectedService() {
    var found = state.services.find(function (s) { return s.id === state.selectedId; });
    return found || state.services[0];
  }

  function reconcileVisibleSelection() {
    var vis = filteredServices();
    var prevSelected = state.selectedId;
    if (vis.length && !selectedSecondary() && !vis.some(function (s) { return s.id === state.selectedId; })) {
      state.selectedId = vis[0].id;
    }
    if (state.inspectorMode !== 'inspect' && (!vis.length || !vis.some(function (s) { return s.id === state.stopTargetId; }) || state.stopTargetId !== state.selectedId || prevSelected !== state.selectedId)) {
      cancelStopFlow();
    }
    if (state.editingId && !vis.some(function (s) { return s.id === state.editingId; })) {
      state.editingId = null;
      state.renameDraft = null;
      state.renameError = null;
    }
    return vis;
  }

  function isStackedWorkbench() {
    var shell = document.querySelector('.wb-shell');
    return !shell || shell.clientWidth < 860;
  }

  function revealInspectorOnStacked(focusId) {
    if (!isStackedWorkbench()) return false;
    var card = document.getElementById('wb-inspector');
    if (card && typeof card.scrollIntoView === 'function') {
      card.scrollIntoView({ behavior: 'instant', block: 'start' });
    }
    focusSelector(focusId || '#wb-inspector-heading', { preventScroll: true });
    return true;
  }

  function initMobileNavMenu() {
    var menu = document.getElementById('mobile-nav');
    if (!menu) return;
    menu.querySelectorAll('a').forEach(function (link) {
      link.addEventListener('click', function () {
        menu.open = false;
      });
    });
    document.addEventListener('click', function (ev) {
      if (menu.open && !menu.contains(ev.target)) {
        menu.open = false;
      }
    });
    document.addEventListener('keydown', function (ev) {
      if (ev.key === 'Escape' && menu.open) {
        ev.preventDefault();
        ev.stopPropagation();
        menu.open = false;
        var summary = menu.querySelector('summary');
        if (summary && typeof summary.focus === 'function') summary.focus();
      }
    });
    menu.addEventListener('focusout', function (ev) {
      if (!menu.open) return;
      if (ev.relatedTarget && !menu.contains(ev.relatedTarget)) {
        menu.open = false;
      }
    });
  }

  function startStopFlow(svc, openerSelector) {
    cancelStopFlow();
    state.selectedId = svc.id;
    state.editingId = null;
    state.renameDraft = null;
    state.renameError = null;
    if (svc.stopping) {
      state.stopTargetId = svc.id;
      state.stopOpenerSelector = openerSelector || ('[data-svc-id="' + svc.id + '"] [data-action="select"]');
      state.inspectorMode = 'stopping';
      var stackedBusy = isStackedWorkbench();
      renderWorkbench();
      focusSelector('#wb-inspector #wb-sheet-title', { preventScroll: stackedBusy });
      return;
    }
    if (svc.stopped) {
      svc.stopped = false;
      svc.stopLog = [];
      state.stopOpenerSelector = null;
      announce(t('msg.restarted', { name: svc.name }));
      renderWorkbench(openerSelector || '[data-svc-id="' + svc.id + '"] [data-action="stop"]');
      return;
    }
    svc.stopLog = [];
    state.stopTargetId = svc.id;
    state.stopOpenerSelector = openerSelector || ('[data-svc-id="' + svc.id + '"] [data-action="stop"]');
    state.inspectorMode = svc.stopPolicy === 'refused-docker' ? 'refused' : 'confirm-stop';
    renderWorkbench();
    if (!revealInspectorOnStacked('#wb-sheet-title')) {
      focusSelector('#wb-sheet-title');
    }
  }

  function updateForceCountdownButton() {
    var forceBtn = document.getElementById('wb-force-btn');
    if (!forceBtn) return;
    if (state.forceSeconds > 0) {
      forceBtn.textContent = t('ins.forceCountdown', { n: state.forceSeconds });
      forceBtn.disabled = true;
    } else {
      forceBtn.textContent = t('ins.forceNow');
      forceBtn.disabled = false;
    }
  }

  function executeSigtermStop(svc) {
    if (!svc || svc.id !== state.stopTargetId || svc.stopPolicy === 'refused-docker' || svc.stopped || svc.stopping) {
      return;
    }
    clearForceTimer();
    var sessionSeq = state.demoSessionSeq;
    var targetId = svc.id;
    svc.stopping = true;
    state.inspectorMode = 'stopping';
    svc.stopLog = [
      { key: 'ins.stopLog1', vars: { pid: svc.pid, port: svc.port } },
      { key: 'ins.stopLog2', vars: { pid: svc.pid, port: svc.port } }
    ];
    renderWorkbench();
    focusSelector('#wb-sheet-title', { preventScroll: true });

    svc.stopTimer = window.setTimeout(function () {
      svc.stopTimer = null;
      if (sessionSeq !== state.demoSessionSeq || !svc.stopping || svc.stopped || svc.stopPolicy === 'refused-docker') {
        svc.stopping = false;
        return;
      }
      svc.stopping = false;
      var vis = filteredServices();
      var isViewing = state.selectedId === targetId && vis.some(function (item) { return item.id === targetId; });

      if (svc.stopPolicy === 'ignores-sigterm') {
        svc.stopLog = svc.stopLog.concat([{ key: 'ins.stopLogFail', vars: { pid: svc.pid, port: svc.port } }]);
        if (isViewing) {
          state.stopAttemptSeq += 1;
          var attempt = state.stopAttemptSeq;
          state.stopTargetId = targetId;
          state.inspectorMode = 'force-stop';
          state.forceSeconds = 3;
          renderWorkbench();
          focusSelector('#wb-sheet-title', { preventScroll: true });
          state.forceTimer = window.setInterval(function () {
            if (attempt !== state.stopAttemptSeq || state.stopTargetId !== targetId || state.inspectorMode !== 'force-stop') {
              clearForceTimer();
              return;
            }
            state.forceSeconds -= 1;
            if (state.forceSeconds <= 0) {
              state.forceSeconds = 0;
              clearForceTimer();
              updateForceCountdownButton();
              announce(t('msg.forceReady', { name: svc.name }));
            } else {
              updateForceCountdownButton();
            }
          }, 1000);
        } else {
          announce(t('msg.sigtermIgnored', { name: svc.name }));
          renderWorkbench(null, targetId);
        }
      } else {
        svc.stopped = true;
        svc.stopLog = svc.stopLog.concat([{ key: 'ins.stopLog3', vars: { pid: svc.pid, port: svc.port } }]);
        announce(t('msg.stopped', { name: svc.name }));
        if (isViewing && state.stopTargetId === targetId) {
          cancelStopFlow();
          state.stopOpenerSelector = null;
          renderWorkbench('#wb-inspector-heading');
        } else {
          renderWorkbench(null, targetId);
        }
      }
    }, 350);
  }

  function executeForceKill(svc) {
    if (!svc || state.inspectorMode !== 'force-stop' || state.forceSeconds > 0 || svc.id !== state.stopTargetId || svc.stopPolicy === 'refused-docker' || svc.stopped) {
      return;
    }
    svc.stopped = true;
    svc.stopLog = [{ key: 'ins.forceDone', vars: { pid: svc.pid, port: svc.port } }];
    cancelStopFlow();
    state.stopOpenerSelector = null;
    announce(t('msg.forceStopped', { name: svc.name }));
    renderWorkbench('#wb-inspector-heading');
  }

  function renderServiceList(updatedId) {
    var listEl = document.getElementById('wb-list');
    var emptyEl = document.getElementById('wb-empty');
    var summaryEl = document.getElementById('wb-summary');
    if (!listEl) return;
    var oldRow = updatedId && listEl.querySelector('[data-svc-id="' + updatedId + '"]');
    var active = document.activeElement;
    var activeAction = oldRow && oldRow.contains(active) && active.dataset.action;
    if (!updatedId) listEl.replaceChildren();

    var visible = filteredServices();
    var activeCount = visible.filter(function (s) { return !s.stopped; }).length;
    var needle = searchNeedle();
    if (!updatedId) {
      var secondaryCounts = renderSecondaryGroups();
      listEl.hidden = !visible.length;
      emptyEl.hidden = Boolean(visible.length || secondaryCounts.some(Boolean));
      if (needle) summaryEl.textContent = t('wb.searchCount', { projects: visible.length, web: secondaryCounts[0], listeners: secondaryCounts[1] });
    }
    if (!needle) summaryEl.textContent = formatSummary(visible.length, activeCount);

    visible.forEach(function (svc) {
      if (updatedId && (!oldRow || svc.id !== updatedId)) return;
      var isSelected = svc.id === state.selectedId;
      var card = createEl('div', 'svc-card' + (isSelected ? ' is-selected' : '') + (svc.stopped ? ' is-stopped' : ''));
      card.setAttribute('role', 'listitem');
      card.setAttribute('data-svc-id', svc.id);

      var head = createEl('div', 'svc-head');
      var titleGroup = createEl('div', 'svc-title-group');
      var namePair = createEl('span', 'svc-name-pair');

      var nameBtn = createEl('button', 'svc-name-btn', svc.name);
      nameBtn.type = 'button';
      nameBtn.setAttribute('data-action', 'select');
      nameBtn.setAttribute('aria-controls', 'wb-inspector');
      if (isSelected) nameBtn.setAttribute('aria-current', 'true');
      nameBtn.addEventListener('click', function () {
        if (!isSelected) cancelStopFlow();
        state.selectedId = svc.id;
        announce(t('msg.inspecting', { name: svc.name }));
        renderWorkbench('[data-svc-id="' + svc.id + '"] [data-action="select"]');
        revealInspectorOnStacked(state.inspectorMode === 'inspect' ? null : '#wb-sheet-title');
      });
      namePair.appendChild(nameBtn);

      if (svc.stopPolicy !== 'refused-docker') {
        var shield = createEl('span', 'shield-dot' + (svc.stopped ? ' is-stopped' : ''), svc.stopped ? '–' : '✓');
        shield.setAttribute('aria-hidden', 'true');
        namePair.appendChild(shield);
        if (svc.stopped) namePair.appendChild(createEl('span', 'visually-hidden', t('wb.shieldStoppedSr')));
      }
      titleGroup.appendChild(namePair);
      if (svc.stopPolicy === 'refused-docker') {
        titleGroup.appendChild(createEl('span', 'status-pill is-warn svc-protection', t('wb.protectedDocker')));
      } else if (svc.stopPolicy === 'ignores-sigterm' && !svc.stopped) {
        titleGroup.appendChild(createEl('span', 'svc-scenario', t('wb.forceDemo')));
      }

      if (svc.hasSupporting && !svc.stopped) {
        var supBtn = createEl('button', 'support-pill', t('wb.supportToggle'));
        supBtn.type = 'button';
        supBtn.setAttribute('data-action', 'support');
        supBtn.setAttribute('aria-label', t('wb.supportAria', { name: svc.name }));
        supBtn.setAttribute('aria-controls', 'wb-support-' + svc.id);
        supBtn.setAttribute('aria-expanded', state.supportExpanded ? 'true' : 'false');
        supBtn.addEventListener('click', function () {
          state.supportExpanded = !state.supportExpanded;
          renderWorkbench('[data-svc-id="' + svc.id + '"] [data-action="support"]', svc.id);
        });
        titleGroup.appendChild(supBtn);
      }

      head.appendChild(titleGroup);

      var actions = createEl('div', 'svc-actions');
      var inspectBtn = createEl('button', isSelected ? 'selected-tag' : 'row-btn', t(isSelected ? 'wb.selected' : 'wb.inspect'));
      inspectBtn.type = 'button';
      inspectBtn.setAttribute('data-action', 'inspect');
      inspectBtn.setAttribute('aria-controls', 'wb-inspector');
      inspectBtn.setAttribute('aria-label', t(isSelected ? 'wb.selectedAria' : 'wb.inspectAria', { name: svc.name }));
      if (isSelected) {
        var arrow = createEl('span', 'inspect-arrow', '↓');
        arrow.setAttribute('aria-hidden', 'true');
        inspectBtn.appendChild(arrow);
      }
      inspectBtn.addEventListener('click', function () {
        if (!isSelected) cancelStopFlow();
        state.selectedId = svc.id;
        announce(t('msg.inspecting', { name: svc.name }));
        renderWorkbench();
        var destination = state.inspectorMode === 'inspect' ? '#wb-inspector-heading' : '#wb-sheet-title';
        if (!revealInspectorOnStacked(destination)) focusSelector(destination);
      });
      actions.appendChild(inspectBtn);

      var stopAction = svc.stopped ? 'wb.restart' : (svc.stopPolicy === 'refused-docker' ? 'wb.stopPolicy' : 'wb.stop');
      var stopBtn = createEl('button', 'row-btn', t(stopAction));
      stopBtn.type = 'button';
      stopBtn.setAttribute('data-action', 'stop');
      stopBtn.setAttribute('aria-label', t(stopAction + 'Aria', { name: svc.name }));
      stopBtn.disabled = Boolean(svc.stopping);
      stopBtn.addEventListener('click', function () {
        startStopFlow(svc, '[data-svc-id="' + svc.id + '"] [data-action="stop"]');
      });
      actions.appendChild(stopBtn);
      head.appendChild(actions);
      card.appendChild(head);

      var gitLine = createEl('div', 'svc-git');
      gitLine.appendChild(createEl('span', 'svc-git-repo', '⑂ ' + svc.branch + ' · ' + svc.repo));
      var gitSep = createEl('span', 'svc-git-sep', '·');
      gitSep.setAttribute('aria-hidden', 'true');
      gitLine.appendChild(gitSep);
      gitLine.appendChild(createEl('span', 'svc-git-port', ':' + svc.port));
      card.appendChild(gitLine);

      if (svc.stopped) {
        card.appendChild(createEl('div', 'svc-route-row', t('wb.stoppedLabel')));
      } else {
        var routeRow = createEl('div', 'svc-route-row');
        var urlText = routeUrl(svc);
        var routeSpan = createEl('span', 'svc-route', urlText);
        routeRow.appendChild(routeSpan);

        var routeActions = createEl('div', 'svc-route-actions');
        var copyBtn = createEl('button', 'row-btn', t('common.copy'));
        copyBtn.type = 'button';
        copyBtn.setAttribute('data-action', 'copy');
        copyBtn.setAttribute('aria-label', t('wb.copyRouteAria', { name: svc.name }));
        copyBtn.addEventListener('click', function () {
          copyText(urlText, copyBtn, t('common.copy'));
        });
        routeActions.appendChild(copyBtn);

        routeActions.appendChild(aliasButton(svc, false));
        routeRow.appendChild(routeActions);
        card.appendChild(routeRow);

        if (state.editingId === svc.id && !state.renameInInspector) {
          card.appendChild(aliasEditor(svc, false));
        }

        if (svc.hasSupporting && state.supportExpanded) {
          var drawer = createEl('div', 'support-drawer', t('wb.supportDetail'));
          drawer.id = 'wb-support-' + svc.id;
          card.appendChild(drawer);
        }
      }

      if (oldRow) {
        oldRow.replaceWith(card);
        if (activeAction) {
          var replacement = card.querySelector('[data-action="' + activeAction + '"]');
          (isFocusableVisible(replacement) ? replacement : nameBtn).focus({ preventScroll: true });
        }
      } else {
        listEl.appendChild(card);
      }
    });
  }

  function aliasButton(svc, inInspector) {
    var editing = state.editingId === svc.id && state.renameInInspector === inInspector;
    var opener = inInspector ? '#wb-inspector' : '[data-svc-id="' + svc.id + '"]';
    var button = createEl('button', inInspector ? 'action-btn' : 'row-btn', t('wb.rename'));
    button.type = 'button';
    button.dataset.action = 'rename';
    button.setAttribute('aria-label', t('wb.renameAria', { name: svc.name }));
    button.setAttribute('aria-expanded', String(editing));
    if (editing) button.setAttribute('aria-controls', 'wb-edit-' + svc.id);
    button.addEventListener('click', function () {
      state.editingId = editing ? null : svc.id;
      state.renameInInspector = inInspector;
      state.renameDraft = editing ? null : svc.alias;
      state.renameError = null;
      renderWorkbench(opener + (editing ? ' [data-action="rename"]' : ' .inline-edit-input'));
    });
    return button;
  }

  function aliasEditor(svc, inInspector) {
    var opener = inInspector ? '#wb-inspector' : '[data-svc-id="' + svc.id + '"]';
    var renameSelector = opener + ' [data-action="rename"]';
    var inputSelector = opener + ' .inline-edit-input';
    var editor = createEl('div', 'alias-editor');
    var form = createEl('form', 'inline-edit-row');
    form.id = 'wb-edit-' + svc.id;
    var preview = createEl('code', 'alias-preview');
    preview.id = 'wb-alias-preview-' + svc.id;
    var input = createEl('input', 'inline-edit-input');
    input.type = 'text';
    input.value = state.renameDraft;
    input.setAttribute('aria-label', t('wb.aliasInputAria', { name: svc.name }));
    function aliasError(nextAlias) {
      if (!/^[a-z0-9](?:[a-z0-9-]{0,37}[a-z0-9])?$/.test(nextAlias)) return 'wb.aliasError';
      if (state.services.some(function (other) { return other.id !== svc.id && other.alias === nextAlias; })) return 'wb.aliasDup';
      return null;
    }
    function updatePreview() {
      var nextAlias = input.value.trim().toLowerCase();
      preview.hidden = Boolean(aliasError(nextAlias));
      preview.textContent = preview.hidden ? '' : routeUrl({ alias: nextAlias });
      if (preview.hidden) input.removeAttribute('aria-describedby');
      else input.setAttribute('aria-describedby', preview.id);
    }
    updatePreview();
    input.addEventListener('input', function () {
      state.renameDraft = input.value;
      if (state.renameError) {
        state.renameError = null;
        input.removeAttribute('aria-invalid');
        editor.querySelector('.inline-error').remove();
      }
      updatePreview();
    });

    function closeEditor() {
      state.editingId = null;
      state.renameDraft = null;
      state.renameError = null;
    }

    function cancel() {
      closeEditor();
      renderWorkbench(renameSelector);
    }

    form.addEventListener('keydown', function (ev) {
      if (ev.key !== 'Escape') return;
      ev.preventDefault();
      ev.stopPropagation();
      cancel();
    });

    form.appendChild(input);
    var save = createEl('button', 'row-btn', t('wb.save'));
    save.type = 'submit';
    form.appendChild(save);
    var back = createEl('button', 'row-btn', t('wb.cancel'));
    back.type = 'button';
    back.addEventListener('click', cancel);
    form.appendChild(back);
    editor.appendChild(form);
    editor.appendChild(preview);

    if (state.renameError) {
      input.setAttribute('aria-invalid', 'true');
      input.setAttribute('aria-describedby', 'wb-rename-err');
      var error = createEl('div', 'inline-error', t(state.renameError));
      error.id = 'wb-rename-err';
      error.setAttribute('role', 'alert');
      editor.appendChild(error);
    }

    form.addEventListener('submit', function (ev) {
      ev.preventDefault();
      var nextAlias = input.value.trim().toLowerCase();
      state.renameDraft = input.value;
      state.renameError = aliasError(nextAlias);
      if (state.renameError) {
        renderWorkbench(inputSelector);
        var rejectedEditor = document.getElementById('wb-rename-err').parentElement;
        var bounds = rejectedEditor.getBoundingClientRect();
        var topInset = parseFloat(getComputedStyle(document.documentElement).scrollPaddingTop);
        if (bounds.top < topInset || bounds.bottom > window.innerHeight) {
          rejectedEditor.scrollIntoView({ behavior: 'instant', block: 'center' });
        }
        return;
      }
      svc.alias = nextAlias;
      closeEditor();
      var visible = reconcileVisibleSelection();
      var stillVisible = visible.some(function (item) { return item.id === svc.id; });
      announce(t('msg.aliasUpdated', { name: svc.name, url: routeUrl(svc) }));
      renderWorkbench(stillVisible ? renameSelector : '#wb-search');
    });
    return editor;
  }

  function addEvidenceRow(grid, label, value, mono) {
    var row = createEl('div', 'evidence-row');
    row.appendChild(createEl('span', 'evidence-label', label));
    row.appendChild(createEl('span', 'evidence-val' + (mono ? ' mono' : ''), value));
    grid.appendChild(row);
    return row;
  }

  function inspectorBackButton(targetSelector, groupButton) {
    var button = createEl('button', 'row-btn back-to-list-btn');
    button.type = 'button';
    var arrow = createEl('span', 'back-arrow', '↑');
    arrow.setAttribute('aria-hidden', 'true');
    button.append(arrow, createEl('span', '', t('ins.backToList')));
    button.addEventListener('click', function () {
      if (groupButton && groupButton.getAttribute('aria-expanded') === 'false') groupButton.click();
      var target = document.querySelector(targetSelector);
      if (!target) return;
      target.focus({ preventScroll: true });
      if (typeof target.scrollIntoView === 'function') {
        var reduced = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
        target.scrollIntoView({ behavior: reduced ? 'instant' : 'smooth', block: 'center' });
      }
    });
    return button;
  }

  function renderSecondaryInspector(root, row) {
    var group = row.closest('ul');
    var groupButton = document.querySelector('button[aria-controls="' + group.id + '"]');
    var head = createEl('div', 'inspector-head');
    var title = createEl('div');
    title.appendChild(createEl('div', 'inspector-kicker', groupButton.querySelector('[data-i18n]').textContent));
    var heading = createEl('h3', '', row.querySelector('[data-i18n]').textContent);
    heading.id = 'wb-inspector-heading';
    heading.tabIndex = -1;
    title.append(heading, createEl('p', 'inspector-address', row.querySelector('code').textContent));
    head.appendChild(title);
    root.append(inspectorBackButton('[data-secondary="' + row.dataset.secondary + '"]', groupButton), head,
      createEl('p', 'secondary-inspector-reason', t(row.dataset.reason)));
  }

  function renderInspector() {
    var root = document.getElementById('wb-inspector');
    if (!root) return;
    root.replaceChildren();
    delete root.dataset.service;

    var secondary = selectedSecondary();
    if (secondary) {
      renderSecondaryInspector(root, secondary);
      return;
    }

    var visible = filteredServices();
    if (!visible.length) {
      var secondaryOnly = document.getElementById('wb-empty').hidden;
      var emptyHead = createEl('div', 'inspector-head');
      var emptyBox = createEl('div');
      emptyBox.appendChild(createEl('div', 'inspector-kicker', t('ins.kicker')));
      var emptyH3 = createEl('h3', '', t(secondaryOnly ? 'ins.secondaryTitle' : 'ins.emptyTitle'));
      emptyH3.id = 'wb-inspector-heading';
      emptyH3.tabIndex = -1;
      emptyBox.appendChild(emptyH3);
      emptyHead.appendChild(emptyBox);
      root.appendChild(emptyHead);

      var emptySheet = createEl('div', 'stop-sheet');
      emptySheet.setAttribute('role', 'group');
      emptySheet.setAttribute('aria-labelledby', 'wb-inspector-heading');
      emptySheet.appendChild(createEl('p', '', t(secondaryOnly ? 'ins.secondaryBody' : 'ins.emptyBody')));
      root.appendChild(emptySheet);
      return;
    }

    var svc = selectedService();
    root.dataset.service = svc.id;
    root.appendChild(inspectorBackButton('[data-svc-id="' + svc.id + '"] [data-action="select"]'));
    if (svc.stopping) {
      state.stopTargetId = svc.id;
      state.inspectorMode = 'stopping';
    } else if (state.inspectorMode !== 'inspect' && state.stopTargetId !== svc.id) {
      cancelStopFlow();
    }

    var head = createEl('div', 'inspector-head');
    var titleBox = createEl('div');

    var kickerKey = 'ins.kicker';
    if (state.inspectorMode === 'confirm-stop' || state.inspectorMode === 'stopping') kickerKey = 'ins.kickerStop';
    else if (state.inspectorMode === 'force-stop') kickerKey = 'ins.kickerForce';
    else if (state.inspectorMode === 'refused') kickerKey = 'ins.kickerRefused';

    titleBox.appendChild(createEl('div', 'inspector-kicker', t(kickerKey)));
    var headingEl = createEl('h3', '', svc.name);
    headingEl.id = 'wb-inspector-heading';
    headingEl.tabIndex = -1;
    titleBox.appendChild(headingEl);
    if (state.inspectorMode === 'inspect' && !svc.stopped) {
      titleBox.appendChild(createEl('p', 'inspector-address', routeUrl(svc)));
    }
    head.appendChild(titleBox);

    var pillClass = 'status-pill';
    var pillText = t('ins.badgeRunning');
    if (svc.stopped) {
      pillClass += ' is-muted';
      pillText = t('ins.badgeStopped');
    } else if (svc.stopPolicy === 'refused-docker') {
      pillClass += ' is-warn';
      pillText = t('wb.protectedDocker');
    } else if (svc.stopPolicy === 'ignores-sigterm') {
      pillClass += ' is-danger';
      pillText = t('ins.badgeIgnoresSigterm');
    }

    head.appendChild(createEl('span', pillClass, pillText));
    root.appendChild(head);

    if (state.inspectorMode === 'confirm-stop' || state.inspectorMode === 'stopping') {
      var sheet = createEl('div', 'stop-sheet');
      sheet.setAttribute('role', 'group');
      sheet.setAttribute('aria-labelledby', 'wb-sheet-title');
      var stopH4 = createEl('h4', '', t('ins.stopTitle'));
      stopH4.id = 'wb-sheet-title';
      stopH4.tabIndex = -1;
      sheet.appendChild(stopH4);
      sheet.appendChild(createEl('p', '', t('ins.stopSub')));

      var stopGrid = createEl('div', 'evidence-grid');
      addEvidenceRow(stopGrid, t('ins.planToken'), 'plan_' + svc.id + '_' + svc.pid, true);
      addEvidenceRow(stopGrid, t('ins.pidOrder'), String(svc.pid), true);
      addEvidenceRow(stopGrid, t('ins.verifyPort'), '127.0.0.1:' + svc.port, true);
      sheet.appendChild(stopGrid);

      if (svc.stopLog && svc.stopLog.length) {
        var ul = createEl('ul', 'stop-log');
        svc.stopLog.forEach(function (entry) {
          ul.appendChild(createEl('li', '', t(entry.key, entry.vars)));
        });
        sheet.appendChild(ul);
      }

      var stopActions = createEl('div', 'inspector-actions');
      var cancelBtn = createEl('button', 'action-btn', t('wb.cancel'));
      cancelBtn.type = 'button';
      cancelBtn.disabled = state.inspectorMode === 'stopping';
      cancelBtn.addEventListener('click', dismissStopReview);
      stopActions.appendChild(cancelBtn);

      var confirmBtn = createEl('button', 'action-btn is-danger', state.inspectorMode === 'stopping' ? t('ins.stopping') : t('ins.confirmStop'));
      confirmBtn.type = 'button';
      confirmBtn.disabled = state.inspectorMode === 'stopping';
      confirmBtn.addEventListener('click', function () {
        executeSigtermStop(svc);
      });
      stopActions.appendChild(confirmBtn);
      sheet.appendChild(stopActions);
      root.appendChild(sheet);
      return;
    }

    if (state.inspectorMode === 'force-stop') {
      var forceSheet = createEl('div', 'stop-sheet is-danger');
      forceSheet.setAttribute('role', 'group');
      forceSheet.setAttribute('aria-labelledby', 'wb-sheet-title');
      var forceH4 = createEl('h4', '', t('ins.forceTitle'));
      forceH4.id = 'wb-sheet-title';
      forceH4.tabIndex = -1;
      forceSheet.appendChild(forceH4);
      forceSheet.appendChild(createEl('p', '', t('ins.forceSub')));

      if (svc.stopLog && svc.stopLog.length) {
        var logUl = createEl('ul', 'stop-log');
        svc.stopLog.forEach(function (entry) {
          logUl.appendChild(createEl('li', '', t(entry.key, entry.vars)));
        });
        forceSheet.appendChild(logUl);
      }

      var forceGrid = createEl('div', 'evidence-grid');
      addEvidenceRow(forceGrid, t('ins.planToken'), 'plan_kill_' + svc.id + '_' + svc.pid, true);
      addEvidenceRow(forceGrid, t('ins.pidOrder'), String(svc.pid), true);
      addEvidenceRow(forceGrid, t('ins.verifyPort'), '127.0.0.1:' + svc.port, true);
      forceSheet.appendChild(forceGrid);

      var forceActions = createEl('div', 'inspector-actions');
      var cancelForce = createEl('button', 'action-btn', t('wb.cancel'));
      cancelForce.type = 'button';
      cancelForce.addEventListener('click', dismissStopReview);
      forceActions.appendChild(cancelForce);

      var forceBtn = createEl('button', 'action-btn is-danger', '');
      forceBtn.id = 'wb-force-btn';
      forceBtn.type = 'button';
      forceBtn.addEventListener('click', function () {
        executeForceKill(svc);
      });
      forceActions.appendChild(forceBtn);
      forceSheet.appendChild(forceActions);
      root.appendChild(forceSheet);
      updateForceCountdownButton();
      return;
    }

    if (state.inspectorMode === 'refused') {
      var refSheet = createEl('div', 'stop-sheet is-warn');
      refSheet.setAttribute('role', 'group');
      refSheet.setAttribute('aria-labelledby', 'wb-sheet-title');
      var refH4 = createEl('h4', '', t('ins.refusedTitle'));
      refH4.id = 'wb-sheet-title';
      refH4.tabIndex = -1;
      refSheet.appendChild(refH4);
      refSheet.appendChild(createEl('p', '', t('ins.refusedBody')));

      var refGrid = createEl('div', 'evidence-grid');
      addEvidenceRow(refGrid, t('ins.pid'), serviceField(svc, 'ancestry'), true);
      addEvidenceRow(refGrid, t('ins.bind'), serviceField(svc, 'bind'), true);
      refSheet.appendChild(refGrid);

      var refActions = createEl('div', 'inspector-actions');
      var backBtn = createEl('button', 'action-btn', t('ins.back'));
      backBtn.type = 'button';
      backBtn.addEventListener('click', dismissStopReview);
      refActions.appendChild(backBtn);
      refSheet.appendChild(refActions);
      root.appendChild(refSheet);
      return;
    }

    var insActions = createEl('div', 'inspector-actions primary-inspector-actions');
    root.appendChild(insActions);
    if (svc.stopped) {
      var restartBtn = createEl('button', 'action-btn is-primary', t('ins.restartBtn'));
      restartBtn.type = 'button';
      restartBtn.setAttribute('data-action', 'restart');
      restartBtn.addEventListener('click', function () {
        svc.stopped = false;
        svc.stopLog = [];
        announce(t('msg.restarted', { name: svc.name }));
        renderWorkbench('#wb-inspector .action-btn');
      });
      insActions.appendChild(restartBtn);
    } else {
      var preview = createEl('p', 'inspector-preview', t('ins.openHint'));
      preview.id = 'wb-open-hint';
      preview.setAttribute('role', 'status');
      var openBtn = createEl('button', 'action-btn', t('ins.open'));
      openBtn.type = 'button';
      openBtn.setAttribute('aria-describedby', preview.id);
      openBtn.addEventListener('click', function () {
        preview.textContent = t('ins.openPreview', { url: routeUrl(svc) });
      });
      insActions.appendChild(openBtn);

      var copyRouteBtn = createEl('button', 'action-btn', t('ins.copyRoute'));
      copyRouteBtn.type = 'button';
      copyRouteBtn.setAttribute('data-action', 'copy-route');
      copyRouteBtn.addEventListener('click', function () {
        copyText(routeUrl(svc), copyRouteBtn, t('ins.copyRoute'));
      });
      insActions.appendChild(copyRouteBtn);

      var stopTrigger = createEl('button', 'action-btn', t(svc.stopPolicy === 'refused-docker' ? 'wb.stopPolicy' : 'wb.stop'));
      stopTrigger.type = 'button';
      stopTrigger.setAttribute('data-action', 'stop');
      stopTrigger.addEventListener('click', function () {
        startStopFlow(svc, '#wb-inspector [data-action="stop"]');
      });
      insActions.appendChild(stopTrigger);
      insActions.appendChild(aliasButton(svc, true));
      if (state.editingId === svc.id && state.renameInInspector) {
        root.appendChild(aliasEditor(svc, true));
      }
      root.appendChild(preview);
    }

    var grid = createEl('div', 'evidence-grid');
    addEvidenceRow(grid, t('ins.pid'), serviceField(svc, 'ancestry'), true);
    addEvidenceRow(grid, t('ins.repo'), svc.repo + ' (' + svc.branch + ')', true);
    addEvidenceRow(grid, t('ins.cwd'), serviceField(svc, 'cwd'), true);
    addEvidenceRow(grid, t('ins.manifest'), svc.manifest, false);
    addEvidenceRow(grid, t('ins.bind'), serviceField(svc, 'bind'), true);
    addEvidenceRow(grid, t('ins.probe'), svc.stopped ? (t('ins.probeStoppedPrefix') + svc.probe) : svc.probe, false);
    var routeRow = addEvidenceRow(grid, t('ins.route'), svc.stopped ? t('wb.stoppedLabel') : (routeUrl(svc) + ' → 127.0.0.1:' + svc.port), true);
    if (!svc.stopped) {
      var copyOrigBtn = createEl('button', 'row-btn evidence-action', t('ins.copyOrig'));
      copyOrigBtn.type = 'button';
      copyOrigBtn.setAttribute('data-action', 'copy-orig');
      copyOrigBtn.addEventListener('click', function () {
        copyText('http://127.0.0.1:' + svc.port, copyOrigBtn, t('ins.copyOrig'));
      });
      routeRow.appendChild(copyOrigBtn);
    }

    var policyKey = 'ins.policyOwned';
    if (svc.stopPolicy === 'refused-docker') policyKey = 'ins.policyDocker';
    else if (svc.stopPolicy === 'ignores-sigterm') policyKey = 'ins.policyForce';
    addEvidenceRow(grid, t('ins.stopPolicy'), t(policyKey), false);
    root.appendChild(grid);

    if (svc.stopLog && svc.stopLog.length) {
      var doneBox = createEl('div', 'stop-sheet stop-log-box');
      var doneUl = createEl('ul', 'stop-log');
      svc.stopLog.forEach(function (entry) {
        doneUl.appendChild(createEl('li', '', t(entry.key, entry.vars)));
      });
      doneBox.appendChild(doneUl);
      root.appendChild(doneBox);
    }

  }

  function renderWorkbench(restoreFocusSelector, updatedId) {
    var active = document.activeElement;
    renderServiceList(updatedId);
    if (!updatedId) renderInspector();
    if (state.copyFallbackText !== null && placeCopyFallback() && copyFallbackBox.contains(active)) {
      active.focus({ preventScroll: true });
    }
    focusSelector(restoreFocusSelector);
  }

  function initWorkbench() {
    copyFallbackBox = document.getElementById('copy-fallback');
    var helperBtn = document.getElementById('wb-helper-toggle');
    var searchEl = document.getElementById('wb-search');
    var resetBtn = document.getElementById('wb-reset-btn');
    document.getElementById('wb-clear-search').addEventListener('click', clearSearch);

    if (helperBtn) {
      helperBtn.addEventListener('click', function () {
        state.helperEnabled = !state.helperEnabled;
        syncHelperControls();
        renderWorkbench();
        announce(t(state.helperEnabled ? 'wb.helperOn' : 'wb.helperOff'));
      });
    }

    if (searchEl) {
      searchEl.addEventListener('input', function () {
        state.query = searchEl.value;
        reconcileVisibleSelection();
        renderWorkbench();
      });

      document.addEventListener('keydown', function (ev) {
        if (ev.key === '/' && !ev.metaKey && !ev.ctrlKey && !ev.altKey) {
          var wb = document.getElementById('workbench');
          if (!wb || !document.activeElement || !wb.contains(document.activeElement)) return;
          var tag = document.activeElement.tagName;
          if (tag !== 'INPUT' && tag !== 'TEXTAREA' && tag !== 'SELECT') {
            ev.preventDefault();
            searchEl.focus();
          }
        } else if (ev.key === 'Escape' && document.activeElement === searchEl && searchEl.value) {
          ev.preventDefault();
          clearSearch();
        }
      });
    }

    if (resetBtn) {
      resetBtn.addEventListener('click', function () {
        clearAllPendingStops();
        cancelStopFlow();
        state.services = cloneServices();
        state.query = '';
        if (searchEl) searchEl.value = '';
        state.selectedId = 'phone3d';
        state.editingId = null;
        state.renameDraft = null;
        state.renameError = null;
        state.supportExpanded = false;
        state.stopOpenerSelector = null;
        state.helperEnabled = true;
        state.expandedGroups = {};
        hideCopyFallback(false);
        syncHelperControls();
        renderWorkbench();
        announce(t('msg.demoReset'));
      });
    }

    Object.keys(secondaryGroups).forEach(function (id) {
      var button = document.getElementById(id);
      var list = document.getElementById(secondaryGroups[id]);
      button.addEventListener('click', function () {
        var expanded = button.getAttribute('aria-expanded') !== 'true';
        if (!searchNeedle()) state.expandedGroups[id] = expanded;
        button.setAttribute('aria-expanded', String(expanded));
        list.hidden = !expanded;
      });
    });

    document.querySelectorAll('[data-secondary]').forEach(function (button) {
      button.addEventListener('click', function () {
        cancelStopFlow();
        state.selectedId = button.dataset.secondary;
        renderWorkbench();
        if (!revealInspectorOnStacked()) focusSelector('#wb-inspector-heading');
      });
    });

    document.addEventListener('keydown', function (ev) {
      if (ev.key !== 'Escape' || ev.defaultPrevented) return;
      var fb = document.getElementById('copy-fallback');
      if (fb && !fb.hidden) {
        ev.preventDefault();
        hideCopyFallback(true);
        return;
      }
      var nav = document.getElementById('mobile-nav');
      if (nav && nav.open) return;
      if (searchEl && document.activeElement === searchEl) return;
      if (state.inspectorMode === 'confirm-stop' || state.inspectorMode === 'force-stop' || state.inspectorMode === 'refused') {
        ev.preventDefault();
        dismissStopReview();
      }
    });

    syncHelperControls();
    renderWorkbench();
  }

  document.addEventListener('DOMContentLoaded', function () {
    initThemeToggle();
    initMobileNavMenu();
    initHeroStage();
    initTabs();
    initStaticCopyButtons();
    initWorkbench();
    initLanguageToggle();
  });
})();
