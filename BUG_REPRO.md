# BUG_REPRO

## Bug 是什么
巷道更新使用旧版本号时返回 200 成功并带出陈旧数据（应 409 版本冲突），重复巷道编码创建也返回成功但列表找不到。仓储层把 `Transaction` 改成了手写事务，`defer` 内的 `tx.Commit()` 覆盖了业务错误。

## 如何触发
1. 启动服务（sqlite 内存库）。
2. 创建一条巷道后，用错误的 version 调用 `PUT /api/v1/edges/:id` → 返回 200，版本字段未变化。
3. 用与已有巷道相同的编码 `POST /api/v1/edges` → 返回成功，但列表里找不到新记录。

## 真实错误信息
```
PUT /api/v1/edges/1 (version=999) -> 200 旧数据
POST /api/v1/edges 重复编码 -> 200/404（本应 409）
```
