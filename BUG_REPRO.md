# BUG_REPRO

## Bug 是什么
查询不存在的通风节点返回 500 而不是 404，重复创建相同节点编码返回 500 而不是 409。仓储层用 `%v` 丢失了 `gorm.ErrRecordNotFound`/`ErrDuplicatedKey` 错误链，服务层又绕过统一的错误映射直接返回 Internal。

## 如何触发
1. 启动服务（sqlite 内存库）。
2. 登录后 `GET /api/v1/nodes/999999` → 返回 500。
3. 重复 `POST /api/v1/nodes`（code 使用种子里的 INT-01）→ 返回 500。

## 真实错误信息
```
GET /api/v1/nodes/999999  -> 500 {"error":{"code":"INTERNAL_ERROR","message":"服务暂时无法完成请求"}}
POST /api/v1/nodes 重复编码 -> 500 {"error":{"code":"INTERNAL_ERROR","message":"服务暂时无法完成请求"}}
```
