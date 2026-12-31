# AGENTS.md

Go 语言学习仓库：只保留课后作业一类内容，每道题目都能独立运行。

## 目录约定

| 目录 | 放什么 | 形态 |
| --- | --- | --- |
| `src/` | **内容区**：被学习的全部内容（目前只有课后作业） | — |
| `src/homework/` | 课后作业：一个主题下按「作业」分组，一份作业里一题一目录 | `<topic>/<作业>/<NN-slug>/main.go`，自带 `func main()` |
| `tools/` | **工具区**：服务于学习本身的程序 | 独立 `package main` |
| `docs/` | 设计推导与决策记录 | Markdown |
| `docs/specs/` | 已发布 spec 的仓库内快照，以 issue 为准 | Markdown |

**`src/` 是刻意保留的，不要拍平。** 它把「我在学的东西」（`src/`）和「服务于学习的工具、文档、仓库配置」（`tools/` `docs/` 及根文件）分成两个区。这一点不符合 Go 的一般习惯——`src/` 在 GOPATH 时代专指 `$GOPATH/src/<import-path>`——所以当初讨论时被建议去掉。保留是用户的决定，理由是可维护性：内容与工具混在根级会分不清谁属于谁。取舍全过程记在 `docs/agents/design-notes.md`。

已知代价：将来从这些内容里长出的可复用包，导入路径是 `github.com/makursi/go-learning/src/...`，比无 `src/` 时多一级。

**笔记与讲义都是刻意移除的，不要加回。** 内容区曾有过 `src/notes/`（学习笔记，2026-12-31 删除）与 `src/lectures/`（跟课敲的示例代码，2026-10-25 删除）。仓库现在只保留「自己写」的作业。真要加回一类，路径是给 `tools/scaffold` 的种类表加一行 + 一个内容生成器，理由先写进 `docs/agents/design-notes.md`。取舍见 `docs/agents/design-notes.md` 第三轮与第六轮。

`tools/` 放服务于学习本身的程序，目前只有一个：`scaffold`，按主题生成作业目录与骨架（见 `tools/scaffold/README.md`）。**往 `tools/` 里加东西之前先跟用户确认。**

- 路径全英文小写 slug；正文中文；术语首次出现写 `中文（English）`；代码注释中文。
- 单一根模块（`github.com/makursi/go-learning`），不给单个练习建 `go.mod`，暂不引入 `go.work`。
- 主题（`<topic>`）带两位编号，作业名（`<作业>`）不带编号；两者都是小写 slug 分组。
- 目录与骨架由 `go run ./tools/scaffold ...` 生成，不手搓：目前只有 `exercise` 一条命令，flag 写在位置参数之前。
- **作业只有一种形状**：`src/homework/<topic>/<作业>/` 下，一道题一个目录 `<NN-slug>/`，目录里只有一份 `main.go`、自带 `func main()`，自己就是一个 `package main`。`NN` 是两位题号（从 `01` 起，顺序 = 学习顺序），`slug` 说明**这道题验证什么**（`struct-value-vs-pointer`，不是类型名、不与作业同名）。题目自己的辅助函数、类型、方法留在同一文件里。题目注释写在文件最上方、`package` 之前，以 `// 题目：` 开头。作业目录与主题目录都没有调度用的 `main.go`——每道题自己就能 `go run`。
- **题目之间不共享代码**：一道题独占一个包，所以题内的辅助函数、类型、泛型函数可以随意命名，跨题不会撞名——这正是「一题一目录」要买的东西。想复用的东西只能放进 `tools/` 里带测试的包。

## 域文档

术语表是 `GLOSSARY.md`，决策记录在 `docs/adr/`，设计推导在 `docs/agents/design-notes.md`。

本仓**不建** `CONTEXT.md`，以此覆盖 `W/AGENTS.md` 对域文档入口的默认指向。

## Agent skills

### Issue tracker

Issue 与 spec 发布在 `makursi/go-learning` 的 GitHub Issues，一律用 `gh` CLI 操作；仓库内 `docs/specs/` 留一份快照，冲突时以 issue 为准。见 `docs/agents/issue-tracker.md`。

### Triage labels

五个 triage 角色与同名标签 1:1 对应；`ready-for-agent` 表示 spec 已定、可直接实现。见 `docs/agents/triage-labels.md`。

### Domain docs

单上下文：根目录 `GLOSSARY.md` + `docs/adr/`（另见 `docs/agents/design-notes.md`）。见 `docs/agents/domain.md`。

## Git

远端 `origin` = `github.com/makursi/go-learning`，默认分支 `main`。

`W/AGENTS.md` 把 `playgrounds/*` 列为「不是仓库，不做 git 操作」——那是过时描述，本仓有远端，按正常仓库处理。

**一次性 bootstrap 例外**：仓库原本是空仓、开不出 PR，所以首个提交直推 `main`。这**不构成先例**。

此后所有改动：分支 → 提交 → `gh pr create` → **等用户确认** → `gh pr merge --squash --delete-branch`。这条对本仓是用户明确要求保留的，别以"单人仓没必要"为由省掉。

手动走这套流程时，照 `docs/pr-workflow.md` 的七步做。

## 门禁

```sh
gofmt -l .        # 无输出即通过
go vet ./...
go build ./...
```

作业不配 `_test.go`，正确性靠 `go run` 看输出（一次性答案）；`tools/` 里的程序要配测试（长期程序）。

CI 暂缺。触发条件：第一次引入第三方依赖（Gin / GORM）时补 `.github/workflows/go.yml`，跑上面三条。
