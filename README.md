# ai-codeview-example

一个简单的 go-zero 商城 demo，用来产生真实的 panic 日志，供自动修复系统测试。代码里有意保留了一些缺陷，请勿用于生产。

## 使用

```bash
go test ./...                  # 正常请求的测试，应全部通过
go run -buildvcs=true .        # 启动服务，监听 127.0.0.1:8888
scripts/trigger.sh address     # 触发一个用例，日志保存到 logs/address.log
scripts/trigger.sh all         # 触发全部用例
```

运行 `trigger.sh` 前请先停掉已启动的服务，脚本会自己启动并关闭。

用例：`address`、`cart`、`first-item`、`cancel`、`refund`、`setting`、`report`。其中 `report` 会让整个进程退出。

日志里的 `commit` 字段是构建时的 git 提交，修复台靠它找到线上对应的代码：

- 在 git 仓库里 `go build`：自动带上，不用额外设置。
- `go run`：要加 `-buildvcs=true`，否则显示为 `unknown`。
- 构建环境里没有 `.git`（例如 Docker）：`go build -ldflags "-X main.version=$(git rev-parse HEAD)" .`

有未提交的改动时，记录的仍是最近一次提交，行号可能对不上。
