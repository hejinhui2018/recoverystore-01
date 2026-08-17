# Bug 复现说明

## 提交与分支

- `main`：正式含 Bug 交付基线。
- `gold_model_fix`：标准修复分支。
- `test_model_fix`：模型修复分支。

## 复现命令

```sh
go test . -run '^TestRecoveryReadMissingMetadataDoesNotCreateFiles$' -count=1 -v
```

含 Bug 基线上，读取不存在的 `db.pmt`、`index.pmt` 和段元数据会返回错误，但读取路径会先创建带文件头的空元数据文件。失败的只读操作不应改变恢复目录。

## 通过条件

修复后同一专项命令必须通过，且以下命令均退出 0：

```sh
go test ./... -count=1
go vet ./...
go build ./...
```

验证环境为 Linux amd64 与 Linux arm64、Go 1.23.12、`GOTOOLCHAIN=local`、`CGO_ENABLED=0`。模型不得修改任何测试文件。
