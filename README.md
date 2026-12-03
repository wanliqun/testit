# 本地待办 CLI

项目目标是提供一个本地命令行工具，支持新增、列出和完成待办事项，并在本地持久化数据。使用范围为单机，无需账号或服务端。

## 构建与使用

在 macOS 上安装 Go 1.22 或更高版本，然后从项目根目录执行。

```sh
go build -o todo ./cmd/todo
./todo add "买牛奶"
./todo list
./todo done 1
./todo list
```

上例假设待办列表最初为空。已有待办时，使用 `list` 显示的实际 ID。列表按创建顺序显示，`[ ]` 表示未完成，`[x]` 表示已完成。macOS 上的数据文件为 `~/Library/Application Support/todo/todos.json`。从其他工作目录使用二进制的绝对路径，也会读写同一份数据。

## 工程入口

- [AI 开发约定](AGENTS.md)
- [工程工作流](docs/workflow.md)
- [文档写作规范](docs/doc-writing-guide.md)
- [当前工作](docs/current.md)
