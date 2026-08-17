# Bug 复现说明

## 提交与分支

- 含 Bug 源码与回归测试提交：`bf31139b6802fa509e36f8b9e4275511598a2cb8`
- `main`：正式含 Bug 交付基线。
- `gold_model_fix`：标准修复分支。
- `test_model_fix`：模型修复分支。

## 复现命令

```sh
go test . -run '^TestRecovery(ReadMissingMetadataDoesNotCreateFiles|KeepsLockAfterOpenFailure)$' -count=1 -v
```

含 Bug 基线上两个测试都会失败：缺失的 `db.pmt`、`index.pmt` 和段元数据被读取时会留下空文件；索引打开失败后，恢复锁会被删除。

## 通过条件

修复后同一专项命令必须通过，且以下命令均退出 0：

```sh
go test ./... -count=1
go vet ./...
go build ./...
```

验证环境为 Linux amd64 与 Linux arm64、Go 1.23.12、`GOTOOLCHAIN=local`、`CGO_ENABLED=0`。模型不得修改任何测试文件。
