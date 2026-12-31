# we

[English](./README.md) | **简体中文**

`we` 在 Claude Code 里陪你把一项任务从计划推进到构建完成。人与 Agent 是合作伙伴：Agent 负责制定计划并推进实现，你负责把握方向并做决定，评审是共同的质量工作，而不是最后的审批关卡。

## 为什么用 we

- **原生优先** —— 基于 Claude Code 自带的 plan 模式、原生计划卡片、任务列表、提问、skills 与 workflows 构建，而不是另起炉灶。
- **合作伙伴而非把关者** —— Agent 持续推进，遇到该由你决定的地方再问你；人工评审是协作停顿，不是审批检查点。
- **单一事实来源** —— `we` CLI 独占任务状态，每次阶段推进都等待你的 `/we:next`。
- **默认轻量** —— 重量在于大量 spec 与冗长流程；we 的流程只有计划、构建、评审三个要素，细节按需加载，不占满上下文。

## 安装

需要启用插件的 Claude Code。

```text
/plugin marketplace add F2077/we
/plugin install we@we
```

等价的 CLI 命令为 `claude plugin marketplace add F2077/we` 与
`claude plugin install we@we`。marketplace 获取已发布的插件，内含 Linux、macOS 与 Windows
的 x86_64 和 ARM64 二进制。

从克隆仓库进行本地开发见 [CONTRIBUTING.md](./CONTRIBUTING.md)。

## 快速开始

在已启用插件的任意 git 仓库中：

```text
/we:do 给报告命令增加 CSV 导出
```

在原生计划卡片上审批或修改计划，如被询问则确认评审安排，然后用 `/we:next` 进入构建并推进。`/we:prev` 撤销上一次误关闭的评审，`/we:drop` 放弃任务，`/we:help` 说明流程，`/we:setup` 安装可选扩展。

## 文档

- [ARCHITECTURE.md](./ARCHITECTURE.md) — 组件、状态与不变量
- [CONTRIBUTING.md](./CONTRIBUTING.md) — 开发与发布流程
- [CHANGELOG.md](./CHANGELOG.md) — 版本变更记录
- [SECURITY.md](./SECURITY.md) · [CODE_OF_CONDUCT.md](./CODE_OF_CONDUCT.md)
- `cli/` — Go CLI 源码 · `conformance/` — 插件符合性测试

## 许可证

MIT — 见 [LICENSE](./LICENSE)。
