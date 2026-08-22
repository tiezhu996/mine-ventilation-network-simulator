# BUG_REPRO

## Bug 是什么
风机方案状态机错位：已批准方案可以被重新提交复核、待复核方案可以直接归档、归档方案可以重新激活；幻影状态 `closed` 也能通过列表筛选；管理员在方案创建与提交流转上被路由丢失。

## 如何触发
1. 启动服务（sqlite 内存库）。
2. 对已批准方案 `POST /api/v1/scenarios/:id/transition`（target_status=pending_review）→ 返回 200 且状态变为 pending_review。
3. 对待复核方案直接 transition 到 archived → 200。
4. `GET /api/v1/scenarios?status=closed` → 200（应 400）。

## 真实错误信息
非法迁移返回 200；幻影状态筛选返回 200 而非 400。
