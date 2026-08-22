# BUG_REPRO

## Bug 是什么
审计检索错位：状态过滤按变更前状态（before_state）匹配、动作与操作人过滤改用精确等值、处理器丢弃实体类型与时间范围参数，导致按状态/动作/操作人/时间都筛不到对应审计。

## 如何触发
1. 启动服务（sqlite 内存库）。
2. 提交一个风机方案产生审计事件。
3. `GET /api/v1/audits?status=pending_review` → 空列表。
4. `GET /api/v1/audits?action=fan_scenario` → 空列表。
5. `GET /api/v1/audits?from=<未来时间>` → 返回全量而非空。

## 真实错误信息
无报错；表现为筛选参数不生效、检索结果错位或返回全量。
