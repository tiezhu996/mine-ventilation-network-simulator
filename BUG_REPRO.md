# BUG_REPRO

## Bug 是什么
查询不存在的推演记录时接口返回 200 与 `null`（应 404）；确认不存在推演的风险时对 nil 指针解引用直接 panic。仓储 `Find` 未命中返回 `nil, nil` 零值路径，服务层吞错透传 nil。

## 如何触发
1. 启动服务（sqlite 内存库）。
2. 登录后 `GET /api/v1/simulations/999999` → 200 `{"data": null}`。
3. `POST /api/v1/simulations/999999/confirm-risks` → panic。

## 真实错误信息
```
panic: runtime error: invalid memory address or nil pointer dereference
[signal SIGSEGV: segmentation violation code=0x2 addr=0x10 pc=0x1052b41bc]
mine-ventilation-network-simulator/backend/internal/service.(*SimulationService).ConfirmRisks(...)
    .../internal/service/simulation_run.go:112 +0x5c
```
