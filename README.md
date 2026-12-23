# ai-codeview-example

一个简单的 go-zero 商城 demo，用来产生真实的 panic 日志，供自动修复系统测试。代码里有意保留了一些缺陷，请勿用于生产。

## 使用

```bash
go test ./...                  # 正常请求的测试，应全部通过
go run .                       # 启动服务，监听 127.0.0.1:8888
scripts/trigger.sh address     # 触发一个用例，日志保存到 logs/address.log
scripts/trigger.sh all         # 触发全部用例
```

运行 `trigger.sh` 前请先停掉已启动的服务，脚本会自己启动并关闭。

用例：`address`、`cart`、`first-item`、`cancel`、`refund`、`setting`、`report`。其中 `report` 会让整个进程退出。

日志里的 `commit` 字段是构建时的 git 提交。仓库还没有提交，或用 `go run` 启动时，显示为 `unknown`。
