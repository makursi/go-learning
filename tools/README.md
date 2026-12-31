# tools/

工具区服务于学习仓库自身，与 `src/` 的内容隔离。用 `go run` 直接跑，不要安装。

## scaffold：按主题生成作业骨架

生成一道题：

```sh
go run ./tools/scaffold exercise 02-concurrency channel swap
```

先预览、再落盘：

```sh
go run ./tools/scaffold exercise --dry-run 02-concurrency channel swap
```

记住这四条：

1. 把 flag 写在位置参数之前。
2. 给主题写全两位编号（`03-functions`）。写漏或写错，报错会告诉你下一个可用编号。
3. 名字用小写 slug：字母、数字、单个连字符。
4. 没有 `--force`：目标文件已存在就 `skip`；`exercise` 每次分配下一个题号，重跑同一道题会追加一道新题，不覆盖旧题。

退出码：`0` 成功或跳过；`1` 读写文件系统失败；`2` 用法或校验失败，且什么都没写。

完整说明见 [scaffold/README.md](scaffold/README.md)。

## 加新工具

保持零第三方依赖：根目录放一个薄 `main`，核心放 `internal/`，测试放 `test/`。动手前先跟用户确认。
