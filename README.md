# Smitharness

**Smitharness 的定位是一个 AI 原生、多模态、可进化的游戏开发 Agent。** 它部署在算力节点上，调用其他 Agent 完成策划、美术、音效、编程、构建和验收。你担任制作人，通过控制台提交简报、确认关键决策并试玩成果。

[项目官网](https://smitharness.agentrib.com/) · [控制台](https://smitharness.agentrib.com/console/) · [架构与演进计划](docs/architecture.md) · [部署与验收](docs/deployment.md)

## 项目架构

| 位置 | 职责 |
| --- | --- |
| [官网](site/) · `/` | 对外展示产品、开发过程和游戏作品，引导访客进入控制台。 |
| [控制台](web/) · `/console/` | Next.js 静态页面。访客查看只读概览，操作员登录后通过服务器控制 Smitharness。 |
| [服务器](cmd/smitharness-server/) · `/api/v1/` | Go 控制面负责授权、工作流调度和产物管理。PostgreSQL 保存版本、任务状态、日志和验收决策。 |
| [算力节点](cmd/smitharness-runner/) | Go Runner 主动连接服务器，在独立 Git 工作区调用指定的 Agent CLI。各 Agent 使用节点上的引擎和制作工具。 |

当前工作台接入一个算力节点。服务器按已保存的工作流派单，Runner 负责执行。**下一步建议**让节点上的 Smitharness 根据游戏目标生成可审核的计划，再扩展图片和声音参考输入，最后把验收反馈转成可复用、可回退的项目经验。详见[当前实现与分阶段验收目标](docs/architecture.md)。

## 研发工作流

1. **确认简报**。制作人可以直接填写简报，也可以与产品 Agent 讨论后生成简报，再填入工作流。产品 Agent 按确认的范围写出需求、分工和验收标准。
2. **制作与集成**。美术和音效接续产品 Agent 的提交制作资源。开发合并两边的提交，接入资源并实现玩法，可在提交 CI 前先检查编译和启动。
3. **构建与试玩**。构建 Agent 在开发提交上运行测试，导出网页包到 `build/web/`。Runner 打包上传，QA 阶段即可下载或在线试玩同一份构建。
4. **验收与返工**。QA 按构建对应的提交验收。归属明确的缺陷按角色派修，分工不清的缺陷进入产品分诊，到达自动返工上限后由人决定下一步。修复后重新构建并复验，缺陷编号贯穿各轮。环境类缺陷可以逐项注明理由并延期，仍保留未验证状态。
5. **交付**。QA 通过本轮验收范围后，运行记录提供交付通知、对应的试玩包和验收报告。工作流可按需配置人工确认节点。

「运行记录」中可以在线阅读产品 Markdown、查看美术图片、试听音效。各 Agent 的尝试记录展示开始时间、耗时和关键日志。执行中断时可以从失败处继续，保留已通过的步骤与产物。同一构建的有效 QA 缺陷单可用于恢复返工。

## 快速开始

1. 按[部署与验收说明](docs/deployment.md)配置服务器和 PostgreSQL。在一个算力节点上安装 Git、项目所需的游戏引擎和 Agent CLI，启动 Runner 并确认心跳在线。
2. 在控制台选择已有游戏项目或创建新项目。从游戏模板创建工作流，为各步骤绑定 Agent 并保存版本。
3. 填写制作简报并启动工作流。在「运行记录」选择项目和本次运行，查看产出、下载测试版或处理 QA 缺陷。

**Moon power（月面送电）** 是用来验证这条研发链路的 2D 推箱解谜项目。[查看游戏作品](https://smitharness.agentrib.com/#projects)

## 游戏引擎与工具

在算力节点上为执行任务的 Agent 配置引擎命令或 MCP 服务，并在步骤说明中写明项目目录、测试方法和导出要求。Runner 负责收集产物。旧版工作流中的引擎步骤需要改选 Agent 并保存新版本。

仓库提供 [Godot 4 示例项目](tests/fixtures/godot/)。使用 Unreal Engine、Unity、Cocos Creator 或 Roblox Studio 等工具时，需按项目验证相应的命令、权限和导出格式。仅当项目能导出含 `index.html` 的网页包时，才启用「收集网页试玩包」。

## Agent CLI

在算力节点上安装并登录所需的 CLI，再从「工作流编辑 → 执行方式」为步骤选择 Agent。算力节点卡片会显示 CLI 状态和能查询到的额度。支持的命令及只读能力见 [Agent 注册表](internal/protocol/agents.go)。CLI 探测通过后仍需确认账号有模型访问权限。

### 不开源

| Agent | CLI | Agent | CLI |
| --- | --- | --- | --- |
| Claude Code | `claude` | OpenAI Codex | `codex` |
| Antigravity | `agy` | Grok | `grok` |
| CodeBuddy | `codebuddy` | Kimi | `kimi` |
| Qoder CN | `qoderclicn` / `qodercn` | DeepSeek Harness | `dsh` |
| MiniMax Code | `mcode` | ZCode | `zcode` |
| Qoder CLI | `qodercli` / `qoder` |  |  |

### 开源

| Agent | CLI | Agent | CLI |
| --- | --- | --- | --- |
| OpenCode | `opencode` | Oh-My-Pi | `omp` |
| OpenClaw | `openclaw` | Hermes | `hermes` |
| Pi | `pi` |  |  |

## 设计参考

[Multica](https://github.com/multica-ai/multica) 的控制面、Runner 和 Agent 适配模式，以及 [Claude Code Game Studios](https://github.com/Donchitos/Claude-Code-Game-Studios) 的角色、关卡简报、Godot 测试与交接流程。
