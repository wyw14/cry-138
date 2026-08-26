基于 Go 实现的 H2Flow 项目，一款绿氢生产安全联控服务，协调电解、纯化、压缩与储气状态。

服务通过 JSON API 提供设备状态、联锁结果、事件和生产操作。运行时数据写入本地目录，依赖已完整 vendor，可在离线环境构建。

运行方式：

`go run ./cmd/h2flow -addr 127.0.0.1:8080 -data ./runtime-data`
