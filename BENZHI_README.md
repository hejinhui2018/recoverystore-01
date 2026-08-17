# Pogreb 持久化存储验证说明

本仓库基于 Pogreb v0.10.1。项目实现了基于 WAL 的嵌入式键值存储，包含磁盘哈希索引、文件锁、异常恢复、后台同步、压缩和 mmap 文件访问。

当前任务关注崩溃恢复阶段的文件副作用：读取缺失的元数据只能返回错误，不能创建空文件；数据库打开失败后必须保留恢复锁，以便下次启动继续恢复。

## 工具链

- Go 1.23.12
- `GOTOOLCHAIN=local`
- `CGO_ENABLED=0`
- Linux amd64 / arm64

## 标准验证命令

```sh
go test . -run '^TestRecovery(ReadMissingMetadataDoesNotCreateFiles|KeepsLockAfterOpenFailure)$' -count=1 -v
go test ./... -count=1
go vet ./...
go build ./...
```

## Docker 构建

```sh
./build_benzhi_docker.sh linux/amd64
./build_benzhi_docker.sh linux/arm64
```

镜像基于官方 Go 1.23.12 工具链，构建阶段执行 `go build ./...`。两个架构必须使用相同命令完成专项与全量验证。
