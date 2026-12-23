# 部署与验收

参阅[项目架构](architecture.md)了解组件边界。官网（`site/`）和控制台（`web/out/`）是两份静态页面。操作员通过控制台请求服务器 API，算力节点上的 Runner 主动连接同一服务器领取任务。仅更新页面时，用下方的[站点发布脚本](#发布保留与定期清理)发布，无需重启 Go 服务或 Runner。

## 服务器

1. 准备 Go 1.22+、PostgreSQL、Node.js 20.9+、pnpm 和启用 HTTPS 的 Nginx。运行 `go build -o smitharness-server ./cmd/smitharness-server`，并在 `web` 目录执行 `pnpm install --frozen-lockfile`、`pnpm build`。
2. 建立系统账户 `smitharness` 和由同名 PostgreSQL 角色拥有的数据库 `smitharness`。示例使用本机 Unix socket 和 peer 认证。
3. 将二进制安装到 `/opt/smitharness/bin/smitharness-server`。建立仅 root 可读的 `/etc/smitharness/server.env`，设置 `SMITHARNESS_DATABASE_URL=postgresql:///smitharness?host=/var/run/postgresql&user=smitharness` 和随机的 `SMITHARNESS_OPERATOR_TOKEN`（至少 32 个字符）。
4. 将 `deploy/smitharness.service` 安装为 systemd 服务并启动。Ubuntu 上也可以执行 `sudo bash deploy/install-linux.sh /absolute/path/smitharness-server` 完成账户、配置和服务安装。将 `web/out/` 的内容作为网站根目录下的 `console/` 发布，在 TLS 虚拟主机中包含 `deploy/nginx.conf`（安装脚本写到 `/etc/nginx/snippets/smitharness.conf`），执行 `nginx -t` 后重新加载。
5. 检查 `/healthz` 返回 `{"status":"ok"}`。打开 `/console/` 可直接查看只读概览。匿名接口 `GET /api/v1/public/overview` 公开节点在线数与总数、项目数，以及最近 10 条未归档制作的项目名称、创建时间和状态。简报、日志、工作区路径和产物仍需授权。点击「操作员登录」并输入令牌后即可进入制作工作台。

生产环境在 [官网](https://smitharness.agentrib.com/) 展示产品和作品，从「打开控制台」进入 [控制台](https://smitharness.agentrib.com/console/)。在线试玩需要单独的 HTTPS 来源。将其完整地址配置到服务端 `SMITHARNESS_PLAY_ORIGIN`，并只在该来源的 TLS 虚拟主机中包含 `deploy/nginx-play.conf`。生产环境在 `play.smitharness.agentrib.com/play/` 提供试玩。授权绑定到具体 CI 产物，有效期为两小时。

## Mac 算力节点

1. 安装 Git、项目所需的游戏引擎与工具，并在算力节点上安装、登录工作流所用的 Agent CLI，以及为 Agent 配置好所需的 MCP 服务。制作流程中的引擎构建、测试、建模等操作均由 Agent 通过命令或 MCP 直接调用，不再由 Runner 托管。Go Runner 可以在服务器用 `GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -o smitharness-runner ./cmd/smitharness-runner` 构建。
2. 制作工作台使用一个算力节点。首次部署时，用操作员令牌向 `POST /api/v1/machines` 提交 `{"name":"Mac mini"}`，将响应中的 Runner 令牌 `token` 保存到算力节点上的受限文件，权限 `0600`。已有 Runner 可沿用原令牌。将 `deploy/runner.example.json` 复制到算力节点并按实际路径调整。已有 Git 仓库通过配置中的 `projects` 登记（历史配置中的 `engine`、`godot_dir`、`test_script`、`web_preset` 字段仍可兼容保留）。升级时先发布服务端并验证健康端点，等待 Runner 空闲后再替换 Runner。
3. 在 `commands` 内填写各 Agent CLI 的绝对路径，以便后台 Runner 找到它们。需要通过本机代理访问控制面时，在 Runner 配置中设置 `https_proxy`。使用 `smitharness-runner -config /absolute/path/runner.json -check` 检查可用 Agent 命令，再去掉 `-check` 启动并在网页观察心跳。常驻部署可将 `deploy/com.smitharness.runner.plist` 中的 `__STATE__` 替换为配置目录的绝对路径，放入用户的 `~/Library/LaunchAgents/`，从当前用户会话用 `launchctl bootstrap` 加载。
4. 在「游戏项目」中选择已有项目，或创建新的项目。Runner 会在 `<state>/projects/<项目标识>` 初始化独立的 Git 仓库并写入初始提交。该目录应随 Runner 状态一起备份。
5. 从游戏模板创建工作流，为每个 Agent 步骤分配执行者并填写简报。Runner 执行首个步骤时记录选中项目当前的 `HEAD`，并从该提交创建独立的 Git worktree。本地未提交的改动保留在原工作目录。后续步骤可以接续工作流中指定的上游提交。开启「收集网页试玩包」的步骤由 Agent 将网页包导出到工作区 `build/web/`（含 `index.html`），Runner 自动打包为 `web-build.zip` 并上传，导出包可从运行详情下载或在线试玩。

`/healthz` 检查服务端与数据库连接。另查 `GET /api/v1/public/overview` 的 `online_machines` 和 `machines` 确认节点在线情况。若节点离线，先检查 Runner 进程和心跳日志，再从节点按 Runner 配置的网络路径访问服务器的 `/healthz`，检查 DNS、代理和 HTTPS 连接。

### macOS 上为 Runner 指定服务器连接网卡

当 Runner 日志反复出现 `heartbeat failed ... EOF` 时，先比较默认路由和指定网卡的 HTTPS 访问。系统 VPN 启用时，去掉 HTTP 代理仍可能经过隧道。用 `networksetup -listallhardwareports` 确认网卡名称，下面以 `en1` 为例。

```sh
curl -fsS --max-time 8 --noproxy '*' https://smitharness.agentrib.com/healthz
curl -fsS --max-time 8 --noproxy '*' --interface en1 https://smitharness.agentrib.com/healthz
```

确认该网卡可以访问服务器后，在 `runner.json` 中将 `https_proxy` 替换为 `"server_interface": "en1"`，其余字段保持不变。两种配置互斥。此选项仅用于 macOS 上 Runner 到服务器的 TCP 连接，沿用原域名和 HTTPS 证书校验，忽略环境代理。Agent CLI、工具及系统的网络设置保持不变。网卡不可用时连接会失败，移除该选项并重启 Runner 可恢复默认选路。

备份配置，在 Runner 空闲时更新并重启。确认日志出现 `runner connected`，服务器连续收到 `/api/v1/runner/heartbeat` 和 `/api/v1/runner/claim` 的成功请求，超过 45 秒后再次查看控制台在线数。

## 制作与验收

在「发起制作」可以展开产品 Agent 对话，选择算力节点上支持只读执行的 Agent。Codex 可使用项目或算力节点上已安装的技能。发送需求并讨论后，点击「生成简报」，再点击「使用这份简报」填入工作流表单。

默认游戏模板从制作人确认的简报开始。产品 Agent 将需求及分工写入 `docs/production/`。美术和音效分别接续产品 Agent 的提交，`develop` 等两边完成后合并它们的 Git 产出、接入资源并通过引擎命令或 MCP 自测。`ci` 步骤由指定 Agent 运行项目测试并将 Web 试玩包导出到 `build/web/`。「运行记录」提供已提交的产品 Markdown、美术图片和音效预览。QA 提交通过结论后，交付通知会提供试玩包和验收报告入口。

QA 卡片可以下载或在线打开同一份 CI 网页包。算力节点安装 Chrome 后，Runner 会在本机回环地址提供原始 ZIP 的内容，用临时 Chrome 会话检查能否启动，并把地址与启动截图交给 QA。使用 Codex 验收时，该次任务可直接获取画面、点击和发送游戏按键。工具只连接本次 CI 网页包。可在 Runner 的 `commands.chrome` 自定义浏览器路径。启动截图只验证网页启动，音效仍需实际试听。

游戏工作流内由 Runner 执行的每个步骤上限为 12 小时。工作流外的任务仍为 20 分钟。达到上限后，工作台会在运行记录中标出「执行超时」。

启用「验收失败后派发缺陷单并复验」后，QA 需给出明确结论。失败时，按缺陷单把美术和音效退回对应 Agent，再由开发接入或修复代码，重新执行构建 Agent 步骤并复验。每个 QA 步骤最多自动返工两轮。QA 通过后才通知交付。

在工作台上方切换到「运行记录」，先选择游戏项目，再查看该项目的状态、步骤和日志。执行停止后，可以点击「从失败处继续」。工作台保留已通过的步骤、审批、Git 提交和产物，以原输入重新执行失败、失联或已取消的步骤，并保留之前的日志。重试使用新的独立工作区。

## 编写产品文档

新增步骤「编写产品文档」，角色填写「产品策划」，执行方式可选 DeepSeek Harness。任务说明写明产物路径，例如「根据简报编写 `docs/product.md`，覆盖用户场景、功能范围和可验证的验收标准」。将该步骤设为后续步骤的前置依赖和提交来源。Runner 提交文件后，后续 Agent 会在该提交上继续。

DeepSeek Harness 使用支持 `--profile headless` 的版本。使用 DeepSeek 官方 API 时，从 Runner 启动环境或受限的 `$DSH_HOME/.env` 配置 `DEEPSEEK_API_KEY`。OpenClaw 使用带 `agent exec` 和 `--cwd` 的版本，以便将工具工作目录绑定到本次项目。安装后用 Runner 的 `-check` 检查可发现的 CLI，再派一条任务验证模型访问权限。只有支持只读工具限制的适配器提供「只读验收」选项。

算力节点卡片显示已安装的 Agent、CLI 状态和可查询的额度。Codex 通过本机 App Server 读取 ChatGPT 用量窗口。DeepSeek Harness 配置了 Runner 环境变量 `DEEPSEEK_API_KEY` 时，可通过 DeepSeek 官方 API 读取余额。Qoder CN 使用 CLI 的 JSON 状态查询登录情况，Credits 可在 Qoder CN 交互界面查看。

## 引擎与工具调用

游戏引擎（Godot、Unreal Engine、Unity、Roblox Studio 等）与外部制作工具（如 Blender 等）不再由 Runner 探测、托管或注入 MCP。请在算力节点上为各 Agent CLI 按各自方式配置所需的命令环境与 MCP 服务，工作流步骤中的 Agent 直接通过命令行或 MCP 调用它们完成资源制作、编译测试与网页包导出。

Git 提交保存在项目本机的 `refs/smitharness/runs/`，可以按需要推送到项目自己的远程。要让下一次制作沿用某次运行的成果，先将该提交合并到项目当前分支。运行日志与导出包中的内容可能来自项目代码，下载与查看均需要操作员令牌。

## 发布保留与定期清理

站点发布统一使用 `deploy/publish-site.sh`：

```
sudo bash deploy/publish-site.sh <仓库目录> [console.tgz] [保留份数=3]
```

脚本先把现有 webroot 快照到 `/var/backups/smitharness/`，再把仓库 `site/engines`、`site/projects` 复制到 `/var/www/smitharness-site-releases/site-<时间戳>/`，通过符号链接原子切换。`index.html`、`favicon.svg` 经 `tr -d '\r'` 规范化后原子替换，因此 Windows CRLF 检出与 Linux LF 检出的发布结果一致。传入 `console.tgz` 时同时把控制台发布到 `/var/www/smitharness-console-releases/console-<时间戳>/`，校验 `index.html` 与 `_next/static` 后切换 `console` 符号链接。

保留份数默认 3：站点 release、控制台 release、备份 tar 与目标记录都只保留最新 N 份，当前生效的 release 永不删除。发布后用 `curl --resolve` 校验 `/healthz`、`/`（以及 `/console/`）返回 200。

测试与构建临时目录使用 `deploy/clean-scratch.sh` 定期清理：

```
bash deploy/clean-scratch.sh <目录> [天数=7] [保护名...]
```

脚本只删除目录、不碰文件，按 mtime 超过指定天数清理；命令行保护名以及 `<目录>/runner.json` 中引用的路径始终保留。Mac 端把 `deploy/com.smitharness.cleanup.plist` 中的 `__STATE__` 替换为状态目录绝对路径后放入 `~/Library/LaunchAgents/`，用 `launchctl bootstrap` 加载，每天 04:30 清理状态目录并保护 `projects worktrees artifacts bin tools`。服务器端用 cron 每天 04:45 以 `sudo -n` 清理部署工作区，保护 `build` 以及动态枚举的 `repository-*`、`moon-delivery-*`，日志写入 `~/smitharness-cleanup.log`。
