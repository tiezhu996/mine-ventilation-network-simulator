# gb-521 执行与验收报告

验收日期：2026-08-22（Asia/Shanghai）

项目：`mine-ventilation-network-simulator`

实现提交：`f8c9914cf5200b27914270e06b3872c509925626`

## 1. 验收范围与端口

- 前端：`http://127.0.0.1:18521`
- 后端：`http://127.0.0.1:19521`
- PostgreSQL：宿主端口 `57521`
- 自包含 runtime smoke：`http://127.0.0.1:20521/healthz`
- Compose 启动命令：`docker compose up -d --build`
- 停止命令：`docker compose down -v --remove-orphans`

验收覆盖提示词要求的通风网络、方案状态流、离线推演、联锁风险、审计、JWT/RBAC、限流、统一错误、PostgreSQL 正式部署和 SQLite 自包含 smoke。系统未实现 PLC、风机、风门或其他现场控制接口，页面持续显示“离线模型、不可直接执行安全指令”的安全边界。

## 2. 规模、构建与测试

2026-08-22 01:42-01:43 执行最终回归：

| 命令 | 结果 |
| --- | --- |
| `go work sync` | 通过 |
| `go build ./backend/...` | 通过 |
| `go vet ./backend/...` | 通过，无诊断 |
| `go test ./backend/...` | 通过；middleware、状态流和确定性推演 service 测试通过 |
| `go test -race ./backend/...` | 通过，未报告数据竞争 |
| `npm --prefix frontend ci --no-audit --no-fund` | 通过，安装 187 个包 |
| `npm --prefix frontend test -- --run` | 通过，1 个测试文件、2 项断言 |
| `npm --prefix frontend run build` | 通过，Vite production bundle 生成成功 |
| `python3 /Users/gaobo/.codex/skills/go-annotation-pipeline/scripts/project_scale.py .` | 通过：3029 行功能 Go 代码、42 个功能 `.go` 文件，带前端页面 |
| `python3 /Users/gaobo/.codex/skills/go-annotation-pipeline/scripts/runtime_smoke.py .` | 通过：SQLite 内存模式启动真实 `cmd/server`，20521 `/healthz` 返回 HTTP 200 |
| `docker compose config --quiet` | 通过，中文父目录下无项目名或配置错误 |

规模口径排除 `*_test.go`、vendor、生成代码和前端代码，实测满足 2500-4200 行、24-42 文件并低于 5000 行。前端构建产生约 1.1 MB 单包性能提示，但不影响类型检查、测试、生产构建或运行；后续可用路由懒加载继续优化。

## 3. Compose 与健康检查

Browser 验收和最终 API 回归前，`docker compose ps --format json` 实测三个长驻服务均为 `running / healthy`：

| 服务 | 容器 | 宿主端口 | 最终运行态 |
| --- | --- | ---: | --- |
| PostgreSQL 16 | `mine-ventilation-network-simulator-db` | 57521 | healthy |
| Go API | `mine-ventilation-network-simulator-backend` | 19521 | healthy |
| React + Nginx | `mine-ventilation-network-simulator-frontend` | 18521 | healthy |

实际探测结果：

- `GET http://127.0.0.1:19521/healthz`：HTTP 200，`status=ok`。
- `GET http://127.0.0.1:19521/readyz`：HTTP 200，`database=ok`、`status=ready`。
- `GET http://127.0.0.1:18521/api/healthz`：HTTP 200，证明 Nginx 保留 `/api` 健康代理语义。

## 4. 真实 API 冒烟

最终回归通过后端地址连续执行 18 项断言，全部通过：

