# BUG_REPRO

## Bug 是什么
配置缺省零值级联：停机超时与登录令牌有效期默认是 0，自动建表与种子数据默认关闭；停机上下文无超时，存在活动请求时 `Shutdown` 永久挂起，发 SIGTERM 停不下来。

## 如何触发
1. 不设置任何相关环境变量启动服务。
2. `config.Load()` 后检查 `ShutdownTimeout`/`JWTTTL` 为 0，`AutoMigrate`/`SeedData` 为 false。
3. 打开一个连接挂着（发送不完整请求），向进程发送 SIGTERM → 进程不退出。

## 真实错误信息
发 SIGTERM 后进程长时间不退；登录后令牌立即过期。
