# Iteration 01 Plan

已确认。[Spec](spec.md) 定义验收条件，[Design](design.md) 记录实现方案。T-01 已通过用户评审。T-02 已通过命令行验证并提交 [PR #1](https://github.com/wanliqun/testit/pull/1)。T-03 本地验收和使用说明已通过用户评审。

1. **T-01 本地存储。** 实现用户应用数据目录下的 JSON 读写、文件锁和原子替换。检查首次读取为空、写入后能重新读取、损坏文件报错且原文件保留，以及两个进程同时新增时记录均保留且 ID 不重复。
2. **T-02 CLI 命令。** 基于 T-01 接入三个子命令并构建 `todo`。用独立进程执行 [Spec](spec.md) 中的 AC-01 至 AC-05，核对列表顺序、状态、错误退出码和数据保留。
3. **T-03 本地验收与使用说明。** 基于 T-02，在 macOS 运行 `go test ./...` 和构建检查，从不同工作目录运行同一个可执行文件并确认它们访问同一份数据。将实测通过的构建和使用命令写入 README。

## T-01 验证记录

- 验证对象为本地 `main` 上未提交的 [存储实现](../../../internal/store/store.go) 和 [测试](../../../internal/store/store_test.go)。当时仓库尚无提交，沙箱禁止写入 `.git/HEAD.lock`，任务分支未创建。
- macOS arm64、Go 1.22.12。执行 `GOCACHE=/tmp/testit-t01-gocache go test -race -v ./...`，三个测试均通过。
- `TestStoreLifecycle` 覆盖初次读取、新增及重新打开、顺序和 ID、重复完成、空白标题和不存在的 ID。`TestCorruptFilePreserved` 验证损坏 JSON 导致读写报错且原文件字节不变。`TestConcurrentProcesses` 验证两个独立子进程新增后两条记录均保留且 ID 唯一。
- 用户已确认 T-01 评审通过。

## T-02 验证记录

- 验证对象为 `main` 工作区中的 [CLI 入口](../../../cmd/todo/main.go)。Git 无法写入任务分支引用，改动保留在工作区供评审。
- macOS arm64、Go 1.22.12。`go test -race -count=1 ./...` 和 `go build -o <临时目录>/todo ./cmd/todo` 通过。
- 在临时用户目录下用独立进程执行构建后的二进制，AC-01 至 AC-05 均通过。首次列表为空，两条记录按创建顺序显示，完成后 ID 和标题保持一致，重复完成成功。空白标题和不存在的 ID 返回非零退出码，JSON 文件字节保持不变。非法 ID、额外参数和缺少命令也返回非零退出码。
## T-03 验证记录

- 使用 [PR #1](https://github.com/wanliqun/testit/pull/1) 的 `bd3d2e4` 作为验收基线。工作区中的 Go 源码、测试和模块声明与该提交逐字节一致。
- macOS arm64、Go 1.22.12。`go test -count=1 ./...` 和 `go build -o todo ./cmd/todo` 通过。
- 用临时用户目录和两个工作目录运行同一二进制。从第一个目录新增事项，第二个目录读到同一条记录并完成它，第一个目录随即读到完成状态。从第二个目录新增另一条事项，第一个目录按创建顺序读到两条记录。
- [README](../../../README.md) 已记录实测构建和使用命令。用户已确认 T-03 评审通过。整轮人工验收待确认。
