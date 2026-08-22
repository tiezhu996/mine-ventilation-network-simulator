# BUG_REPRO

## Bug 是什么
登录接口和推演接口共用一个限流额度：限流窗口 key 只取客户端 IP，丢失了 scope；窗口读写不加锁，并发下存在数据竞争；窗口重置阈值误用了 2 倍窗口。登录多试几次后，推演接口会跟着被 429 限流，压测并发时偶发崩溃。

## 如何触发
1. 启动服务（sqlite 内存库即可）。
2. 用同一 IP 连续调用 `POST /api/v1/auth/login` 超过 12 次（含正确与错误密码）。
3. 再调用 `POST /api/v1/simulations` 启动推演 → 返回 429。
4. 用 `-race` 并发打登录接口，可复现 `WARNING: DATA RACE`。

## 真实错误信息
```
WARNING: DATA RACE
Read at 0x00c00001d650 by goroutine 43:
  runtime.mapaccess1_faststr()
  mine-ventilation-network-simulator/backend/internal/router.New.(*RateLimiter).Middleware.func6()
      .../internal/middleware/rate_limit.go:34 +0x74
Previous write at ... by goroutine 44:
  mine-ventilation-network-simulator/backend/internal/router.New.(*RateLimiter).Middleware.func6()
      .../internal/middleware/rate_limit.go:34 +0x74
```
