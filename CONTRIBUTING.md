# Contributing

## 开发环境

- Go 1.23+（`cli/go.mod`）
- `git`（`build prev` 与测试使用真实 git）
- 可选：`claude` CLI 用于 `claude plugin validate`

## 流程

1. 从 `main` 切出 `<type>/<slug>` 分支（`feat/`、`fix/`、`docs/`、`refactor/` 等）。
2. 修改后运行：

   ```sh
   make build
   make test
   make vet
   make bench
   claude plugin validate plugins/we
   claude plugin validate .
   ```

3. 提交前按 `.claude/rules/pr-preflight.md` 自检：文档同步（`ARCHITECTURE.md`、`CLAUDE.md`、`CONTRIBUTING.md`）与版本号同步（`cli/internal/version/VERSION` 与
   `plugins/we/.claude-plugin/plugin.json`）。
4. 开 PR 并按 `.claude/skills/pr-release/SKILL.md` 走 GitHub 流程；提交信息使用中文
   祈使句、不超过 50 字。

## 约定

- 始终使用 `we` 命名：状态 `.we/`、slash 命令 `/we:*`、错误前缀 `we:`、allow 预设组
  `we`。
- hooks 通过 `we hook <name>` 调用 Go CLI，不依赖额外运行时。
- Shell 片段保持 POSIX / bash 3.2 兼容；Go 代码用 `filepath` 处理跨平台路径。
- 详见 `CLAUDE.md` 与 `ARCHITECTURE.md`。
