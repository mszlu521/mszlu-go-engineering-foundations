# Go 工程基础：任务清单

课程末尾源码对照。最终项目位于根目录，各课代码位于 checkpoints。

Go 1.25.7、标准库、无数据库或模型依赖。

```text
go test -count=1 ./...
go vet ./...
go run ./cmd/taskdesk add "复习网络"
go run ./cmd/taskdesk list
```

文件默认 taskdesk.json。TASK_FILE 可选择独立路径，TASK_MAX_TITLE 为1到80码点，TASK_TIMEOUT 为大于0且至多1分钟的时长。同步文件命令不因配置 timeout 自动中断。

一次只运行一个写清单命令。内存/JSON 存储没有跨进程事务。macOS 命令提供兼容写法，未原生运行。
