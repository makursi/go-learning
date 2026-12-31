---
name: exercises
description: 在本仓新增一个学习主题的练习题：按学习顺序生成并写出能独立运行的练习。
disable-model-invocation: true
---

# 练习题

一次调用落一个主题：一组能单独跑起来的练习。题号顺序就是学习顺序。

## 1. 定主题与落点

主题没指定就先问用户。然后看 `src/homework/` 里现有的主题编号，定下三个名字：

- `<topic>`：`NN-slug`。已有主题沿用，新主题取下一个编号。
- 作业名：`<homework>`，如 `channel`、`array-slice`。
- 练习 slug：说明这道题验证什么，如 `unbuffered-channel`。

落点：`src/homework/<topic>/<homework>/<NN-slug>/main.go`。

**完成条件**：三个名字定下来，编号和现有目录对得上。

## 2. 生成骨架

```sh
go run ./tools/scaffold exercise <topic> <homework> <slug>
```

flag 写在位置参数之前。题号由工具分配。没有 `--force`，目标文件已存在就跳过；重跑同一道题会追加下一个题号，slug 写错就删掉重生成。完整用法见 `tools/scaffold/README.md`。

**完成条件**：命令退出 0，目标路径存在。

## 3. 出练习

一道题只验证一个动作或一条结论。

- 题号从 `01` 起，顺序就是学习顺序。题 slug 说这道题验证什么，不写类型名。
- `main.go` 第一行是 `// 题目：`，写两件事：验证什么，具体做什么、打印什么。
- 一道题一份 `main.go`、一个 `func main()`。辅助函数、类型、方法留在同一文件。
- 输出是能核对的具体值，不是只打印 `ok`。
- 中文注释标在非显然处：这一行为什么这样写、这行验证什么。
- 题面写进 `// 题目：`，不另建文件。题与题之间不共享代码。
- 顺序不对就用 `git mv` 改目录名：题与题互不引用，重命名不影响编译。

**完成条件**：每道新题 `go run ./src/homework/<topic>/<homework>/<NN-slug>` 退出 0，输出与题面写的要求对得上；题号从 `01` 起连续。

## 4. 门禁

按 `AGENTS.md` 跑门禁三条。

**完成条件**：门禁三条全过。