| # | 方法与路径 | 期望 / 实际 | 关键断言 |
| ---: | --- | --- | --- |
| 1 | `GET /api/v1/nodes` | 401 / 401 | 匿名访问返回 `AUTH_REQUIRED` |
| 2 | `POST /api/v1/auth/login` | 200 / 200 | 工程师登录，角色为 `engineer` |
| 3 | `GET /api/v1/nodes?page_size=100` | 200 / 200 | 返回真实节点列表 |
| 4 | `POST /api/v1/nodes` | 201 / 201 | 创建 `API-JCT-1787334193`，返回 id 7 |
| 5 | `POST /api/v1/edges` | 201 / 201 | 创建 `API-AW-1787334193`，返回 id 6 |
| 6 | `GET /api/v1/edges?page_size=100` | 200 / 200 | 返回真实巷道列表 |
| 7 | `POST /api/v1/scenarios` | 201 / 201 | 创建草稿方案 id 4、version 1 |
| 8 | `POST /api/v1/simulations` | 409 / 409 | 未批准方案被拒绝，`SCENARIO_NOT_APPROVED` |
| 9 | `POST /api/v1/scenarios/4/transition` | 200 / 200 | `draft -> pending_review`，version 2 |
| 10 | `POST /api/v1/scenarios/4/transition` | 403 / 403 | 工程师不能批准，`ACCESS_DENIED` |
| 11 | `POST /api/v1/auth/login` | 200 / 200 | 复核员登录，角色为 `reviewer` |
| 12 | `POST /api/v1/scenarios/4/transition` | 200 / 200 | 复核员批准，状态为 `approved` |
| 13 | `POST /api/v1/simulations` | 201 / 201 | 创建运行 id 3；对当前孤立节点输入确定性返回 `invalid_input` 和 1 条风险 |
| 14 | `GET /api/v1/simulations/3` | 200 / 200 | 查询到同一运行，残差为 0 |
| 15 | `POST /api/v1/simulations/3/confirm-risks` | 403 / 403 | 工程师不能确认风险，`ACCESS_DENIED` |
| 16 | `POST /api/v1/simulations/3/confirm-risks` | 200 / 200 | 复核员确认成功，写入确认人和确认时间 |
| 17 | `GET /api/v1/audits?entity_type=simulation_run` | 200 / 200 | 返回 5 条推演审计事件 |
| 18 | `GET /api/v1/network/validate` | 200 / 200 | `valid=false`、1 条孤立节点问题，与 Browser 创建的测试节点一致 |

在创建孤立节点前的上一轮同一脚本也为 18/18：已批准方案运行到 `not_converged`，记录 120 轮、残差 `0.187257` 和 1 条规则证据。Browser 随后故意创建 `QA-ROOT-521` 孤立节点，最终回归正确转为 `invalid_input / AIR-PATH-004`；这是网络校验规则的预期结果，不是接口阻断或随机结果。

## 5. Codex 内置 Browser 验收

仅使用 Codex 内置 Browser 验证，没有调用外部 Chrome、独立 Playwright 或 Computer Use 替代浏览器：

1. 以 `engineer@mine.local` 登录，登录成功后进入受保护工作台。
2. `/network` 真实读取节点和巷道；创建 `QA-ROOT-521` 后列表刷新，孤立节点问题即时出现。
3. `/scenarios` 读取 3 个真实方案并展示状态与权限控制。
4. `/simulations` 启动运行 #2，返回 `invalid_input`，规则表显示 `AIR-PATH-004`、对象、证据值、阈值与处置说明。
5. 退出登录后立即跳转 `/login`；等待 9 秒后日志时间不再增长，未授权轮询不再继续。
6. 以管理员登录，访问 `/interlocks` 查看同一风险证据和人工确认入口；风险确认的角色约束另由 API 第 15、16 项实际验证。
7. 访问 `/audit`，列表包含 Browser 创建节点、启动推演以及此前风险确认的操作者、对象、request ID 与变更摘要。

验收中发现并修复过退出登录后仍停留在受保护页面、轮询继续请求的问题：logout 现在显式 replace 导航到 `/login`，受保护路由同时检查 token 和 user，无用户时隐藏审计入口且 `hasRole` 返回 false。修复前开发日志中保留 42 条未授权轮询错误；修复部署后最后时间固定为 17:36:49，继续等待未产生新错误，当前业务流程无阻断。

截图证据：

- `output/root-browser-simulation.jpg`：推演运行与 `AIR-PATH-004` 证据。
- `output/root-browser-interlocks.jpg`：联锁风险、证据阈值与人工确认入口。
- `output/root-browser-audit.jpg`：不可变审计事件和 request ID。

## 6. 提示词覆盖结论

