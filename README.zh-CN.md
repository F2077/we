# we

[English](./README.md) | **简体中文**

`we` 是一个面向 Claude Code 的插件，用单个 Go CLI 把一项任务从计划推进到构建完成。你掌控方向并做决定，Claude 负责提议和执行。原生 plan 模式卡片是唯一审批入口，每次阶段推进都等待你的 `/we:next`，任务状态只由 CLI 写入。

## 核心能力

- **计划 → 构建流程**：编号步骤带类型 `●` 构建、`↺` 修复、`◇` 用户评审、`◆` 代理评审；没有强制终审。
- **按需评审**：只读评审维度（正确性、边界、可证明性、结构、文档、简洁性）、维度集，以及可选的 `we:review` 工作流（含独立 critic 复核）。
- **确定性 CLI**：稳定退出码、`--json` 输出、状态变更附带 `next:` 下一步提示、有界文本输出。
- **可选集成**：状态栏、任务列表镜像、权限允许规则预设。

## 环境要求

- 支持插件的 Claude Code
- Go 1.23+ 与 `make`（用于构建 CLI）
- git

## 安装

```sh
git clone https://github.com/F2077/we.git
cd we
make build
claude plugin marketplace add .
claude plugin install we@we
```

或仅在当前会话加载插件：

```sh
claude --plugin-dir ./plugins/we
```

插件运行 `plugins/we/bin/we`；该二进制不入库，检出代码后和拉取更新后都需要执行 `make build`。

## 快速开始

在已启用插件的任意 git 仓库中：

```text
/we:do 给报告命令增加 CSV 导出
```

1. 在原生计划卡片上审批或修改计划。
2. 如被询问，确认评审节奏与安排，然后运行 `/we:next` 进入构建。
3. `/we:next` 继续或关闭步骤；`/we:prev` 撤销上一次用户评审关闭；`/we:drop` 放弃任务；`/we:help` 说明流程。
4. 运行 `/we:setup` 安装可选的状态栏、任务列表镜像或允许规则。

CLI 在会话内以 `we` 命令使用：`we status` 查看当前任务，`we --help` 列出全部命令。任务状态位于 `.we/task.json`，归档位于 `.we/archives/`，项目设置位于 `.claude/we.local.md`。

## 文档

- [ARCHITECTURE.md](./ARCHITECTURE.md) — 组件、状态与不变量
- [CONTRIBUTING.md](./CONTRIBUTING.md) — 开发与发布流程
- [CHANGELOG.md](./CHANGELOG.md) — 版本变更记录
- [CLAUDE.md](./CLAUDE.md) — 面向 agent 的仓库约定
- `cli/` — Go 源码
- `conformance/` — 插件符合性测试

## 贡献

欢迎提交 issue 与 pull request，流程见 [CONTRIBUTING.md](./CONTRIBUTING.md)。改动需兼容 macOS、Linux 与 Windows（Git Bash）。
