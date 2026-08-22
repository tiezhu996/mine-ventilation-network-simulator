# BUG_REPRO

## Bug 是什么
创建/更新巷道时缺少 `enabled` 字段会触发空指针 panic；同时巷道创建/更新路由缺失工程师角色校验，复核员也能操作。请求 DTO 去掉了 `enabled` 必填校验，服务层对 nil 指针解引用。

## 如何触发
1. 启动服务（sqlite 内存库）。
2. 登录工程师后 `POST /api/v1/edges`（body 不含 enabled）→ panic。
3. `PUT /api/v1/edges/:id`（body 不含 enabled）→ panic。
4. 用复核员账号 `POST /api/v1/edges`（含 enabled）→ 返回 201（应 403）。

## 真实错误信息
```
panic: runtime error: invalid memory address or nil pointer dereference
[signal SIGSEGV: segmentation violation code=0x2 addr=0x0 pc=0x104dab37c]
mine-ventilation-network-simulator/backend/internal/service.(*AirwayEdgeService).Create(...)
    .../internal/service/airway_edge.go:47 +0x10c
```