- 4 个核心实体均贯穿 PostgreSQL、model/dto/repository/service/handler/router 与前端 types/api/store/page。
- 5 个业务页面均调用真实 API；`StatusBadge`、`RiskEvidenceTable`、`ConfirmActionDialog` 跨页复用，`useAuth` 与 `useSimulationPolling` 未复制到页面。
- `ScenarioStatus`、`SimulationStatus` 在数据库 `CHECK`、后端常量/状态机和前端类型/展示中保持一致；完整位置已列入 README。
- 方案条件更新、审批权限、风险确认权限、审计、request ID、恢复和独立限流均有真实链路。
- README 含 Docker 优先启动、测试账号、API、端口、环境变量、枚举位置、算法假设、安全边界、排错和 License。

结论：项目可正常启动，主要交互和接口无阻断流程异常，总体质量与 README 满足提示词要求。

## 8. 企业级复审与修复（2026-08-22）

正式产品名确定为 **VentLock 风网联锁推演台**。修复前发现、影响和处理记录见 `output/enterprise-audit.md`。

本轮完成以下实质修复：

- 补齐 `/network` 的节点和巷道编辑入口，真实调用既有 `PUT /nodes/:id`、`PUT /edges/:id`；巷道编辑透传版本执行乐观锁，保存后刷新列表和拓扑校验。
- 分页 API 捕获网络异常并统一返回 `NETWORK_UNAVAILABLE`。
- 审计持久化边界递归脱敏 password、token、authorization、secret、credential、private key 类字段；非法 JSON 不保留原文。
- 五个业务页面改为路由懒加载，最大生产脚本由约 1.1 MB 降至约 488 kB。
- React Router 升级到 `7.18.2`；通过 npm 官方 registry 执行 `npm audit --omit=dev`，结果为 `found 0 vulnerabilities`。
- README、登录页、侧栏、移动抽屉和 document title 统一为 VentLock 正式名称；移动端交互控件统一不低于 44px。

真实回归结果：

| 检查 | 结果 |
| --- | --- |
| `go build ./backend/...`、`go vet ./backend/...` | 通过 |
| `go test ./backend/...`、`go test -race ./backend/...` | 通过，包含新增审计脱敏测试 |
| `npm test`、`npm run build` | 通过；2 项前端断言通过，路由拆包构建无大包警告 |
| `project_scale.py .` | 通过：3064 行功能 Go 代码、42 个功能 `.go` 文件 |
| `runtime_smoke.py .` | 通过：20521 `/healthz` HTTP 200 |
| Compose | db、backend、frontend 均 healthy；19521 `/healthz`、`/readyz` HTTP 200 |
| 编辑 API | `PUT /nodes/:id` 返回 200、压力更新为 681；`PUT /edges/:id` 返回 200、风速上限更新为 6.1 |
| 内置 Browser 编辑 | `JCT-12` 压力再次更新为 682；`AW-104` 风速上限更新为 6.2；表格即时显示新值 |
| 内置 Browser 审计 | 管理员页出现 `ventilation_node.updated` 与 `airway_edge.updated`，console error 为 0 |
| 路由兼容性 | `/network`、`/scenarios`、`/simulations`、`/interlocks`、`/audit` 均正常加载 |
| 响应式 | 390px、320px 均无 body/document 横向溢出；顶部关键按钮为 44px 高 |

新增截图：

- `output/enterprise-network-edit.jpg`：最终桌面网络数据和编辑入口。
- `output/enterprise-mobile-390.jpg`：390px 移动端布局与顶部操作。
- `output/enterprise-mobile-320.jpg`：320px 最窄回归视图。

企业级代码修复提交为 `a3342a1`。Browser 验收完成后再次执行 `docker compose down -v --remove-orphans`，随后 `docker compose ps` 仅输出空表头；本项目容器、网络和 `mine-ventilation-network-simulator_postgres_data` 卷均已删除，未清理其他项目资源。

## 7. 停服与 Git

2026-08-22 01:45 执行：

```text
docker compose down -v --remove-orphans
docker compose ps --format json
```

本项目三个容器、专用网络和 `mine-ventilation-network-simulator_postgres_data` 卷均已删除；第二条命令输出为空，未清理其他项目资源。

Git 仓库仅初始化在 `gb-521/`，仓库本地身份为 `blueship581 <brysj.hhrhl.g@gmail.com>`。实现提交为 `f8c9914cf5200b27914270e06b3872c509925626`；本报告与三张 Browser 截图在第二个文档提交中记录。
