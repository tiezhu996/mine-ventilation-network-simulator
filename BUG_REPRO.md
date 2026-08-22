# BUG_REPRO

## Bug 是什么
风机方案列表与详情数据串场：仓储层与服务层复用包级缓存结构体与切片底层数组，`Find`/`List`/`Transition` 跨调用返回同一底层存储，前一次调用返回的结果会被后一次调用原地覆盖。

## 如何触发
1. 启动服务（sqlite 内存库）。
2. 创建两个方案 A、B。
3. `GET /api/v1/scenarios/A` 后 `GET /api/v1/scenarios/B`，再读 A 的响应缓存 → A 的名字与状态变成 B 的。
4. 连续两次 `GET /api/v1/scenarios?status=draft` 与 `?status=approved`，第一次的列表内容会被第二次覆盖。

## 真实错误信息
无报错；表现为接口返回的数据被后续请求原地改写（响应体串数据）。
