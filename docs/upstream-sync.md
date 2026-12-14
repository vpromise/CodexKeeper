# CodexKeeper 上游同步台账

本项目是 `vpromise/CodexKeeper`，上游为 `Willxup/cpa-usage-keeper`。采用选择性适配，仅保留原生 Codex／Claude；审查边界不等于完整合并或全部实现。时间均为 `Asia/Shanghai`。

## 当前检查点

| 项目 | 已核实状态 |
| --- | --- |
| 审查运行时间（工具记录） | 2026-12-14T12:33:42+08:00 |
| 分支与候选基线 | vpromise/CodexKeeper main，`48adf65b55508ea5ee9a19397f88e570c731e7ac`，隔离工作树 |
| 正式发布 | [v2.2.2](https://github.com/Willxup/cpa-usage-keeper/releases/tag/v2.2.2) 直接解析为 `b835dc560e3229ae7718e45231f6a900cbb30e15`，选择性移植 |
| 已审查主分支 | [fddb43f1](https://github.com/Willxup/cpa-usage-keeper/commit/fddb43f1648e8a2383cd19f44f6526fa60ebff1b) |
| 新增范围 | [从上次检查点到 main](https://github.com/Willxup/cpa-usage-keeper/compare/f47829741d6a3b65a95eeab8b4cf257a4614cb8b...fddb43f1648e8a2383cd19f44f6526fa60ebff1b) 共 138 个提交，315 个差异文件。正式版新增 122 个提交，另有上次已看过、现已发布的 #755 两个提交。未发布 16 个提交 |
| 结果 | 适配 #755、#757、#764 的部分改动。新增可选的本机脱敏快照。原有 13 个决定按上次复评结论执行，本轮无新增待决上游选择 |

## 本地增量 · 统一登录

基于 `0dad6d0a` 增加可选的单站点登录。服务端区分管理员和客户两套密码，拒绝同时匹配的配置。管理员会话绑定网关，客户沿用只读接口与脱敏。原监听器在此模式仅保留健康检查。未改变上游审查边界或采集、统计口径。

- Node 26.8.1、Go 1.27.4、macOS arm64，启用 CGO。前端构建、lint、类型检查和 1,320 项测试通过。浏览器模拟验证两种角色、六页只读数据、注销、双标签页与重新登录。修正中文浏览器登录管理员后默认语言不一致的问题。
- `go test -mod=readonly -count=1 ./cmd/... ./internal/...` 通过 2,610 项，macOS 跳过依赖 Linux 的日志文件描述符测试。沿用上次七组递归包的 `-race`，通过 1,678 项。
- 沿用下文清单口径。源码 SHA-256 为 `9402f4bee5b46477ef0f60f802ac2f2c566f25de124afa495a24a9cefef3aaa9`，嵌入资源清单为 `0125aab6dbaca88ae07399825c0e5efd0a643120c758976650980e0a9b96e511`。

## 本地增量 · 只读站网页登录

基于 `94db3d49` 复用原版密码表单，独立的客户会话支持退出和过期，移除交互只读站的跨站导航和域名数据。管理员会话与静态快照功能保持独立。上游审查边界未动。

- Node 26.8.1、Go 1.27.4、macOS arm64、CGO 开启。`npm --prefix web run build`、`lint`、`typecheck` 及设置 `NODE_OPTIONS=--no-experimental-webstorage` 后的 1,319 项前端测试均通过。模拟服务配合浏览器验证了两种屏宽、错误密码、登录、六页只读访问、登出与旧会话失效。
- `go test -mod=readonly -count=1 ./cmd/... ./internal/...` 通过 2,607 项，日志文件描述符测试依赖 Linux，在 macOS 跳过。auth、api、repository、quota、board、config、app 递归包组 `-race` 测试通过 1,675 项。
- 沿用下文的清单口径。源码 SHA-256 为 `16116e02df4107a66ee22050698863e07e102e387586b2d1e649e6890eb4f747`，嵌入资源清单为 `5b67bad4952f3a63b2d83418fe0f6cc0bed5bec033dd06df9f218b384daacdb5`。

## 本地增量 · 交互只读站

基于 `afe61e01` 复用原版界面，客户监听器单独注册只读查询，账号脱敏，额度只读缓存。原管理端和可选的静态快照保留。上游审查边界维持不变。

- `npm --prefix web run build`、`lint`、`typecheck` 及 1,318 项前端测试通过。模拟数据验证六个页面及凭证详情三个标签。
- 开启 CGO 的 `go test -mod=readonly -count=1 ./cmd/... ./internal/...` 通过 2,606 项。macOS 跳过依赖 Linux 文件描述符的一项日志测试。API、仓储、额度、看板、配置及应用包的竞态检测通过 1,652 项。
- 源码清单 SHA-256 为 `9c3b20088e528b056f3df423ee7384595e47432c41ba91cde4a41c2bffe1d5e4`，嵌入资源清单为 `ef2b63001656e47bb9dcd6ba57d61e6d6793ff2b384b6f2e18076a3fbcae9e0c`。按相对路径排序，以路径和文件 SHA-256 组成紧凑 JSON 对象。源码范围为 cmd、internal、assets、web 内的受控文件与根目录的 go.mod、go.sum、Makefile、Dockerfile。

## 上轮检查点存档

| 项目 | 已核实状态 |
| --- | --- |
| 本次检查时间 | 2026-12-06 05:13:11 +08:00 |
| 发布目标 | https://github.com/vpromise/CodexKeeper 的 main，origin fetch/push 均为此地址 |
| 本次隔离候选基线 | `b951d7374a51acf9de54fd66e2e72aa28b2c1e9b`；开始时本地／远端 main 相同、clean，无无关本地提交 |
| 最新正式发布／选择性集成边界 | [v2.2.1](https://github.com/Willxup/cpa-usage-keeper/releases/tag/v2.2.1)，tag commit `ee142df20b04b90d5acf7749e1eff02f932e1113`，2026-12-04 19:02:50 +08:00；不是完整合并 |
| 本次完整新增范围 | [`fdbce58d..f4782974`](https://github.com/Willxup/cpa-usage-keeper/compare/fdbce58d2701905ec6f79f56b305137f2c6c9b17...f47829741d6a3b65a95eeab8b4cf257a4614cb8b)：45 提交／9 主线 PR／107 最终差异文件 |
| 稳定版／未发布范围 | v2.2.0 至 v2.2.1 共 43 提交／8 PR／101 文件；v2.2.1 后 #755 为 2 提交，未集成 |
| 主分支已审查检查点 | `f47829741d6a3b65a95eeab8b4cf257a4614cb8b`；覆盖不等于全部实现 |
| 本次实际改动 | #747 原生请求头；#749 既有重置确认框窄屏和焦点子集；#754 默认关闭的 Key 明文隐藏；无 schema／统计口径改变 |
| 待确认事项 | 原 13 项均延续，无新增；具体范围、收益风险与回退见 12-01 全部待确认小节 |

Releases／main／tag Git ref API 与独立 fetch 一致；v2.2.1 tag 直接指向 commit，没有使用 target_commitish，中间无其他正式版。审查 refs 为 `refs/upstream-sync/cpa/main` 和 `refs/upstream-sync/cpa/releases/v2.2.1`。本次 fetch 疏漏未加 `--no-tags`，自动附带的新增本地 tags 已按本次输出清除（最终 tags 列表为空）；没有改动远端 tags，后续 fetch 显式禁用 tags。当前决定以 2026-12-06 小节为准。

## 有来源说明的历史基线

运行前没有 `docs/upstream-sync.md`。以下为历史选择性集成证据，本次没有重新逐提交审计全部早期历史，也没有追认未执行的历史测试。

- [`f7ea9f75b56abb904d7dbedbcb19f3158928fde5`](https://github.com/vpromise/CodexKeeper/commit/f7ea9f75b56abb904d7dbedbcb19f3158928fde5) 建立原生 Codex／Claude 精简范围。`internal/providers/providers.go` 当前只认可这两家，显式不支持的 provider 不因模型或 executor 名称被改认；provider 缺失时仅允许已知原生 executor。
- [`012609760c426382cec70015dabc043b4718779b`](https://github.com/vpromise/CodexKeeper/commit/012609760c426382cec70015dabc043b4718779b) 的提交、两份 README 和实际实现共同支持“相关更新选择性适配至 v1.15.10”。它没有把 v1.15.10 的全部 ancestry 合并到 fork。
- 历史审查聊天（`01a11995-5112-7353-97e7-88db16164f42`）记载 v1.15.7 `dab6760c66c80b3d32a7b649cfcfe3bf1d7ee4a1` 至 v1.15.10 的 23 项主线审查；用户随后要求“按你的分析开始实施同步更新和修复”。这只是继承的审查／授权证据，本次新完成的完整审查范围见上表。

| 历史来源 | 当前实现证据及保留的选择 |
| --- | --- |
| [#577](https://github.com/Willxup/cpa-usage-keeper/pull/577)、[#583](https://github.com/Willxup/cpa-usage-keeper/pull/583) | `internal/quota/codex.go`、订阅到期并发测试、`internal/repository/usage_identities.go` 和 metadata diff 测试；保留到期日期防旧快照覆盖、别名／统计字段与原生 provider 范围 |
| [#584](https://github.com/Willxup/cpa-usage-keeper/pull/584)、[#593](https://github.com/Willxup/cpa-usage-keeper/pull/593)、[#587](https://github.com/Willxup/cpa-usage-keeper/pull/587)、[#611](https://github.com/Willxup/cpa-usage-keeper/pull/611) | Claude 5h／7d 历史、部分窗口合并、Max 5x／20x 标识，以及已更新的 Codex／Claude 请求头均在当前 quota 实现和测试中；本次不再次改变客户端指纹 |
| [#575](https://github.com/Willxup/cpa-usage-keeper/pull/575)、[#581](https://github.com/Willxup/cpa-usage-keeper/pull/581)、[#582](https://github.com/Willxup/cpa-usage-keeper/pull/582)、[#602](https://github.com/Willxup/cpa-usage-keeper/pull/602) | 统一编辑、焦点恢复、原生筛选 URL 已在 credentials 中；优先级仅限认证文件，API Key 只提供别名／启停。CodexProxy API Key PATCH 无 `priority`，此限制继续保留，非待批准的跨项目扩展 |
| [#578](https://github.com/Willxup/cpa-usage-keeper/pull/578)、[#579](https://github.com/Willxup/cpa-usage-keeper/pull/579)、[#580](https://github.com/Willxup/cpa-usage-keeper/pull/580)、[#585](https://github.com/Willxup/cpa-usage-keeper/pull/585) | 已有堆叠趋势、Top5／Others 色带、`latency_scatter` 和 1000 点采样优化；本地采样迁移保留备份、事务、计数／最大值／sketch，不能以整文件覆盖丢掉保护 |
| [#573](https://github.com/Willxup/cpa-usage-keeper/pull/573) | `internal/service/redis_usage.go` 已校验 `resolved_client_ip`，不合法时退回 `client_ip`；当前 CodexProxy 队列尚无该字段，属于已有兼容性预留，并未自行信任 X-Forwarded-For |
| [#603](https://github.com/Willxup/cpa-usage-keeper/pull/603)、[#613](https://github.com/Willxup/cpa-usage-keeper/pull/613) | 归档期限能力已实现，默认 `0` 永久保留；只有至少 90 的配置启用归档删除。Claude reset grant 必须显式选择确认，不自动重试结果不明的兑换。本次没有改变保留配置或消费权益 |
| [#574](https://github.com/Willxup/cpa-usage-keeper/pull/574)、[#592](https://github.com/Willxup/cpa-usage-keeper/pull/592)、[#604](https://github.com/Willxup/cpa-usage-keeper/pull/604)、[#612](https://github.com/Willxup/cpa-usage-keeper/pull/612) | 当前有标题／徽标修复、Alpine 3.24 runtime、构建上下文排除与虚拟时间聚合防抖测试；本次未调整 Docker 或调度逻辑 |
| [#609](https://github.com/Willxup/cpa-usage-keeper/pull/609)、[#589](https://github.com/Willxup/cpa-usage-keeper/pull/589) | 国际 Kimi 整体排除；上游完整部署方案、非原生界面／截图不覆盖本地 README。社区排行、用户登录、非原生凭证及旧采集降级继续排除 |

以上具体方案已落实在当前代码和历史 README。未发现需要承接的 Keeper 未提交适配或未完成的明确批准事项；同聊天中的 CodexProxy 冷却／插件决策不属于 Keeper 台账。

历史聊天还报告 `01260976` 曾在 dmit／dmit2／bawg 部署并保留备份／回滚资料；本次没有连接服务器，未独立核实这些历史运行状态，不把此次台账推送视作部署。

## 2026-10-10 新范围的逐项决策

审阅了完整提交列表、实体／解析／迁移／归档／benchmark 列契约、共享 quota hooks、native callers、xAI 条件路径，以及相应 PR 理由和新增回归。合并提交与原始提交成组去重；此范围没有 revert。下表列出全部 7 个 SHA，避免把功能分支提交与 merge 重复计算为新功能。

| 上游 SHA／PR | 分类、当前行为、依赖与证据 | 本次决定及重新评估条件 |
| --- | --- | --- |
| [`5853b7ee2079f63f123fae84b1e1c796e68b4a60`](https://github.com/Willxup/cpa-usage-keeper/commit/5853b7ee2079f63f123fae84b1e1c796e68b4a60)、[`6c3b7d71a84f41b3e6a5567987dc94fc10a96d81`](https://github.com/Willxup/cpa-usage-keeper/commit/6c3b7d71a84f41b3e6a5567987dc94fc10a96d81)、merge [`2c09d65d6a90b1dc9802fe7b26704a1d95d0c909`](https://github.com/Willxup/cpa-usage-keeper/commit/2c09d65d6a90b1dc9802fe7b26704a1d95d0c909)；[#619](https://github.com/Willxup/cpa-usage-keeper/pull/619) | **适用，延期至正式发布。** 当前 `useCredentialsTabData.ts` 的 `staleFailedState` 会在存在旧 quota 时压制刷新失败；当前缓存与手动刷新分开存储。上游合并为同一快照、用 revision／working 集合防迟到缓存覆盖，并清理离页缓存错误。需成组适配 `useQuotaCache`、`useQuotaRefreshTasks`、tab wiring 和 recovery 测试；`6c3b7d71` 为依赖的离页修正。无新后端接口或刷新频率变化，原生两家均受益 | 尚未正式发布，按默认稳定版策略本次不移植。正式发布后重新核对最新 follow-up、为现有原生 hooks 适配错误／恢复／换页／缓存竞态测试。收益是可靠显示认证失败；风险是任务状态和缓存清理回归。没有待批准的 provider、统计或架构变化 |
| [`08ec76afd994bd67d6493c5241a87167b807f692`](https://github.com/Willxup/cpa-usage-keeper/commit/08ec76afd994bd67d6493c5241a87167b807f692)、merge [`41a9b90cfcee50ea5a43f6ad9cfb25ac4d5f1bd0`](https://github.com/Willxup/cpa-usage-keeper/commit/41a9b90cfcee50ea5a43f6ad9cfb25ac4d5f1bd0)；[#623](https://github.com/Willxup/cpa-usage-keeper/pull/623) | **原生路径可适用，延期。** Keeper 当前仅解析已有请求／会话字段，未保存 `execution_id`、`trace_id`、`node_kind`、`is_fork`、`is_compaction`。上游为 hot/archive 增加 nullable 列，更新 storage columns、解析、migration 注册及 benchmark 参数；旧行保留 NULL、false 保留为 false，不改变 event identity、token、聚合或 retention。显示／导出未在此 patch 中完成。当前 CodexProxy `internal/redisqueue/plugin.go` 的 JSON 序列化未输出这 5 个字段，所以现在添加列不会给实际采集带来新元数据 | 未发布且实际生产者无字段，延期到正式发布并核实对应 CodexProxy 输出后再评估。只考虑兼容性增列与保存已经提供的可选字段；不跨项目修改生产者、不补造历史、不更改去重／费用定义。后续必须验证旧／部分 schema、索引和 trigger 保留、hot/archive/replay、UTC／上海时区和同 request 的多个事件；采用旧库备份及回退评估。单纯可选字段保存与兼容性增列不自动构成需要用户批准的破坏性迁移 |
| [`51071027b28f00f4782d4bd508d2a55f8a662553`](https://github.com/Willxup/cpa-usage-keeper/commit/51071027b28f00f4782d4bd508d2a55f8a662553)、merge [`778b5f8e7196f3fb1eae8f11b63f51de33ea80ed`](https://github.com/Willxup/cpa-usage-keeper/commit/778b5f8e7196f3fb1eae8f11b63f51de33ea80ed)；[#625](https://github.com/Willxup/cpa-usage-keeper/pull/625) | **排除。** xAI 产品百分比改为共享周额度明细，旧产品行不参与耗尽判断，新增 `usageBreakdown` 与 tooltip。当前无 xAI provider／quota registry／凭证。虽触及共享 `QuotaRow`、`PortalTooltip`、native 共用 quota panel，但新增分支仅在 `usageBreakdown` 有值时运行，当前 Codex／Claude 正常响应无该字段。共享 helper 的变动没有独立的原生修复 | 精简范围内永久排除此功能与仅服务它的共享类型／tooltip 改动；不恢复 xAI。只有用户另行修改 provider 范围或后续出现原生 usage breakdown 的具体需求，才重新评估，不把整包 patch 自动引入 |

## 2026-10-10 CodexProxy 兼容性核实（历史）

只读检查 `/Users/vpromisex/Files/Code/RPCodex/CodexProxy`，HEAD 为 `2663a7456ca284d9d05daf8963dd66bf2cd8bd42`，工作区干净。本次没有修改、fetch 或推送 CodexProxy。

- `internal/api/redis_queue_protocol.go` 支持 `AUTH`、`SUBSCRIBE usage`、`LPOP usage`，与 Keeper `internal/cpa/endpoints.go` 一致；当前单采集器、先订阅后补收、失败重试既有批次等行为未变。
- `internal/redisqueue/plugin.go` 输出 native provider／executor、token breakdown、请求头及请求 ID；Claude `response_headers` 通道和现有 accounting 输入继续可用，但上述五个执行／节点字段和 `resolved_client_ip` 未包含在队列 JSON 中。
- `internal/api/server_management.go` 保留 `api-call`、`reset-quota`、Codex／Claude key 路由、`auth-files/fields`。`config_lists.go` 的两家 API Key PATCH 仍无 `priority`，现有认证文件独享优先级编辑限制仍正确。
- 结论为当前本地源码契约兼容；没有把源码核对称作服务器端到端验证，没有读取线上配置或调用真实管理写接口。

## 2026-10-10 验证与输入身份（历史）

本次发布只增加文档；为首次运行检验工作流，额外对未改变的应用基线实际执行完整本地前后端验证。所有测试使用现有临时 SQLite／mock fixtures；隔离 worktree 无生产 `.env`、数据库或备份，不连接真实采集队列，不写真实凭据、不使用额度重置券。

环境：macOS／darwin arm64，Go `1.27.1`（模块要求 1.26），Node `26.8.1`，npm `11.19.0`，Apple clang `21.0.0`，`CGO_ENABLED=1`。因现有 README 记载的 Node 26 localStorage／happy-dom 冲突，Vitest 使用 `--no-experimental-webstorage`；没有跳过 Vitest 或修改测试断言。

| 实际命令 | 退出码／结果 |
| --- | --- |
| `npm --prefix web ci` | 0，使用 checked-in lockfile，239 个依赖包；未升级依赖。npm audit 提示 8 项既有漏洞（2 moderate／4 high／2 critical），本次没有进行依赖修复或完整漏洞研判 |
| `NODE_OPTIONS=--no-experimental-webstorage npm --prefix web run test -- --reporter=json --outputFile=<本次 work>/keeper-vitest.json` | 0，155 个文件，1186 tests passed，0 failed／pending |
| `npm --prefix web run lint` | 0 |
| `npm --prefix web run typecheck` | 0；这不能替代对测试文件的 Vitest 执行 |
| `npm --prefix web run build` | 0，真实候选前端 208 modules；产生 HTML、CSS、JS；有既有 >500 kB chunk 提示，未改构建设置 |
| `CGO_ENABLED=1 TZ=Asia/Shanghai go test -count=1 -json ./cmd/... ./internal/...` | 0，67 个包中 29 个有测试包通过、38 个无测试包；2417 tests/subtests passed，0 failed，1 项现有平台 skip；没有复用 cached 结果 |
| `CGO_ENABLED=1 go build -o <本次临时目录>/cpa-usage-keeper ./cmd/server` | 0，使用上述真实 `web/dist`，非占位前端、非 CGO-disabled 构建 |
| `<本次临时目录>/cpa-usage-keeper --version` | 0，输出 `dev`；只验证可执行文件启动，不加载服务配置 |
| `git diff --check`、显式暂存文档与发布历史检查 | 发布前执行，拒绝无关源代码、build 产物或 user 改动进入提交 |

Go test 内唯一跳过项是 `internal/logging/test.TestDedicatedErrorMaintenanceClosesStaleDailyFile`：该现有测试依赖 `/proc/self/fd`，macOS 不提供。SQLite、migration、archive、quota、native provider、inbox mock tests 均包含于实际后端检查。没有为本轮添加测试排除。

构建删除了 tracked `web/dist/.gitkeep`；已原样恢复该空文件，并在最终 assets 状态下重新执行 Go 全套测试及构建。没有将该构建副作用提交。最终应用源码与测试对应基线 tree `afd82fb4c241b807415c934fdc1f781b15989989`；唯一拟发布差异为本文件。

本次保留的验证 manifest 为 `<本次 work>/keeper-validation-manifest.json`（本次 work：`/Users/vpromisex/Files/Codex/2026-10-10/new-chat/work`），逐文件列出 1061 个源码／测试／依赖锁／构建配置输入和 4 个 embed 文件 SHA-256。源码 manifest digest：`ad58b222c8cf00ae69203b40c3f374d877bf56efa95ad45eaecd2c9b40c88933`；assets manifest digest：`1daa24dacbf6bea057c015c6abd0e4b25cee72e32c1fe3ff88d445b14f347817`。二者按 path 排序后以紧凑 JSON 编码并做 SHA-256，不含环境文件、runtime 数据或缓存。

| 嵌入文件 | SHA-256 |
| --- | --- |
| `web/dist/.gitkeep` | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` |
| `web/dist/index.html` | `299d069bc9a5fbc69554c32986b91b03543d0ad24bdd679c24b2b05d115cea50` |
| `web/dist/assets/index-6LjvyvW3.css` | `74a9df69009b44a3ff8d8543b7ab62d6f56504512aae0f6866235bd8d03a505b` |
| `web/dist/assets/index-BhmepEaZ.js` | `fd691eddb00a01300687e754f2533f65df5f2b91c727b57495b1fc37146db95f` |

未覆盖：Linux／Windows runtime、该 `/proc` 日志检查、Docker build（未改容器相关输入）、race（无并发代码修改）、浏览器视觉交互（无 UI 修改）、线上端到端／真实账号／真实额度重置，以及未采纳 patch 的集成验证。没有以历史测试代替此次执行；历史 deployment 状态也未验证。

## 2026-10-10 发布与运行状态（历史）

- 仓库锁为 resolved common Git directory 下 `codexkeeper-upstream-sync.lock`，由本次长生命周期进程持有，记录 host、PID、run ID、上海时区时间与隔离 worktree。开始时没有其他 Keeper 同步活跃聊天或既有锁；用户 checkout 无未提交改动、无远端以外本地提交。
- 本次使用独立分支 `sync/keeper-20261010` 和 disposable worktree；未 stash、reset、clean 用户 checkout，没有导入上游发布历史。
- 当前 workflow 定义中，main push 仅触发 CI；二进制／镜像发布由版本 tags 或手动 dispatch 触发。本次只正常推送台账文档，不创建 tag／Release，不 dispatch、不改 workflow 或仓库策略。
- 开始时 `01260976` 的 GitHub Actions run 查询为 0；不能把“CI workflow active”视作已通过。此次文档提交后的远端 SHA、check-runs、status 与 Actions 查询结果在当次运行报告记录，避免为自引用 SHA 创建循环台账提交。
- 本次没有服务器访问或部署。推送台账不会更新运行中的 Keeper 服务。

## 后续运行规则与待确认事项

后续检查新正式版、上游 main 和本表延期项；即使主分支 checkpoint 已推进，也必须重新处理 #619／#623，直到实现或形成新的有依据决定。没有新值得采纳的内容时，不创建空提交或仅更新时间的提交。

2026-10-10 时无待确认事项；当时 #619／#623 等待正式发布，xAI／Kimi 等为范围外排除。后续正式发布与当前待确认事项以以下运行记录为准，不把这些历史延期判断误当作已完成。

## 2026-10-18：选择性适配 v1.15.11

### 仓库、覆盖范围与独立批次

本轮开始时 Keeper 为干净 main，无无关本地提交、未提交改动、既有同步锁或另一项活跃 Keeper 同步。读取了最新 skill、三份 references、两份 README、完整台账；路径上的各层及仓库内未发现适用 AGENTS.md。另一项 CodexProxy 同步聊天活跃，但属于不同仓库，本轮只读核实其接口。

由长生命周期 PID 9749 持有 common Git directory 下的原子 lock，run ID `keeper-20261018-01a1242c`，host `Wills-Mac-Studio.local`，开始于 05:04:51 +08:00。在 `sync/keeper-20261018` 的 disposable worktree 实施，基线为 `ca727641`。没有将上游 ancestry 合并进 fork，也没有借用 CodexProxy 的发布授权。

完整范围为 v1.15.10 `b3592bff` 至上游 main `aa6056bf`，23 个实际提交；其中 v1.15.11 正式版包含 16 个，之后未发布 7 个。相对台账旧检查点 `778b5f8e`，本轮新增审查 16 个，并重新评估此前 7 个提交。所有 merge 与其功能分支去重，合并后的差异也已核实；本范围没有 revert。以下十项逻辑变化覆盖全部范围：

| 来源与提交 | 决策、依赖及本地行为 |
| --- | --- |
| [#619](https://github.com/Willxup/cpa-usage-keeper/pull/619)：`5853b7ee2079f63f123fae84b1e1c796e68b4a60`、`6c3b7d71a84f41b3e6a5567987dc94fc10a96d81`、merge `2c09d65d6a90b1dc9802fe7b26704a1d95d0c909` | **已适配，解除等待正式发布。** 统一 quota 数据与任务状态，以 revision 防迟到缓存覆盖手动刷新，清理离页的缓存来源错误；保留任务、瞬时错误与成功快照的不同生命周期。保持一分钟轮询和本地 Claude reset、认证文件独享 priority 边界。原 helper 的旧快照压制错误断言改为失败可见断言，并以 26 项实际 hook／panel 回归覆盖错误、恢复、换页、缓存缺项和竞态 |
| [#623](https://github.com/Willxup/cpa-usage-keeper/pull/623)：`08ec76afd994bd67d6493c5241a87167b807f692`、merge `41a9b90cfcee50ea5a43f6ad9cfb25ac4d5f1bd0` | **仍延期，正式版条件已满足，生产者条件未满足。** 当前 CodexProxy 队列不输出 execution／trace／node／fork／compaction 字段；本轮无收益的增列不入批次。实体、storage columns、归档／replay、benchmark、nullable 幂等迁移与 false／NULL 语义须成组适配，不能只复制 decoder。等待实际支持字段后重新评估，不补造历史，不改变去重／费用 |
| [#625](https://github.com/Willxup/cpa-usage-keeper/pull/625)：`51071027b28f00f4782d4bd508d2a55f8a662553`、merge `778b5f8e7196f3fb1eae8f11b63f51de33ea80ed` | **继续排除。** xAI shared weekly product breakdown 无原生 quota caller；共享类型、tooltip 的新增分支也只服务该字段。保留当前 Codex／Claude registry，不引入 xAI 专属 UI 或 usageBreakdown |
| [#630](https://github.com/Willxup/cpa-usage-keeper/pull/630)：`d51aaa776ee0edf51bd05aa641e6fa9240901935`、merge `2cb53b46deb4fc06cc6b8182676101f5285ade48` | **待确认，未纳入代码。** 上游把分布图桌面 300→240 px、移动 250→200 px，去掉独立日期行与图例，把汇总条目改为曲线开关；同时改变点击时 tooltip 生命周期。属于可选布局／交互方案而非必要数据修复，与独立四项无依赖。具体选择见下文 |
| [#631](https://github.com/Willxup/cpa-usage-keeper/pull/631)：`2956fd9533d025a9f22a6c155b505edc8a612667`、notice `c4d67f5214e10d2e057de841712ff2683712677f`、merge `9baffb0add6003adbab7ed84d5f7ac3f1003313c` | **已适配到现有请求表和凭证请求历史。** 流式图标依赖明确 `stream=true`；false／缺失显示非流式／未知，绝不从 SSE／WS 文本推断。可聚焦 tooltip 展示原始完整端点，Effort 仅在凭证详情中显示，虚拟行卸载清除 tooltip。附带 Microsoft Fluent 图标 MIT notice，并验证 public→dist→Go embed 一致；未恢复用户视图或改变页面整体布局 |
| [#632](https://github.com/Willxup/cpa-usage-keeper/pull/632)：`5564099e690d5d97862d7dc310d2834e125d2747`、merge `1b9875f0758c22fc63b960289c2a7d34c5bb060b` | **已适配。** 在 User-Agent 截断文本旁增加复制完整值及成功／失败反馈，缺失值不显示按钮；抽取现有日志复制 helper，保留 HTTP textarea fallback 与焦点恢复。与 #631 共用请求卡，但语义独立；对应客户端 metadata 和既有日志复制测试均通过 |
| [#637](https://github.com/Willxup/cpa-usage-keeper/pull/637)：`d967a44b53cb26e685e9b99553c16d5ff68d266d`、merge `71a41cc2d1cce8d75b42473adf31f2616ad8085e` | **按原生 handler 适配。** 明细全零且报有非零 Total、未发生负数裁剪时，保留 Total。合成 2120-token 图片事件证实此前入库为 0，修复后事件和 Overview 保留 2120，已配置单价时成本仍为 0，不补造输入／输出、不回填历史。负数损坏规则、cached-only 本地兼容规则继续保留；处理器测试只覆盖三种已支持的 Codex executor，不恢复 xAI／Meta registry |
| [#640](https://github.com/Willxup/cpa-usage-keeper/pull/640)：`adabf45b52fb6da39ed1a76c2baaf36499c7323d`、merge `8c5ab2e6458286c475fc137a72d075a389481a8d` | **未发布，排除。** 为上游仓库增加 Star History 外部图表，与本项目原生能力无关，不覆盖 fork README 或增加外部图表请求 |
| [#641](https://github.com/Willxup/cpa-usage-keeper/pull/641)：`6d6e69aa1bcee4a1040061dce13276238a5ee95e`、merge `6b8e33c2476d6cbb8818ec653331979824681cc3` | **未发布，随 #640 排除。** 只改变 Star History 的 timeline/date 参数，依赖未采纳的图表，无独立原生修复 |
| [#644](https://github.com/Willxup/cpa-usage-keeper/pull/644)：`a4696c80651e97cbcb2103080489a6fc70715fd8`、`6e4cef80c742333312640a62b41a73cb3c5dcf02`、merge `aa6056bf34667f28549691ef893d75a6fc0d47de` | **未发布且与当前协议不兼容，延期。** 改为强制 execution_id，缺少 request_id 时用它作 event_key；同时按短事务扫描 hot/archive 回填空 event_key、将旧 request-ID 错误 inbox 重新排队。当前生产者不提供 execution_id，整包移植会拒绝现有原生消息。需要 #623、实际生产者支持、保留旧消息兼容的明确方案，以及迁移／重放防重复和回滚评估后才有采用条件。当前维持 request_id 协议，不执行历史恢复，不把发布或用户沉默当作允许修改协议／历史的授权 |

### 当前 CodexProxy 源码契约

只读检查当前 `codex/user-provider-isolation`，HEAD `605896e1b7a3637665d31e1df93adf8ecdcc67fa`，工作区干净。接口快照中 `internal/redisqueue/plugin.go` blob `d91c8a2820cdea5a5212b1bb431d7effe25a8a18`，仍输出 request_id、provider／executor、token breakdown、response_headers，未输出 #623 五字段、resolved_client_ip 或 stream。实际缺失 stream 的记录在新 UI 中保持“未知”；预览中的 true／false 为合成数据，不代表线上已支持该字段。

AUTH／SUBSCRIBE usage／LPOP usage 及 api-call、reset-quota、auth-files/fields 路由仍可对齐。两家 API Key PATCH 仍无 priority，本地 `setAuthFilePriority` 及认证文件专用写入边界已保留，未被上游的泛化 `setCredentialPriority` 恢复。没有加载 CodexProxy 配置、访问生产接口或修改该仓库。

### 实际验证及输入身份

环境为 Go 1.27.1／Node 26.8.1／npm 11.19.0、darwin arm64，所有 Go 检查显式 `CGO_ENABLED=1`。隔离 worktree 无生产环境文件和数据库。两项实质 bug 均先复现后修复：Total-only 的三种 Codex executor 和 SQLite 入库回归先失败；quota helper 的旧快照压制失败先复现，再通过真实 hooks 的完整 recovery 场景确认修复。没有为发布改变负数保护或隐藏失败。

| 检查 | 实际结果 |
| --- | --- |
| `npm --prefix web ci` | exit 0，使用原 lockfile，未升级依赖；仍提示既有 8 项 audit 问题（2 moderate、4 high、2 critical），本轮未进行安全研判或依赖修复 |
| 定向 Vitest（quota recovery／wiring／reset、请求 cell、UA、凭证请求历史） | exit 0，6 文件／97 tests；其中 recovery 26、request cell 22 |
| `NODE_OPTIONS=--no-experimental-webstorage npm --prefix web run test -- --reporter=json --outputFile=<work>/keeper-vitest-20261018.json` | exit 0，157 文件、1237 tests passed、0 failed／pending；沿用已验证的 Node 26 happy-dom 调整 |
| `npm --prefix web run lint`、`npm --prefix web run typecheck` | 均 exit 0 |
| `npm --prefix web run build` | exit 0，212 modules，真实候选 HTML／CSS／JS 与 notice；已有大 chunk 提示未隐藏 |
| `CGO_ENABLED=1 TZ=Asia/Shanghai go test -count=1 -json ./cmd/... ./internal/...` | exit 0，29 个有测试包，2429 tests/subtests passed、0 failed；无 cached 结果，1 项现有 `/proc/self/fd` 日志测试在 macOS skip |
| `CGO_ENABLED=1 TZ=Asia/Shanghai go test -race -count=1 -json ./internal/service/tokenprocessor/... ./internal/service/... -run 'TestResponses\|TestProcessRedisUsageInboxPreservesImageTotalOnlyUsage\|TestUsageIngestionKeepsOnlyNativeProviders'` | exit 0，15 tests/subtests passed、0 failed／skip，无 cached 结果；为定向检查，不声称全量 race |
| `CGO_ENABLED=1 go build -o <temporary>/cpa-usage-keeper ./cmd/server`，随后 `--version` | 均 exit 0，输出 dev；编译前已真实构建前端并原样恢复空 `.gitkeep`，使用最终 embed 输入 |
| public／dist notice `cmp`，`CGO_ENABLED=1 go run <work>/keeper18-embed-probe.go` | exit 0，Go 的 `web.Static` 读取到与原 notice 完全一致的 1268 bytes |
| 本地合成预览 | macOS 内置浏览器浅色／深色、390×844 窄屏，完整端点 focus tooltip、14／13 px 图标、error／recovery 与 mock clipboard 成功反馈；clientWidth／scrollWidth 均 382，tooltip 在视口内；console errors 为空。无真实后端请求或系统剪贴板写入 |
| `git diff --check`、选定路径和暂存一致性 | 发布前再次检查；预览 HTML／TSX 已删除，Vite 已停止，未纳入发布；分布图、provider、schema／migration 和采集协议文件没有更改 |

完整 JSON 输出及 `<work>/keeper-validation-manifest-20261018.json` 保存在本聊天 work 中，1069 个源码／测试／lock／构建配置文件包含新增文件；按路径排序的紧凑 JSON SHA-256 为 `5b5c8edf550e55478facd38a547c0f3f603337dc054a10f0b1458f500388bde7`。最终 5 个 embed 文件 manifest SHA-256 为 `eaa0ab064e2955692e1f1c6955c282460b921186b538fe774db5e6cc72f99835`。候选身份为 `ca727641` 加该完整源码 manifest 与本次选择性差异；README／台账后续编辑不改变已验证 runtime 输入。最终暂存检查移除了上游 clipboard helper 的 EOF 空行，随后重新跑前端全部检查和构建；五个 embed 文件与 Go 检查时逐字节一致，Go 构建也再次通过。

| 最终 embed 文件 | SHA-256 |
| --- | --- |
| `web/dist/.gitkeep` | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` |
| `web/dist/index.html` | `11d62b4ada1f83fa33a765aeb7854669f345f98ba3b7d927edc0a63df0cb1d82` |
| `web/dist/assets/index-C0dEZpUG.js` | `a10028244492143e611a7b6f148ae0846f4e6a5c4eab29dbf7e210a114ddb118` |
| `web/dist/assets/index-OFLChr_n.css` | `834e7a12dca577c92a818e690432f1397ddb55180e128afa8cef8cd995fa2af6` |
| `web/dist/third-party-notices.txt` | `3405117543d2887d5244eab04fe389d046a9b6c89a7cafa2863fed95931ad22f` |

未覆盖：Linux／Windows runtime、macOS 跳过的日志文件描述符检查、Docker build（无容器配置／依赖变更）、全量 race、真实 CPA／账号／生产队列／数据库／重置券，以及未采纳 #623／#630／#644 的集成和历史恢复。没有执行历史重算、删除或真实凭据写入。

### 发布边界与待确认事项

仅发布上述四项适配、必要测试、图标 notice 与 README／台账。正常推送到已核实的 fork main，提交 SHA、远端回读和对应 CI 结果写入当次运行报告，避免台账自引用提交号。现有 workflow 的 main push 为 CI；tag／手动发布工作流未触发，未改策略、创建 Release、发布镜像或部署。历史服务器记录保留，不能将本轮发布当作服务器升级。

**待确认 1：#630 用量分布图布局与交互。** 当前为桌面 300／移动 250 px，保留独立日期行、独立图例，汇总条目只打开明细；上游建议桌面 240／移动 200 px，移除日期行和重复图例，汇总条目同时切换曲线并显示 tooltip。收益是更紧凑、减少重复元素；风险是日期范围不再独立显示，原本只查看汇总的点击会隐藏／显示曲线。建议先保持现有界面，待用户明确选择后再成组采用上游方案；若批准，需要三语言、触摸／键盘切换、数据／维度更新、浅深色及桌面窄屏回归。没有 DB 迁移，回退为恢复这组前端文件并重新构建。需要用户决定：保留当前布局，还是批准上述完整布局／交互变更。

该项遵循 `codexkeeper-upstream-sync/SKILL.md` 引用的 `references/fork-contracts.md`：**“Preserve the existing layout, theme and responsive behavior unless the change itself is approved.”** 没有将上次分析、台账记录或未回复视作批准；此项不阻塞四项独立修复的发布。

#623 是已知生产者依赖的延期，不需要现在决定；#644 未发布且不能兼容当前生产者，等待正式版及保留旧消息兼容的具体方案，届时如涉及协议／历史恢复，须按 skill 的讨论边界另行确认。xAI 和上游 Star History 为明确排除，不列为待批准项。除 #630 外无其他待确认事项。

## 2026-10-25：审查 v2.0.0／v2.0.1，独立修复焦点与归档

### 仓库与完整范围

开始时本地及远端 main 均为干净的 `f21197c8ec2fa8f020f3a3cb202bd39070434ef3`，ahead/behind 0/0，没有 Keeper 未提交适配、无关本地提交或另一项活跃 Keeper 同步。已读取最新 skill、三份 references、README、README.zh、完整台账；仓库和适用父目录无 AGENTS.md。以 resolved common Git directory 内的原子锁串行运行：PID 25246、host `Wills-Mac-Studio.local`、run `keeper-20261025-01a1242c`、05:04:15 +08:00 开始。长生命周期 owner 不是已退出的 shell；实施在隔离 `sync/keeper-20261025` worktree，不 stash/reset/clean 用户 checkout。

本轮完整枚举旧 main 检查点 `aa6056bf..5343b110` 的 **220 个新提交**，159 个进入 v2.0.0、随后 56 个进入 v2.0.1、其后 5 个仅在 main。v1.15.11 `71a41cc2..5343b110` 共 227 个，差额 7 个是上次已审查的 Star History／execution recovery；本次连同 #623／#630 一起复核。已查看完整提交列表、发布合并树、各逻辑组差异及 PR 理由／测试依赖，并区分共享原生代码和被移除路径。没有实际 revert；搜索命中的 pill-button 提交只是说明可独立回退，后续 #649 确实删除了 #642 的独立 restore 工具，故按最终树决定，不能恢复中途产物。

发布标签直接为 commit，GitHub Git ref API 与独立 fetch refs 一致，未覆盖 fork tags。v2.0.0 promotion 的树等于第二父 `4a9a14ab`，无额外整合改动。所有 merge／子分支按下表去重；`ad911c7a`、`ca63512b`、`555f8da1`、`66718473`、`263f5899`、`85da0230`、`dd7a7216`、`dc8dfedf`、`77f5eaae`、`e305c59d` 均归入对应功能依赖，不另算新功能。全部提交及父 SHA 保存在本轮 manifest 的 review inventory；“审查完成”只表示范围已分类，不表示 v2 全量集成或未采纳代码已通过本地集成测试。

| 来源／不可变合并 SHA | 当前决定、依赖及原生适用性 |
| --- | --- |
| [#595](https://github.com/Willxup/cpa-usage-keeper/pull/595)／[`44c2e39007f348bc8c3f5ab064765a14df41030d`](https://github.com/Willxup/cpa-usage-keeper/commit/44c2e39007f348bc8c3f5ab064765a14df41030d) | 待确认；整组费用持久化、分支定价、30 天重算和启动迁移改变费用历史语义。包含 benchmark／恢复相关提交，不直接移植；见待确认 2。 |
| [#605](https://github.com/Willxup/cpa-usage-keeper/pull/605)／[`0f1f47f4f447d8ca0b7562a778163de031da2bbe`](https://github.com/Willxup/cpa-usage-keeper/commit/0f1f47f4f447d8ca0b7562a778163de031da2bbe) | 延期；仅 .gitignore／.dockerignore 的 agent/worktree 排除。无运行时原生修复，当前候选在仓库外；Docker 未安装，未验证容器输入变更，待有 Docker 的独立批次。 |
| [#606](https://github.com/Willxup/cpa-usage-keeper/pull/606)／[`555ce3ef8e561f06494ec4f20b14a62b7afe1df7`](https://github.com/Willxup/cpa-usage-keeper/commit/555ce3ef8e561f06494ec4f20b14a62b7afe1df7) | 已部分适配；57253edb6acc2f4459c0338e7b171daa3790750b 的 Modal 焦点保护及三项通用测试；不引入不存在的 v2 PricingSettings 测试和计价界面。 |
| [#608](https://github.com/Willxup/cpa-usage-keeper/pull/608)／[`29d98cf86a7cf9c97a94a0204616e2a48fd83feb`](https://github.com/Willxup/cpa-usage-keeper/commit/29d98cf86a7cf9c97a94a0204616e2a48fd83feb) | 前端／服务移除意图已等效；本地早已无排名与 Key 用户页。排除 DROP 排名表／列及删除设置的迁移，不为代码精简删除历史数据，也不恢复 Key 登录。 |
| [#617](https://github.com/Willxup/cpa-usage-keeper/pull/617)／[`9246be3a1ae63ffa423c8558793db95d437a8a24`](https://github.com/Willxup/cpa-usage-keeper/commit/9246be3a1ae63ffa423c8558793db95d437a8a24) | 集成组去重；原生 Claude reset／partial headers／provider filters／retention、请求头／Alpine 更新已在历史选择性适配；Kimi 排除。v2 费用协调和测试依赖 #595，延期。 |
| [#620](https://github.com/Willxup/cpa-usage-keeper/pull/620)／[`3fa5e1e63e93eb825c83d8b5b1d1c815a00cf940`](https://github.com/Willxup/cpa-usage-keeper/commit/3fa5e1e63e93eb825c83d8b5b1d1c815a00cf940) | 生产者依赖延期；整组换成 /v8/management、分组配置文档写回及新版 api-call。实际 Proxy 为 /v0/management；继续旧接口及认证文件专用 priority，不跨项目更新 Proxy。 |
| [#621](https://github.com/Willxup/cpa-usage-keeper/pull/621)／[`ecad3013a335954193aa8facd350e207e2935ab5`](https://github.com/Willxup/cpa-usage-keeper/commit/ecad3013a335954193aa8facd350e207e2935ab5) | 依赖 #595，待确认；从仍保留的明细重建 Overview 会降低已删除明细对应的历史请求／Token 总量。禁止照搬；费用迁移方案必须保留旧聚合，见待确认 2。 |
| [#626](https://github.com/Willxup/cpa-usage-keeper/pull/626)／[`c9ed114d743e3fede1342162e5e7fd3eca51edaa`](https://github.com/Willxup/cpa-usage-keeper/commit/c9ed114d743e3fede1342162e5e7fd3eca51edaa) | 集成组去重；#619 已实现；#623 仍等真实字段。计价重算失效协调及迁移排序仅在 #595 下适用，未独立移植。 |
| [#627](https://github.com/Willxup/cpa-usage-keeper/pull/627)／[`d1d56533db5bf7c6347b140876a79dccccfb92a8`](https://github.com/Willxup/cpa-usage-keeper/commit/d1d56533db5bf7c6347b140876a79dccccfb92a8) | 待确认；周期摘要常显、明细默认折叠、历史周期选择和返回图表会改变现有 quota history 交互，见待确认 3。 |
| [#628](https://github.com/Willxup/cpa-usage-keeper/pull/628)／[`d579f06a0a64bf69fab438b43017d733a45aab44`](https://github.com/Willxup/cpa-usage-keeper/commit/d579f06a0a64bf69fab438b43017d733a45aab44) | 排除；通过 version.txt 下载次数估算上游 v2 安装量，不是 fork 的版本检查修复。不新增该外部请求、app_settings 或发布资产。 |
| [#629](https://github.com/Willxup/cpa-usage-keeper/pull/629)／[`e5b5f04b3764d1ffeb654c0df59ef45634f69249`](https://github.com/Willxup/cpa-usage-keeper/commit/e5b5f04b3764d1ffeb654c0df59ef45634f69249) | 与 #635 同组待确认；速度 sum/count 进入 rollup 并依赖 v2 初次迁移回填，不单独添加当前没有消费者的列，见待确认 4。 |
| [#634](https://github.com/Willxup/cpa-usage-keeper/pull/634)／[`7e7edddd8530b8d94f471e3984533251b0139e6e`](https://github.com/Willxup/cpa-usage-keeper/commit/7e7edddd8530b8d94f471e3984533251b0139e6e) | 集成组去重；#631/#632 已实现且 clipboard EOF 空行已清理；xAI #625 排除，#630 仍待确认。不引入 v2 计价和速度依赖。 |
| [#635](https://github.com/Willxup/cpa-usage-keeper/pull/635)／[`1b30badb334caac1b99044f9884b88ca35bcbab2`](https://github.com/Willxup/cpa-usage-keeper/commit/1b30badb334caac1b99044f9884b88ca35bcbab2) | 待确认；新增 Analysis／Realtime 模型速度图及选择器，按每请求速度算术平均，依赖 #629，见待确认 4。内含 c5dbed11 的 midnight DST 修复与 #656 一并评估。 |
| [#638](https://github.com/Willxup/cpa-usage-keeper/pull/638)／[`1cce5e5b46ecf780db42a2aef0655bf915d529f9`](https://github.com/Willxup/cpa-usage-keeper/commit/1cce5e5b46ecf780db42a2aef0655bf915d529f9) | 待确认；图表保留／刷新生命周期与 tooltip 交互成组变化，涉及 #627 选中周期、#635 速度图及 v2 页面 wiring；见待确认 5，不以复制文件覆盖现有布局。 |
| [#639](https://github.com/Willxup/cpa-usage-keeper/pull/639)／[`ea4924ae075694a9ac7f6506711adcc7466adc8e`](https://github.com/Willxup/cpa-usage-keeper/commit/ea4924ae075694a9ac7f6506711adcc7466adc8e) | 等效；本地 f21197c8 已保存 total-only 原生 Codex 总量并有入库回归；不引入上游为 v2 测试增加的 pricing catalog 或其他 provider。 |
| [#642](https://github.com/Willxup/cpa-usage-keeper/pull/642)／[`b8d0485de5808791c502996787140ebce8382d44`](https://github.com/Willxup/cpa-usage-keeper/commit/b8d0485de5808791c502996787140ebce8382d44) | 主要依赖 #595 的启动迁移／备份指纹／恢复工具／readiness，暂不引入整套启动架构；只给不适用的 v8 版本发警告也不采纳。Calendar 依赖与 #656 同组审查。 |
| [#645](https://github.com/Willxup/cpa-usage-keeper/pull/645)／[`a978a323b78c474694dd40fcffefbf30c075c77e`](https://github.com/Willxup/cpa-usage-keeper/commit/a978a323b78c474694dd40fcffefbf30c075c77e) | 集成组去重；#644 已在稳定版，但当前缺 execution_id；#646/#647 属本轮排除的发布策略。没有独立的原生可用增量。 |
| [#646](https://github.com/Willxup/cpa-usage-keeper/pull/646)／[`eb854ff34f9ae44310f551b8cbe0ad70c6474a12`](https://github.com/Willxup/cpa-usage-keeper/commit/eb854ff34f9ae44310f551b8cbe0ad70c6474a12) | 排除；移除 main push CI、改为 tag 全量 gate／可复用发布工作流会改变仓库发布策略；本次明确禁止策略变更，保留 fork 当前 main CI。 |
| [#647](https://github.com/Willxup/cpa-usage-keeper/pull/647)／[`5e369f948970d68685da00fd93f5fbc38e212252`](https://github.com/Willxup/cpa-usage-keeper/commit/5e369f948970d68685da00fd93f5fbc38e212252) | 排除；release/v1、latest、GitHub Latest 和 Homebrew 渠道路由属于上游发布策略，不创建分支/tag/Release，不改 tap 或镜像策略。 |
| [#649](https://github.com/Willxup/cpa-usage-keeper/pull/649)／[`4a9a14aba4ad9c99c19bdcd5ec6aea9d4c726b57`](https://github.com/Willxup/cpa-usage-keeper/commit/4a9a14aba4ad9c99c19bdcd5ec6aea9d4c726b57) | 部分等效／其余依赖延期；临时 pricing-restore 工具后来被删除，不能从早期 #642 恢复它；迁移回退提示只适用未采纳的 #595。quota cache 多余依赖已在本地 f21197c8 清理，无额外修改。 |
| [#650](https://github.com/Willxup/cpa-usage-keeper/pull/650)／[`fc8cbde97fe6baa35189e51115716865ce377ec2`](https://github.com/Willxup/cpa-usage-keeper/commit/fc8cbde97fe6baa35189e51115716865ce377ec2) | 发布集成标记；fc8cbde9 的树与第二父 4a9a14ab 一致，没有另一个独立实现。按上述各组选择，不全量合并 v2。 |
| [#653](https://github.com/Willxup/cpa-usage-keeper/pull/653)／[`b35a04436ffb7be42b64c32a083014aeb31a688b`](https://github.com/Willxup/cpa-usage-keeper/commit/b35a04436ffb7be42b64c32a083014aeb31a688b) | 排除；仅 OpenAI Compatible 组成员过滤，当前 registry 只有 Codex／Claude，相关 source 已移除；共享 Fetch 的非 OpenAI 行为不变，不恢复其他 provider。 |
| [#654](https://github.com/Willxup/cpa-usage-keeper/pull/654)／[`57d3af409d148eb4c018e117f2355bb1ad4498c0`](https://github.com/Willxup/cpa-usage-keeper/commit/57d3af409d148eb4c018e117f2355bb1ad4498c0) | 排除；Antigravity 专属 UA／并行 quota 和 subscription，无原生 caller，不改 Codex／Claude 指纹或查询。 |
| [#655](https://github.com/Willxup/cpa-usage-keeper/pull/655)／[`59354601562d2f466d5816eab1faf96eb505d993`](https://github.com/Willxup/cpa-usage-keeper/commit/59354601562d2f466d5816eab1faf96eb505d993) | 待确认；新增 OIDC 管理员登录、session schema、启动撤销和依赖，扩展现有管理员认证边界；见待确认 6。不恢复用户 Key 登录。 |
| [#656](https://github.com/Willxup/cpa-usage-keeper/pull/656)／[`e153b8d8e97d5edc2190b3288bb15ea7e1571a78`](https://github.com/Willxup/cpa-usage-keeper/commit/e153b8d8e97d5edc2190b3288bb15ea7e1571a78) | 待确认；原有时间桶只读修正、DST 日界／原始事件读取、缓存、标签和实际日长分母需明确范围；存在与已删明细的 rollup-only 数据及 v2 费用投影交织，见待确认 7。当前未修改固定 1440 分母，已知非上海 DST 边界问题尚未修复，不宣称等效。 |
| [#657](https://github.com/Willxup/cpa-usage-keeper/pull/657)／[`e21b436f520d8e22a3d53531019fdcb329152436`](https://github.com/Willxup/cpa-usage-keeper/commit/e21b436f520d8e22a3d53531019fdcb329152436) | 延期；Ubuntu runner 与 artifact Action 运行时切换依赖上游新发布工作流，当前未修改 CI／发布文件，不把上游通过的 CI 当作 fork 的验证。 |
| [#658](https://github.com/Willxup/cpa-usage-keeper/pull/658)／[`f298d0654c04b24ab26b17c827aaf4d2a81024ed`](https://github.com/Willxup/cpa-usage-keeper/commit/f298d0654c04b24ab26b17c827aaf4d2a81024ed) | 待确认；无兼容别名地重命名 /auth-files、API 字段和列表偏好会破坏现有消费者；中文文案无收益，见待确认 8。 |
| [#660](https://github.com/Willxup/cpa-usage-keeper/pull/660)／[`d1f6d5f2bddc30674a8ccc974ccf1cc69f9f6aa1`](https://github.com/Willxup/cpa-usage-keeper/commit/d1f6d5f2bddc30674a8ccc974ccf1cc69f9f6aa1) | 验证阻塞，延期；Go 1.26.10／Node 24.22.1 与 Docker builder／workflow 版本对齐需成组验证。当前无 Docker CLI，不能证明新容器构建可用；本轮不改 go.mod／Dockerfile／依赖／CI。应用检查用现有 Go 1.27.1／Node 26.8.1，不冒充目标构建验证。 |
| [#661](https://github.com/Willxup/cpa-usage-keeper/pull/661)／[`5604768d352a1a85dd5c087b4e85bd657a159a02`](https://github.com/Willxup/cpa-usage-keeper/commit/5604768d352a1a85dd5c087b4e85bd657a159a02) | 已适配；729764e5c63b5fd28e3f229626380488a58c9ba2 的本地日期截止比较，保留聚合水位门禁与事务；0／90／180、ns 边界和春秋跨 DST 回归。只修热表误归档，不改期限、不回迁旧记录、不重算汇总。 |
| [#664](https://github.com/Willxup/cpa-usage-keeper/pull/664)／[`5343b110b6dda8c4849de3758600446fd422b7a2`](https://github.com/Willxup/cpa-usage-keeper/commit/5343b110b6dda8c4849de3758600446fd422b7a2) | 未发布，延期；仅五个 CI／build 提交。工具链系列追踪、Docker build args／pull、OS runner 和 paths-filter v4 变更均未同步；等待稳定发布及适用的 Docker／workflow 验证，不改变本轮选定应用代码。 |

### 历史待决复核与实际 CodexProxy

- #630 继续未批准，详见待确认 1；用户沉默和周期间隔均不构成批准。
- #623（`08ec76afd994bd67d6493c5241a87167b807f692`，merge `41a9b90cfcee50ea5a43f6ad9cfb25ac4d5f1bd0`）已正式发布，但实际生产者仍无五个执行／节点字段；保持技术延期，而非已实现。
- #644（`a4696c80651e97cbcb2103080489a6fc70715fd8`、`6e4cef80c742333312640a62b41a73cb3c5dcf02`，merge `aa6056bf34667f28549691ef893d75a6fc0d47de`）现在进入 v2.0.0，**发布条件已解除，兼容性条件未解除**。最终 decoder 仍对所有消息强制 execution_id；当前无此字段，不能移植。历史恢复／重放也未运行。等实际生产者兼容后再提出保留旧 request_id 消息、去重与可回退迁移的具体方案，不能在 Keeper 任务修改 Proxy。
- #625、#640／#641 仍排除；后两项现已发布，但上游 Star History 不应覆盖 fork README。

另一项 Proxy 同步正在运行，只读观察其 `codex/user-provider-isolation` 的已提交 HEAD `5e986f5e432f96abd8abda69a2783cd5abc65b07`，它的台账有该任务自己的未提交改动，未读取为本轮授权、未触碰。producer blob `d91c8a2820cdea5a5212b1bb431d7effe25a8a18`、RESP blob `33e1dd64696fc4273f2f1fbf6e1446f8fe978dba`、management routing blob `d2397f42c3c7acee48f97d532ecf28f7d80c49ba` 与上轮相同；key PATCH blob 为 `b0b4fd4463bc3a17bf809b682595e1c599b00a5a`，仍无 priority。

当前管理组仍为 `/v0/management`，支持现有 auth-files／Codex／Claude key、api-call／reset-quota；AUTH／SUBSCRIBE usage／LPOP usage 未变。队列继续输出 request_id、原有 native tokens、response_headers，附加 accounting_version／token_breakdown 不改这些原生 flat 字段；SDK helper 仅附加 breakdown（Total 为 0 时才兜底 Total），本轮不切换 accounting 定义。没有 execution_id、trace_id、node_kind、is_fork、is_compaction、resolved_client_ip 或 stream，UI 缺 stream 仍显示未知。结论限于本地源码契约，不是线上端到端验证；未加载 .env、连接真实队列或使用真实管理写接口。

### 实际验证与候选身份

只改四个应用／测试文件，README／台账另计。#606 三项新测试中，未修复时两项焦点竞态失败；修复后 9 项 Modal 测试全部通过。#661 新回归未修复时 UTC 六种场景都出现 archived=3 而不是 1，cutoff 后 1ns／500ms 被提前归档；修复后通过。没有降低断言、恢复非原生功能或创建新 schema migration；已有归档门禁、原子移动和默认永久保留不变。

环境：darwin arm64，Go 1.27.1、Node 26.8.1、npm 11.19.0、Apple clang 21.0.0，Go 检查全部显式 CGO_ENABLED=1。隔离候选没有生产环境文件／数据；SQLite／队列／凭据／额度测试均使用临时 fixture／mock。

| 实际命令／检查 | 结果 |
| --- | --- |
| `npm --prefix web ci` | exit 0，239 包，未改 lockfile；npm 报告 11 项 audit（2 moderate／7 high／2 critical），原 lock 未变，上轮为 8 项。另运行 `npm --prefix web audit --json` exit 1 并留证；这是依赖告警，不是应用测试失败，也不代表已完成漏洞可利用性研判 |
| `NODE_OPTIONS=--no-experimental-webstorage npm --prefix web test -- --reporter=json --outputFile=<work>/keeper-vitest-20261025.json` | exit 0，157 文件、1240 passed、0 failed／pending；沿用 README 的 Node 26 happy-dom 兼容选项 |
| `npm --prefix web run lint`、`npm --prefix web run typecheck` | 各自 exit 0 |
| `npm --prefix web run build` | exit 0，212 modules，真实 HTML／CSS／JS／notice；既有 >500 kB chunk 提示。构建后原样恢复 tracked 零字节 .gitkeep，才开始 Go 检查 |
| `CGO_ENABLED=1 TZ=Asia/Shanghai go test -count=1 -json ./cmd/... ./internal/...` | exit 0，29 个有测试包，2436 tests/subtests passed、0 failed、无 cached；1 项既有 macOS skip：`internal/logging/test.TestDedicatedErrorMaintenanceClosesStaleDailyFile` 依赖 /proc/self/fd |
| `CGO_ENABLED=1 TZ=<zone> go test -count=1 ./internal/repository/test -run 'TestArchive\|TestCleanup'` | UTC／Asia/Shanghai／America/Los_Angeles 均 exit 0 |
| `CGO_ENABLED=1 TZ=UTC go test -race -count=1 -json ./internal/repository/test -run 'TestArchive\|TestCleanup'` | exit 0，35 tests/subtests passed、0 failed／skip，无 cached；定向 archive/repository 检查，不是全量 race |
| `CGO_ENABLED=1 go build -o <temporary>/cpa-usage-keeper ./cmd/server`，随后 `--version` | 均 exit 0、输出 dev；使用本轮真实 embed，二进制 SHA-256 `08e0870c036c886726917f33a3db21b34f990c4329cc7352ebfb6fda26aab4e0`，没有启动生产服务 |
| 本地真实 Modal 合成预览 | 桌面浅色 1280 px／窄屏深色 390×844，延迟初始化后焦点仍在 invalid input，关闭动画结束后恢复 opener，窄屏 clientWidth/scrollWidth 均 390，console errors=[]；不是完整页面视觉验收，无后端请求。临时 fixture 已移除，Vite 停止，浏览器 viewport 恢复 |

完整源码／tests／lock／构建配置 1069 文件，包含 intended untracked 输入的枚举规则与上轮相同。manifest `<work>/keeper-validation-manifest-20261025.json` 保留逐文件 SHA-256、220 提交 inventory 和实际 JSON 测试摘要。source digest `bcf94534e2e0b72bbb0f74603e31cc7e8621ab6da0bd3d034a6f62a62559ee5c`；候选身份为 `f21197c8` 加该完整选择性差异。README／台账不影响 runtime 输入，最终暂存时再次比较 manifest。5 个 embed 文件 digest `a993c977ef6a5e6e591ba115e108a47176bbb1e0840bafa70304b44bfe14f969`：

- `web/dist/.gitkeep`：`e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`
- `web/dist/index.html`：`65ab42eda8f49f96f63cbc5aa9f3b0bb7be4cddc50a4e6096c02aee2c07e0d27`
- `web/dist/assets/index-CkJYsm3B.js`：`a9d13387574340fdd7d00c8a322e3b2a39f93717cee5a0ae655fe6d5aef3624a`
- `web/dist/assets/index-OFLChr_n.css`：`834e7a12dca577c92a818e690432f1397ddb55180e128afa8cef8cd995fa2af6`
- `web/dist/third-party-notices.txt`：`3405117543d2887d5244eab04fe389d046a9b6c89a7cafa2863fed95931ad22f`

本轮 work 为 `/Users/vpromisex/Files/Codex/2026-10-10/new-chat/work`，报告与 JSON 留在聊天工作目录，不把日志／二进制／node_modules／生成 dist 提交。未覆盖 Linux／Windows runtime、上述 /proc 检查、Docker（CLI 不存在，相关候选不入批次）、完整页面交互、全量 race、线上端到端及所有未采纳的 v2 集成／数据迁移。依赖安全修复需要单独针对实际暴露面与跨大版本测试评估；本轮不执行 npm audit fix、修改凭据或消费重置券。

### 本轮发布边界

拟发布仅 #606／#661 四个源／测试文件和 README／台账。已核实现有 main push 只触发 CI；tag／手动发布工作流不触发。提交、正常 push、远端 readback 和 exact-SHA CI 结果留在当次运行报告，不制造台账自引用提交链。上一提交 f21197c8 的 Actions runs 仍为 0，不能称作 CI 通过。本轮不改 workflow／repo policy，不创建 tag／Release，不发布镜像，不部署，也不修改或推送 Proxy。清理前须确认已推送，若失败则保留唯一候选；原 checkout 只在再次确认干净未变后 fast-forward。

### 全部待确认事项（8 项，均未实施）

本 skill 明确要求：**“Before changing provider/login scope, the collection protocol, billing/statistical definitions, destructive migration or retention policy, automatic quota-reset-grant use, or substantial architecture/dependencies, discuss a concrete plan unless that plan is already authorized.”** 其 fork contract 同时要求：**“Preserve the existing layout, theme and responsive behavior unless the change itself is approved.”** 依据为 `/Users/vpromisex/.codex/skills/codexkeeper-upstream-sync/SKILL.md` 与 `references/fork-contracts.md`，并与本任务的统计／历史／界面保护要求一致。以下是具体决策，不把审核建议、上游 PR 或未回复当作授权。

1. **#630 用量分布布局（延续）。** 当前桌面 300／移动 250 px、有独立日期行和图例，汇总点击只看明细；上游缩为 240／200 px、去掉两行并让汇总点击切换曲线。建议保留现状，若用户批准则成组更换这些元素与 tooltip。收益：紧凑；风险：日期可见性与原点击语义变化。需要决定保留还是采用该完整方案；批准后做三语言、键盘／触摸、明暗／窄屏、维度／数据变化回归；无迁移，回退前端文件及重建。
2. **#595 费用持久化及 #621／#642／#649 迁移链。** 当前费用按读取时价格计算，改价可影响历史估算；上游改为入库记账、时段／上下文／周末分支与最近 30 天主动重算，而且 #621 从现存明细重建会减少已删明细对应的历史请求／Token。建议本轮保留现状；若要切换，采用独立的原生兼容方案：备份并核验指纹、固定旧价快照、分批回填保留明细的费用、保存原有历史总量（没有明细的旧费用标记未知，不能丢掉旧汇总）、原子更新新增费用字段／缓存、仅显式操作才重算，并为新旧汇总分开验证。**不批准删除旧聚合或采用上游减量重建。** 收益：历史费用稳定、定价灵活；风险：迁移耗时／磁盘、未知历史费用表达与费用定义变化。需要决定继续读时估价还是批准这套“不减历史总量”的兼容费用方案；批准后补 fixtures、故障恢复／备份失败／重启／回填／新旧总量及费用一致性测试，再交付可恢复升级产物。回退须经已验证备份恢复，不让旧二进制直接打开迁移库；服务器实施仍另行授权。
3. **#627 配额历史交互。** 当前保持已有周期／详情呈现；上游摘要常显、明细默认折叠、点击历史周期切换单图、返回图表平滑滚动避开 sticky tabs。建议保留现状，除非需要此整组改版。收益：长历史易浏览；风险：默认可见内容与选择／删除／滚动交互改变。需要决定是否采用整组；无 DB 改动，三语言、不同周期长度、删除、键盘／触摸、reduced motion、窄屏／明暗回归；回退相关组件即可。
4. **#629／#635 模型输出速度比较。** 当前没有该比较图；上游为每请求 output/latency 及 output/(latency-TTFT) 的速度存 sum/count，再算均值，新增两张图与模型选择。建议暂不扩展，若批准则只实现 Codex／Claude、增量保存速度聚合、可恢复回填保留明细且不重建／减少旧请求与 Token 总量，并保留现有页面布局至单独确认图表位置。收益：模型速度可比较；风险：均值不等于总 Token/总耗时、历史样本缺失、额外迁移与布局。需要决定是否增加这些指标／图表及接受其均值口径；批准后 old-schema／回填／重试、零或无效 TTFT、加权组、缓存／rollup 与 UI 选择回归。回退新 UI/API，库回退用备份。
5. **#638 图表生命周期与 tooltip。** 当前沿用现有刷新／点击／关闭方式；上游保留 chart instance/data、成功手动刷新才入场动画，tooltip 跟指针且去掉关闭／捕获，并绑定 #627／#635 的新图。建议先保留交互；可批准一个受限方案：只为现有原生图表保留成功数据、修正刷新动画触发，继续现有 tooltip 关闭与触摸／键盘语义，不带入未批准图表。收益：减少刷新闪烁；风险：旧数据展示误导、query scope／failed response／tooltip 生命周期竞态。需要决定是否批准该受限方案（而非整包改交互）；测试成功／失败／自动／手动刷新、查询切换、明暗窄屏与焦点，前端可回退，无 DB。
6. **#655 OIDC 管理员登录。** 当前只有本地管理员密码／会话；上游增加外部 OIDC、PKCE／state／nonce／Discovery、白名单和启动撤销，空 allowlist 会让该客户端所有已认证用户获得管理员权限。建议保持密码登录；可选方案为默认关闭、启用时必须配置精确 subject 白名单及可信 issuer／client，不允许空白名单，保留密码备用／现有会话生命周期，只增加管理员 OIDC，不恢复 Key 用户或嵌入认证。收益：集中身份管理；风险：新的管理员信任边界／依赖、错误配置越权和降级残留 session。需要决定是否加入受限 OIDC 及允许的 IdP／主体；批准后 mock IdP、拒绝／重放／CSRF／撤销／反代子路径／限流与登录视觉测试。降级前撤销 OIDC 会话，schema 回退需评估备份。
7. **#656 时间查询与统计分母。** 当前自然日均值按固定 1440 分钟（`usage.go`／`service/usage.go`），DST 区间的 timestamp 文本比较／缓存启动／异常午夜存在已知漏取或错位风险；上海常规日没有 DST。上游只读解释原桶键、按时区段读事件与缓存、修正日界和重复标签，并把日均 RPM/TPM 改用真实 1380／1500 等分钟数，牵涉已有统计口径，不能把整个 50 文件补丁当纯显示修复。建议批准在独立批次成组修正只读日界／原桶键、缓存与标签，并明确日均速率改按实际日长；不改存储归桶、不迁移／重算历史、不引入 v2 存储费用／ModelSpeed。收益：正确区分重复小时与短／长日；风险：DST 日速率和部分日粒度选择与旧结果不同、旧非标准桶兼容性。需要决定是否允许实际日长分母及这组原生时间修复；批准后 UTC／上海／纽约／柏林／Santiago／Lord Howe、23／25h、跳过午夜、亚秒边界、旧 rollup-only／归档／缓存生命周期和前端标签完整回归。无写库迁移，可退回旧读取实现；当前尚未验证这组在 v1 动态计价下的集成。
8. **#658 Credentials 命名与破坏性路由改名。** 当前保留 /auth-files 和现有 API 字段、书签／列表偏好；上游无 alias 地改为 /credentials，并丢弃旧偏好。建议不做破坏性重命名；可选仅原生方案为英文改名并兼容旧路由／响应字段／偏好迁移，中文现有名称不变。收益：OAuth/API key 总称准确；风险：外部 API、URL 和存储偏好兼容性及较大无功能重构。需要决定保留现状还是批准兼容重命名；批准后新旧 URL、API shape、偏好、stats/reset／quota／request-log 及三语言测试。无需删除历史实体，可回退显示与兼容层。

除上述 8 项外，无其他需当前用户选择的事项。#623／#644／#620 等待实际生产者契约，#605／#660 等待验证条件，不因解除“正式发布”条件而自动采纳；未发布 #664 与明确范围外排除不是待批准的需求。

## 2026-11-01：选择性适配 v2.0.2 原生修复，审查至 v2.0.3

### 身份、完整范围及历史待决

本轮开始时本地 main／origin/main／GitHub 均为干净的 `8753d2ee38c71dc1529d6f0f571d79c584152a9b`，无未提交 Keeper 适配或无关本地提交。重读最新 skill、三份 references、两份 README、当前检查点与全部待决；已提交台账与上轮 SHA 相同，历史基线未改写。各适用父目录及仓库没有 AGENTS.md。活跃任务列表只有当前 Keeper 同步，另一项活跃任务属于 Proxy，未向它发送消息或借用授权。common Git directory 的原子锁由长生命周期 PID 63870 持有，run `keeper-20261101-01a1242c`、host `Wills-Mac-Studio.local`、上海时间 05:03:50 开始；隔离 worktree／分支 `sync/keeper-20261101` 的 fork base 为 8753d2ee。没有 stash/reset/clean 用户 checkout。

完整范围 `5343b110b6dda8c4849de3758600446fd422b7a2..9db74cfc380d11064af80cf1626efd6e3d068217` 共 **109** 个新增提交，v2.0.2 包含 46 个、v2.0.3 再包含 63 个；最新 main 正好等于 v2.0.3，无未发布增量。上轮末尾 5 个 #664 提交本轮已正式发布，但发布策略／Docker 验证条件仍不满足，不沿用“未发布”作为延期理由。官方 release、tag Git object、独立 fetch ref 一致，两个 tag 均直接为 commit；没有用 target_commitish、改 origin 或覆盖 fork tags。

完整枚举了提交与父 SHA，审查 14 个 PR 的理由、差异、原生 caller、schema／价格／前端依赖与测试，merge 与子提交去重。额外 integration merges `85a104be`、`222ec4b3`、`0d76e421`、`2c2b9b56` 纳入其对应组；没有 revert。#684 是对 #669 新增提示的后续撤销，按最终树检查，不复制该中途 UI。109 个提交 inventory 随 manifest 留证；审查覆盖不表示已验证未采纳 v2 集成。

| 来源／不可变合并 SHA | 当前分类、原生行为与依赖 |
| --- | --- |
| [#668](https://github.com/Willxup/cpa-usage-keeper/pull/668)／[`61160e1ce1657a00b4cd9ae01db415e95e87c3f3`](https://github.com/Willxup/cpa-usage-keeper/commit/61160e1ce1657a00b4cd9ae01db415e95e87c3f3) | 排除可选界面改版；Top Models 工具条删除会改变现有摘要，ModelSpeed 的 hover／focus／selection 修复没有本地已启用组件。保持现有布局、摘要和图表，不恢复未批准 #635；上游 runtime settings mock 的测试清理不引入新页面。 |
| [#669](https://github.com/Willxup/cpa-usage-keeper/pull/669)／[`caaf19428a474a67cfd6192a797a6d0ca80e3f76`](https://github.com/Willxup/cpa-usage-keeper/commit/caaf19428a474a67cfd6192a797a6d0ca80e3f76) | 生产者依赖延期；effective_service_tier 是独立新事实，需 hot/archive 增列、decoder／DTO／API／CSV 及 UI 成组适配；当前 Proxy 不输出该字段，不能用 request/response tier 推断或回填。旧 raw tier 展示保留；待生产者明确提供后重新评估。 |
| [#670](https://github.com/Willxup/cpa-usage-keeper/pull/670)／[`d1687fc9cbe5d51a82e31a693f4eb27b13a90fa3`](https://github.com/Willxup/cpa-usage-keeper/commit/d1687fc9cbe5d51a82e31a693f4eb27b13a90fa3) | 部分适配；采用进程内版本＋短锁协调原生 auth-file priority/status、原生 key status、批量停用／删除和 metadata sync；远端成功但本地失败也失效旧快照，部分批量成功请求新同步，管理 API Key 独立来源仍可持久化。排除 v8 分组配置 ETag／If-Match／412 UI、API Key priority 及 OpenAI group 支持；v0 PATCH 协议不变。 |
| [#671](https://github.com/Willxup/cpa-usage-keeper/pull/671)／[`ee62c96a863f0743874f34d4f076512b00bd9a1f`](https://github.com/Willxup/cpa-usage-keeper/commit/ee62c96a863f0743874f34d4f076512b00bd9a1f) | 技术延期；完整 v2 breakdown 可服务未登记 executor，但当前支持的 Claude/Codex/Websocket/Auto 四个 native executors 已登记，上游明确不改变这些 handler。需实际原生未知 executor 的契约及规范化／费用一致性证据后再评估，不为插件／其他 provider 扩展 fallback，也不把现有 producer 含 breakdown 等同于必须改统计定义。 |
| [#672](https://github.com/Willxup/cpa-usage-keeper/pull/672)／[`c378b9b3794802a79b2cb5f6454abd402e26e9a6`](https://github.com/Willxup/cpa-usage-keeper/commit/c378b9b3794802a79b2cb5f6454abd402e26e9a6) | 已适配；共享精确五别名 parser，两个请求列表一致，其他路径不再随意去 /v1 前缀；原始 event.endpoint、完整 tooltip、exports 不变，POST/GET 标签和 stream 元数据语义保留。只改显示文本，不增加 provider／API。 |
| [#673](https://github.com/Willxup/cpa-usage-keeper/pull/673)／[`b4f91c66a698e5504051ae114531627e55befe21`](https://github.com/Willxup/cpa-usage-keeper/commit/b4f91c66a698e5504051ae114531627e55befe21) | 依赖延期；后端新查询直接读取 cost_usd/cost_available，并依赖 #656 的 usageEventTimeReads，当前动态计价版本无此存储合同；前端优化围绕未批准 #627 周期选择结构。保留本地读时费用及界面，等待 #595／#656 方案后按原生范围拆分验证，不能把上游性能百分比当本地收益。 |
| [#675](https://github.com/Willxup/cpa-usage-keeper/pull/675)／[`930a0d97138e6ead69b7a222e80b2bdb7296efe0`](https://github.com/Willxup/cpa-usage-keeper/commit/930a0d97138e6ead69b7a222e80b2bdb7296efe0) | 新增待确认 9；按活动页面／时间范围收窄 API Key 候选，保持已选值并惰性缓存刷新。当前全量 key 下拉可选项会改变，需用户选择，不影响三组独立修复。详情见下文，不恢复 Key 用户登录。 |
| [#676](https://github.com/Willxup/cpa-usage-keeper/pull/676)／[`46fe6278db0c47a5460e882fa1742f15ab49bb14`](https://github.com/Willxup/cpa-usage-keeper/commit/46fe6278db0c47a5460e882fa1742f15ab49bb14) | 已适配；解析显式 true/false，nil／非法保留旧值；主标记传播到缺失主窗口但不污染 Additional，并按标记自身时间防乱序或覆盖较新主动刷新。保留现有 Claude 部分窗口／刷新频率／计价；不引入 v2 成本重算 generation 参数。 |
| [#678](https://github.com/Willxup/cpa-usage-keeper/pull/678)／[`bb3f38f296fd8c86e836f0ae4af608c2477248e7`](https://github.com/Willxup/cpa-usage-keeper/commit/bb3f38f296fd8c86e836f0ae4af608c2477248e7) | 排除整包上游文档／截图／发布打包变更；本 fork README 已说明原生、v0、CGO 和数据限制，不能换成 v2／OIDC／第三方教程或发布 workflow。仅补充本轮真实选择性适配说明。 |
| [#679](https://github.com/Willxup/cpa-usage-keeper/pull/679)／[`5f8a59e1b3bbee02dd0d4c24e466d2752d08fce8`](https://github.com/Willxup/cpa-usage-keeper/commit/5f8a59e1b3bbee02dd0d4c24e466d2752d08fce8) | 排除第三方 Key 身份发现 worker／分组维度／settings cards 与 schema；实际队列没有 is_native_key／access_provider 前置字段，也不扩展原生凭据范围或改历史 api_group_key。附带 session 日期／字体调整是可选外观变化，不作为原生修复引入。 |
| [#680](https://github.com/Willxup/cpa-usage-keeper/pull/680)／[`4cfffa1c2feea8e672dd2b739777f69a593b250f`](https://github.com/Willxup/cpa-usage-keeper/commit/4cfffa1c2feea8e672dd2b739777f69a593b250f) | 依赖未采纳的 #675；只修 scopedApiKeys hook callback 的依赖警告，本地无该 hook，不产生独立修复；现有 lint 为 0。 |
| [#682](https://github.com/Willxup/cpa-usage-keeper/pull/682)／[`852a2d123b2031ae52fac829dffddbb116f7d5ce`](https://github.com/Willxup/cpa-usage-keeper/commit/852a2d123b2031ae52fac829dffddbb116f7d5ce) | 排除可选副标题删除与 13 组三语言清理；不影响正确性，保留现有 Overview／Analysis／设置卡说明。遵守当前界面保护，不凭上游减法改 fork UI。 |
| [#683](https://github.com/Willxup/cpa-usage-keeper/pull/683)／[`55bd58a09debd25d48702aba4c45f459b23bdd4d`](https://github.com/Willxup/cpa-usage-keeper/commit/55bd58a09debd25d48702aba4c45f459b23bdd4d) | 排除可选 badge／计数样式简化；现有计数并未算错，保留 title counts、filter counters 与当前视觉规则；不复制 mixins／credential sections 整包改版。 |
| [#684](https://github.com/Willxup/cpa-usage-keeper/pull/684)／[`9db74cfc380d11064af80cf1626efd6e3d068217`](https://github.com/Willxup/cpa-usage-keeper/commit/9db74cfc380d11064af80cf1626efd6e3d068217) | 当前无该 mismatch indicator，等效无需修改；上游移除的是 #669 后才新增的 effective-vs-response 提示，当前未采纳该新字段，也不人为新增再删除。保留已有 request／response tier 显示。 |

历史复核：

- #630／#595（含 #621/#642/#649）／#627／#629/#635／#638／#655／#656／#658 原 8 项均没有用户批准，具体方案、当前行为、收益／风险与迁移回退仍以 2026-10-25 的逐项说明为准；未把本轮执行请求当作批准。
- #623／#644／#620 仍受实际生产者限制。当前 Proxy 只读 HEAD `5e986f5e432f96abd8abda69a2783cd5abc65b07`，分支 `codex/user-provider-isolation`，其 docs/upstream-sync.md 为另一任务的未提交改动，完全保留。producer／RESP／management route blobs 仍为 `d91c8a2820cdea5a5212b1bb431d7effe25a8a18`／`33e1dd64696fc4273f2f1fbf6e1446f8fe978dba`／`d2397f42c3c7acee48f97d532ecf28f7d80c49ba`，key PATCH blob `b0b4fd4463bc3a17bf809b682595e1c599b00a5a`。继续 /v0/management、AUTH／SUBSCRIBE usage／LPOP usage、request_id 和 response_headers；没有 execution/trace/node/fork/compaction、effective_service_tier、stream、is_native_key 或 access_provider 新字段。原生 flat tokens 及附加 breakdown 不变。
- 因此 #676 可直接消费已有 response_headers 通道，#670 只适配原生已有管理写入；没有导入 v8 配置 PUT、ETag、API Key priority 或其他 provider，也没有声称线上端到端已核实。#625、Star History、排名／Key 登录等原范围外选择继续保留。
- #605／#657／#660／#664 仍无本地 Docker 构建证明，且不在本轮修改 CI／发布策略；Docker CLI 仍未安装。没有把新 tag 发布误当验证通过。
- #668／#682／#683 的纯外观减法在“保留现有界面”的明确要求下本轮排除，不新增未经请求的外观改版待办；若用户另行要求再评估。

### 实际适配、复现与边界

1. **#670 原生子集。** 来源 `e539772b9e4c2fa270b71ea2c246fa80082ebbfd`、`94bf740b466d9109f685c1596111d70496360ee7` 及 merge；不采用 `0d095a874271abe712ca95d49cab17a3890ec6b5` 的 v8 ETag 写回与相关 412 UI。新增共享零值可用 coordinator，metadata 在网络读取前取版本，仅在版本仍匹配时写凭据来源；单条成功写入（含本地落库失败）和每项批量成功先失效旧快照，再由原 runner 刷新。独立 management key 来源不跳过，网络／聚合／刷新通知均在短锁外。App 为所有实际入口注入同一个实例，旧构造器作为 nil coordinator 的兼容封装保留。认证文件专用 priority、原生 API key status、批量部分失败、207 删除语义不变，未修改 Proxy。
2. **#672。** 来源 `a926691573ecf46446f3d66d8420de930efa7a7d` 及 merge。两个请求列表共享五个精确 alias，其余路径含版本前缀保留；原始 event、tooltip、exports 不改。新组件回归在修改前 10 项失败，原有 4 处“去掉 /v1”的显示期望按新明确合同更新，同时保留完整 tooltip、未知 stream、焦点与卸载断言。没有套用上游 effective tier 测试或弱化导出校验。
3. **#676。** 来源 `e531ca000be52af2d7dbf39a2fd2f0d47052a6cc`、`2235c140c3a676c5c9f3136a92633b91d53a24fe`、`e7a3e170d2f25d13306a26128687d0a79e4b99ce` 及 merge。显式限流 true/false 保留独立观察时间；缺失／非法不覆盖，主额度缺失窗口只同步主标记，Additional 不变。旧 pending 标记不能借新窗口时间覆盖较新主动刷新。先复现 clear/set/primary-only 四场景及 pending 显式值丢失，再通过回归；保留 Claude 部分窗口和现有计价，未带入 v2 成本重算 generation API。

#670 的本地临时 SQLite＋httptest 回归在修复前稳定复现 10 个失败场景：auth-file status／priority 与 native key status 的成功／本地失败，以及批量 status／delete 的成功／部分成功。远端失败不失效有用快照，后续新一轮仍能正常对齐，独立管理 key 同步继续，失败路径没有通过改断言隐藏。新用例未恢复被移除的 provider priority／OpenAI group 测试。

### 本轮验证及最终输入身份

所有数据库、管理写请求和 queue／quota fixtures 均为临时 SQLite／mock；无生产 .env、历史用户库、真实 queue、真实凭据或 reset grant。环境 darwin arm64，Go 1.27.1／Node 26.8.1／npm 11.19.0／Apple clang 21.0.0；所有 Go 检查显式 CGO_ENABLED=1。真实前端先构建，恢复 tracked 零字节 .gitkeep 后才跑最终 Go 检查。

| 检查／实际命令 | 结果 |
| --- | --- |
| `npm --prefix web ci` | exit 0，239 包，原 lockfile；audit 23 项（14 moderate／7 high／2 critical），上轮 11 项，依赖未改。另 `npm --prefix web audit --json` exit 1 留证，不宣称漏洞安全或已修复 |
| `NODE_OPTIONS=--no-experimental-webstorage npm --prefix web test -- --reporter=json --outputFile=<work>/keeper-vitest-20261101.json` | exit 0，158 文件／1268 passed，0 failed／pending；沿用 README 的 Node 26 happy-dom 兼容选项 |
| `npm --prefix web run lint`、`npm --prefix web run typecheck` | 各自 exit 0，无警告 |
| `npm --prefix web run build` | exit 0，213 modules；真实候选 HTML／JS／CSS／notice；保留既有大 chunk 提示，不改构建设置 |
| `CGO_ENABLED=1 TZ=Asia/Shanghai go test -count=1 -json ./cmd/... ./internal/...` | exit 0，29 个有测试包、2462 tests/subtests passed，0 failed、无 cached；1 项既有 macOS skip：`internal/logging/test.TestDedicatedErrorMaintenanceClosesStaleDailyFile` 依赖 /proc/self/fd |
| 三组新增 metadata／bulk／header 定向回归 | UTC exit 0；上海／洛杉矶各 exit 0，分别 26 tests/subtests passed，0 failed／skip。使用 `-run 'TestMetadataSnapshotDoesNotOverwriteCompletedCredentialMutation\|TestCredentialBulkMutationsInvalidateOldMetadataOnAnySuccess\|TestUsageHeader(LimitReachedUpdatesCacheOnlyWhenPresent\|PendingPreservesLatestExplicitLimitReached\|PendingDoesNotOverrideNewerManualLimitReached)'` |
| `CGO_ENABLED=1 TZ=UTC go test -race -count=1 -json ./internal/service/... ./internal/quota/... -run 'Metadata\|Credential\|AuthFile\|UsageHeader\|Priority\|ClaudeHeader'` | exit 0，4 个有匹配测试的包、171 tests/subtests passed，0 failed／skip，无 cached；定向 race，不称为全项目 race |
| `CGO_ENABLED=1 go build -o <temporary>/cpa-usage-keeper ./cmd/server`，随后 `--version` | 均 exit 0，dev；二进制 SHA-256 `f4331f37065a1542d107bbe79ceeb7b3dfb6a587ac53cdce73effb994d87a065`，真实 Go embed，无生产服务启动 |
| 真实组件合成预览 | 两个列表、English／简中／繁中，桌面浅色和 390×844 深色；显示规范别名，focus tooltip 保留原始 backend-api 路径和 Unknown／未知，窄屏 clientWidth/scrollWidth 均 382，tooltip x=64.99..317.01 在视口内，console errors=[]。不是完整登录／业务 E2E，无真实后端请求，fixture／Vite／临时 browser 已清理且 viewport 恢复 |
| 最终 diff／暂存／输入一致性 | 发布前比较全部源码和 embed 的逐文件 digest；不包含临时 preview、dist、node_modules、测试日志、env／runtime 数据；README／台账不改变已验证 runtime |

本轮 manifest `<work>/keeper-validation-manifest-20261101.json` 包含 1074 个源码／测试／lock／构建输入（含 5 个 intended untracked 新文件）、5 个 embed 文件、109 提交 inventory 与实际测试摘要；候选为 base `8753d2ee` 加完整选择性 diff。source digest **`830cadd867c58db3c1496187d136725f3bace9a5048ed9f1ea111f9216636294`**，assets digest **`d8268d1989f557a4373377f95b35647a227020f4c015e0d8ebdfe99a5eccfceb`**。

- `web/dist/.gitkeep`：`e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`
- `web/dist/index.html`：`a455761322b752aabcb330530e795806174d2931c58c4e265b87771204beb172`
- `web/dist/assets/index-CCwzxyoR.js`：`afff9992ca72600c5561c87079beefd088a5245acb568f2bf362e0eb9c28a52a`
- `web/dist/assets/index-OFLChr_n.css`：`834e7a12dca577c92a818e690432f1397ddb55180e128afa8cef8cd995fa2af6`
- `web/dist/third-party-notices.txt`：`3405117543d2887d5244eab04fe389d046a9b6c89a7cafa2863fed95931ad22f`

work 为 `/Users/vpromisex/Files/Codex/2026-10-10/new-chat/work`。未覆盖 Linux／Windows runtime、上述 /proc 日志检查、Docker（仍无 CLI，容器相关批次延期）、全项目 race、生产数据库／账号／queue／reset grant、未采纳 v2 模块。没有通过升级依赖／排除测试／伪造 embed 绕过失败。

### 发布状态与全部待确认（9 项）

仅正常提交／推送三组修复、必要回归与 README／台账；保留 main push CI，既有 tag／manual 的发布触发器未改变。远端 SHA、exact-SHA Actions／check-runs／statuses 的实际结果及清理状态保存于当次运行报告，避免循环台账提交。没有 tag／Release／镜像发布、仓库策略变更、服务器访问或部署，不修改／推送 Proxy。原 checkout 只有再次确认干净且 HEAD 未变后才 fast-forward；推送失败保留唯一候选。

本 skill（`/Users/vpromisex/.codex/skills/codexkeeper-upstream-sync/SKILL.md`） 要求 **“Do not interpret silence, a previous explanation, or an item's presence in the ledger as approval.”** 并通过 fork-contracts 要求 **“Preserve the existing layout, theme and responsive behavior unless the change itself is approved.”** 这让以下依赖项保持待确认，但不阻塞三组独立修复。前 8 项的完整当前行为／方案／收益风险／测试和回退说明仍保留于上一节，本轮逐项状态：

1. **#630 分布图**：仍保留 300／250 px、独立日期／图例与原点击；建议保留现状。需决定是否采用 240／200 px、删行及汇总切曲线整组。收益紧凑，风险日期可见性与点击语义；前端三语言／触摸／键盘／窄屏回归，无 DB，可回退组件。
2. **#595/#621/#642/#649 费用历史**：仍读时估价，建议保留；若批准，采用旧价快照＋备份指纹＋可恢复回填且不减少历史总量、缺历史费用保留未知的兼容方案。收益费用稳定，风险迁移／费用口径；需决定是否切换，完整故障恢复／历史总量检查，回退用已验证备份。
3. **#627 quota 历史**：仍现有周期呈现，建议保留；需决定是否摘要常显、默认折叠并选周期切图。收益易浏览，风险操作变化；不改 DB，测试周期／删除／滚动／焦点，可回退前端。
4. **#629/#635 速度比较**：当前无新比较图，建议不扩展；需决定是否采用“每请求速度均值”及原生 sum/count 可恢复回填／图表。收益性能对比，风险均值口径、历史样本和布局；不减少旧 totals，迁移验证与备份回退。
5. **#638 图表刷新**：仍当前动画／tooltip；可批准受限方案，仅保留成功数据并修动画，不改现有 tooltip 手势。收益少闪烁，风险 query scope／旧数据竞态；需决定该受限范围，成功／失败／手动／自动测试，无 DB。
6. **#655 OIDC**：仍管理员密码／会话；建议保持，可批准默认关闭且启用时必填精确 subject 白名单、保留密码备用、绝不恢复 Key 登录的方案。收益集中登录，风险信任边界／依赖与残留会话；需决定是否加入及 IdP/主体，mock 安全回归，降级先撤销 OIDC session。
7. **#656 时间读取／日均分母**：仍固定 1440 分钟；原生只读桶／事件／缓存日界修复与实际日长分母方案未批。建议明确批准后独立适配，不写库重算；收益 DST 正确，风险 DST 日读数改变。#673 的存储费用投影与 UI 不自动随之获批，需另外保持动态计价／旧界面的兼容拆分与时区 fixtures。
8. **#658 命名／路由**：仍旧 /auth-files／API 字段／偏好；建议拒绝破坏性改名，可批准新旧兼容的英文 Credentials 方案。收益称谓准确，风险 API／URL／偏好兼容；需决定，测试新旧 URL/shape 与三语言，无历史删除，可退回显示层。
9. **新增 #675 按页面和时间限定 API Key 候选。** 来源 `930a0d97138e6ead69b7a222e80b2bdb7296efe0` 及 `6b01c00c698aede39e80940bf49a51e213fb0e96`、`e72a616f064f636bcb231926febb559dc0c4ad67`、`308a41b8fb2148c917eeceac111d56ad277b8914`、`854d750cd5a24e2aef018abd8e37c0a4f4d57b84`。当前下拉来自全量 active roster，不按当前使用窗口缩窄。建议默认保留；如批准，只在现有下拉框中为 Overview／Realtime／Analysis／Request Events 提供只读范围候选，保留已选 key 和无范围 roster 兼容，静默／切范围只失效缓存并在下次打开时加载，手动刷新立即更新；不引入第三方 discovery、Key 登录或额外统计分母改变。收益是长列表更相关；风险是没在该范围用过的 key 不再可见、时间边界／过期候选错误。需要决定是否改变现有候选语义；批准后验证四页面、已选但不在候选、冷／热缓存、手动／自动、UTC／上海／DST 范围和键盘／窄屏交互。无需 DB migration，可退回原 filter hook／API 调用。

除这 9 项外无其他当前待用户决定项。生产者／工具依赖延期与范围外排除不等于等待用户批准；仅解除正式发布条件不会自动引入它们。

## 2026-11-08：审查 main 的 38 个未发布提交，无新增正式版适配

### 仓库、串行执行与覆盖范围

本地 main、origin/main 与 GitHub main 开始时均为 `206182621355bc98575e6470c5bc84e7da2b5985`，工作区干净、ahead/behind 0/0，无未提交 Keeper 适配或无关本地提交。读取了最新 skill、三份 references、两份 README 与完整台账；适用父目录和仓库无 AGENTS.md。活跃任务列表只有当前 Keeper 同步，另有独立 Proxy 同步，不向其他任务发送消息、不跨项目写入。

开始时 common Git directory 内无同步锁。原子锁由长生命周期 PID `35188` 持有，host `Wills-Mac-Studio.local`，run `keeper-20261108-7e51ab39`，开始于 `2026-11-08 05:05:40 +08:00`，并以进程表核实 owner。隔离分支 `sync/keeper-20261108`、worktree `/Users/vpromisex/Files/Codex/2026-10-10/new-chat/work/keeper-sync-20261108` 从上述 fork base 创建；未 stash/reset/clean 用户 checkout，也未把上游 ancestry 合并进 fork。

Releases 列表、latest、tag Git ref API 与 fetch 重新确认最新正式版仍为 v2.0.3／`9db74cfc`。完整新增范围为 `9db74cfc380d11064af80cf1626efd6e3d068217..aa687529e392833e17ad0eb7ccfc4dec8eda0982`，**38 个提交、4 个主线 PR、72 个最终差异文件**，全部未发布；正式版新增为 0。按实际祖先可达性枚举，不能按分支上提交的作者日期排除较早创建但本次才合入 main 的修复。

已审查四组的 PR 理由、最终差异、共享原生调用与回归依赖。组内提交及其父 SHA 全量留证，去重后的新增贡献分别为 #686 的 4、#687 的 16、#690 的 14、#692 的 4。六个 merge 均检查 remerge-diff：五个无额外解决差异；`611196258745f631b5ee7d95a1572ee173d9666d` 只解决 `CredentialDetailTriggers.test.tsx` 的 mock 冲突，保留 API mock、移除旧 i18n mock，不是新的运行时修复。没有实际 revert；trial 字号提交中“可回退”的描述不是 revert。主线合并后的最终树是判断依据，不恢复中途实现或已移除功能。

### 四组新增决定及重评条件

| 来源／精确 merge SHA | 当前行为、分类、依赖及决定 |
| --- | --- |
| [#686](https://github.com/Willxup/cpa-usage-keeper/pull/686)／[`4f4d3dd857bb1fec834aa60b36c43a1e37c20a53`](https://github.com/Willxup/cpa-usage-keeper/commit/4f4d3dd857bb1fec834aa60b36c43a1e37c20a53) | **未发布；排除可选外观扩展。** 新增 WebGL 登录光带、CSS fallback、半透明表面、隐藏页暂停和 reduced-motion 等生命周期；当前静态登录及管理员密码功能不依赖它。没有独立认证修复。不引入动画／透明主题，也不恢复 OIDC、Key 用户登录或 CPAMC embed。只有用户另行要求此外观方案才重新评估，不新增未经请求的改版待办。 |
| [#687](https://github.com/Willxup/cpa-usage-keeper/pull/687)／[`7b2b670f631335c0e2223af769c5abc04d731d8a`](https://github.com/Willxup/cpa-usage-keeper/commit/7b2b670f631335c0e2223af769c5abc04d731d8a) | **部分行为可适用，但未发布；整套卡片改版排除，独立修复延期。** 当前是行式凭据、quota/health 切换及原字体／启停／操作位置；上游改为同时呈现的紧凑卡片并删除旧显示偏好，不能覆盖现有界面。`27be13bd064b814d29473f2c9ab2869961033d9f` 的原生详情入口消失时回到稳定筛选控件、编辑框卸载后微任务判断入口仍连接，可能适用于当前行式 UI；当前编辑框已有同步 fallback，但详情无该 fallback，不能称已等效。待正式发布后，在原行式 UI 中单独复现／适配并验证保存／筛选移走入口、取消、键盘／触摸及关闭动画，不依赖卡片改版。`1e38cba3ae0a2c835c3b3314388042394379ba4f` 的 `trackAnchor` 为 opt-in，只接入本地没有的紧凑 `QuotaResetCountdown`，不因此引入逐帧追踪；后续须有既有 caller 的布局移动问题证据才抽取。 |
| [#690](https://github.com/Willxup/cpa-usage-keeper/pull/690)／[`d0e98252965d7ff34a400847c8cbf2d46182d6ec`](https://github.com/Willxup/cpa-usage-keeper/commit/d0e98252965d7ff34a400847c8cbf2d46182d6ec) | **未发布；排除新增 Models 页、价格区迁移及其他品牌资源；共享 guard 技术延期。** `/api/v1/models` 是管理员保护、no-store 的目录代理；本地已有内部 `/v1/models` fetch，但没有对外目录页，不能将新增功能视为缺失的接口修复。模型家族前缀优先只用于该目录的展示分组，绝不移入原生用量身份判断。价格搜索基于未采纳的 v2 PricingSettings／重算 UI，当前读时计价无相同组件。`3d3d81527f34eec1d2d95836dde26b3d791bd47a` 同时给共享 `ProviderBrandIcon` 映射加 `Object.hasOwn`；本地原生映射也用普通对象索引，待正式发布后单独验证 constructor/toString 等未知值无图标、Codex/Claude 正常且不扩展映射，不因新图标资源整包排除而遗忘这个 guard。 |
| [#692](https://github.com/Willxup/cpa-usage-keeper/pull/692)／[`aa687529e392833e17ad0eb7ccfc4dec8eda0982`](https://github.com/Willxup/cpa-usage-keeper/commit/aa687529e392833e17ad0eb7ccfc4dec8eda0982) | **未发布；当前没有同一弹框路径，外观变化排除。** `2d9e0e8f5ea61a4778afdaee6ac344022fe33b2f` 保留保存中的 alias opener 节点，修复的是 #679 后的 `ApiKeyIdentityCard`／alias modal；本地仍是行内 Input＋Save，无此 modal/opener 被移除路径，不恢复第三方身份发现以套用修复。标题／Key tooltip 删除与 hover 浮起是可选视觉变化，现有复制／显隐和提示保留。若以后用户明确采用卡片编辑路径，须连同 pending success／failure、关闭防护和回焦回归重评。 |

上游 PR 内测试与浏览器结果只用于理解覆盖意图，不能作为本 fork 的通过证据。#687 独立焦点修复与 #690 共享 guard 只等待稳定发布和本地验证，不需要当前用户批准新布局；本轮没有实施未发布补丁。

### 历史待决与 CodexProxy 只读兼容性

- #670 原生协调器／#672 精确端点显示／#676 限流恢复已在 fork `20618262`，不重复移植。#619、#606、#661、total-only 原生处理等现有选择性修复仍保留。
- 只读 Proxy 分支 `codex/user-provider-isolation`、HEAD `5e986f5e432f96abd8abda69a2783cd5abc65b07`；其 `docs/upstream-sync.md` 为其他任务的未提交修改，完全保留。producer／RESP／management routes／key PATCH blobs 仍为 `d91c8a2820cdea5a5212b1bb431d7effe25a8a18`／`33e1dd64696fc4273f2f1fbf6e1446f8fe978dba`／`d2397f42c3c7acee48f97d532ecf28f7d80c49ba`／`b0b4fd4463bc3a17bf809b682595e1c599b00a5a`。
- 继续支持 `/v0/management`、原生 auth-files/fields、Codex/Claude API Key PATCH、AUTH／SUBSCRIBE usage／LPOP usage；key PATCH 仍没有 priority。队列有 request_id、response_headers、flat tokens 和 token_breakdown，没有 execution_id／trace_id／node_kind／is_fork／is_compaction、effective_service_tier、stream、is_native_key／access_provider。没有连接真实管理接口或队列，没有修改／推送 Proxy。
- #623／#644／#620／#669 生产者前提仍不满足；继续延期，不导入强制 execution_id、v8 配置写回或补造历史字段。#671 当前四个原生 executor 仍有明确 handler；未知 executor fallback 仍须实际原生契约与统计／计价证据，不扩展插件或其他 provider。
- #673 仍依赖 #595 的持久化费用、#656 时间读取及 #627 交互，不能直接套用 cost_usd/cost_available 查询或声称性能收益。#675 的候选语义尚未批准，#680 对不存在 hook 的依赖清理仍无本地修复。
- #605／#657／#660／#664 的 Docker／工作流验证条件未解除：`command -v docker` 仍未找到 CLI，不能把已正式发布当作容器验证。没有修改 CI、工具链、依赖或仓库策略。
- xAI／Kimi／Antigravity、排名、Key 用户登录、第三方身份发现、Star History、#668/#682/#683 的可选外观变化仍按既有范围排除，不是等待用户批准的新增需求。

### 文档候选验证、发布边界与未覆盖项

本轮只有台账变化，记录新的完整 38 提交范围、具体原生候选与重评条件，不是空提交或仅更新时间。依照 validation.md 对有意义的文档批次要求，执行 Git 差异／链接对象／范围一致性检查；**未重新执行应用测试、npm ci、前端构建、CGO SQLite 测试或服务端构建**，不将上轮通过数冒充本轮新结果。没有 UI 改动，因此没有新浏览器验收。

逐文件核对候选全部 **1074 个源码／测试／lock／构建配置输入**，与 `keeper-validation-manifest-20261101.json` 完全一致，source digest 仍为 `830cadd867c58db3c1496187d136725f3bace9a5048ed9f1ea111f9216636294`。旧 manifest 的 1268 前端／2462 后端／171 定向 race 通过及 macOS `/proc/self/fd` skip 是 2026-11-01 的历史结果；旧 embed/binary 已随上一轮清理，本轮不声称重建或产生新二进制。依赖审计没有重跑，上一轮 23 项是历史发现，未宣称已修复或当前数量不变。

证据目录仍为 `/Users/vpromisex/Files/Codex/2026-10-10/new-chat/work`：`keeper-review-api-20261108.json` 保存官方 release／tag／main／PR 元数据，`keeper-review-manifest-20261108.json` 保存完整提交父链、分组、remerge 结果与源码指纹；四份 upstream diff 及唯一 merge-resolution diff 一并保留。本轮未执行未采纳代码的集成／迁移／视觉测试，也没有 Linux／Windows／Docker／生产端到端覆盖。

发布只包含本文件，正常推送至已核实的 fork main；当前 main push 为 CI，binary/container 发布仍由 tag 或 manual 触发，无额外自动部署 hook。发布前检查远端与原 checkout 未变、显式暂存路径和完整发布历史。最终提交号、远端回读、exact-SHA CI、原 checkout 更新及清理结果保存在当次运行报告，避免自引用 SHA 的循环提交。推送失败时保留唯一候选；成功后仅清理自有 worktree、分支和 lock。**本轮没有服务器访问、部署、tag／Release／镜像发布或工作流 dispatch。**

### 全部待确认事项（9 项，延续、均未实施）

本轮没有新的人工批准。skill `/Users/vpromisex/.codex/skills/codexkeeper-upstream-sync/SKILL.md` 明确要求 **“Do not interpret silence, a previous explanation, or an item's presence in the ledger as approval.”** 对费用／统计／管理员认证及迁移方案适用其 **“Before changing provider/login scope, the collection protocol, billing/statistical definitions, destructive migration or retention policy, automatic quota-reset-grant use, or substantial architecture/dependencies, discuss a concrete plan unless that plan is already authorized.”**；对界面方案适用 fork-contracts 的 **“Preserve the existing layout, theme and responsive behavior unless the change itself is approved.”**。因此以下具体方案继续待确认；技术延期和明确范围排除不混入此列表。

1. **[#630](https://github.com/Willxup/cpa-usage-keeper/pull/630) 用量分布布局。** 当前 300/250 px、日期行／图例、汇总只看详情。建议保留；可选完整方案是 240/200 px、去两行、汇总切曲线及相应 tooltip。收益紧凑，风险日期可见性和点击语义。需决定保留或采用整组；无迁移，三语言／键盘／触摸／明暗窄屏回归，回退组件并重建。
2. **[#595](https://github.com/Willxup/cpa-usage-keeper/pull/595)／[#621](https://github.com/Willxup/cpa-usage-keeper/pull/621)／[#642](https://github.com/Willxup/cpa-usage-keeper/pull/642)／[#649](https://github.com/Willxup/cpa-usage-keeper/pull/649) 费用历史。** 当前读时估价，改价影响历史估算。建议保持；可选原生方案是验证备份指纹、旧价快照、可恢复费用回填、缺明细费用保留未知，绝不减少旧请求／Token 聚合，只有显式操作才重算。收益历史费用稳定／灵活规则；风险定义、时间与磁盘、迁移恢复。需决定是否采用该不减历史总量方案；验证备份失败／中断恢复／历史总量与费用一致性，回退用验证备份，不能让旧二进制直接开迁移库。
3. **[#627](https://github.com/Willxup/cpa-usage-keeper/pull/627) 配额历史交互。** 当前既有周期呈现。建议保持；可选摘要常显、明细默认折叠、选择周期切图、返回图表滚动。收益易浏览长历史，风险操作与默认内容改变。需决定整组是否采用；无 DB，周期／删除／焦点／触摸／reduced-motion／窄屏回归，回退前端。
4. **[#629](https://github.com/Willxup/cpa-usage-keeper/pull/629)／[#635](https://github.com/Willxup/cpa-usage-keeper/pull/635) 模型速度。** 当前无新增比较图。建议暂不扩展；可选原生每请求 output/latency 与 output/(latency-TTFT) 的 sum/count 均值、可恢复回填及经确认位置的图表，保留旧 totals。收益诊断性能，风险均值口径／缺样本／schema 与布局。需决定是否接受指标、均值及图表；旧 schema／回填重试／无效 TTFT／缓存与 UI 回归，库回退用备份。
5. **[#638](https://github.com/Willxup/cpa-usage-keeper/pull/638) 图表刷新。** 当前动画和 tooltip 手势不变。可批准有限方案：只保留成功数据并修刷新动画，不改现有关闭／触摸／键盘行为、不新增图表。收益少闪烁，风险过期数据和 query scope 竞态。需确认此有限范围；自动／手动、成功／失败、切查询／焦点及明暗窄屏测试，无 DB，可回退前端。
6. **[#655](https://github.com/Willxup/cpa-usage-keeper/pull/655) OIDC。** 当前管理员密码与会话。建议保持；可选默认关闭、启用必填可信 issuer/client 和精确 subject 白名单、保留密码备用，不恢复 Key 用户登录。收益集中认证，风险管理员信任、依赖及残留 session。需决定加入与否及 IdP/主体；mock IdP 拒绝／重放／CSRF／撤销／子路径／限流回归，降级先撤销 OIDC session，schema 回退评估备份。
7. **[#656](https://github.com/Willxup/cpa-usage-keeper/pull/656) 时间读取／日均分母。** 当前固定 1440 分钟，DST/异常午夜读取及缓存边界问题仍在。建议批准后独立适配只读原桶解释、事件／缓存日界和标签，并明确采用实际 1380/1500 等日长分母；不重算历史、不改存储、不带入 v2 费用。收益 DST 正确，风险日读数改变／旧桶兼容。需决定是否接受该范围和实际日长；UTC／上海／纽约／柏林／Santiago／Lord Howe、亚秒／归档／rollup-only／缓存测试，无写库迁移，可回退 reader。#673 不自动获批。
8. **[#658](https://github.com/Willxup/cpa-usage-keeper/pull/658) Credentials 命名／路由。** 当前 /auth-files、旧 API 字段和偏好。建议拒绝破坏性改名；可选英文新称谓并兼容旧 URL／字段／偏好，中文不变。收益称谓准确，风险消费者兼容和重构。需选择保留或兼容方案；新旧 URL/API shape、偏好、quota/reset/stats/request-log 与三语言回归，不删历史，可退显示层。
9. **[#675](https://github.com/Willxup/cpa-usage-keeper/pull/675) 按页面／时间筛 API Key 候选。** 当前全量 active roster。建议保持；可选现有四页下拉仅列窗口已用 key，保留不在候选的已选 key 与无范围 roster，自动／切范围只失效缓存、下次打开加载，手动立即更新。收益列表相关，风险未用 Key 隐藏／边界／缓存过期。需决定是否改候选语义；无迁移，四页、冷热缓存、已选缺失、手动自动、时区/DST、键盘窄屏回归，可退原 hook/API；不增加第三方 discovery 或 Key 登录。

以上九项均不因本轮定时执行或无回复而获批；没有新增待确认事项。#687 焦点与 #690 guard 等未发布原生候选由后续稳定版检查自动复核，不需要用户决定是否破坏现有布局。

## 2026-11-15：v2.1.0 选择性适配

### 范围、并发与历史候选

使用最新版 skill、fork-contracts／validation／publication，重读两份 README、台账、Git 状态／worktrees 和适用 AGENTS.md（父目录及项目均无适用文件）。原 main／远端为 `bc35c468`，没有用户改动或无关本地提交。核对同仓库任务及锁后，以原子锁记录长期 PID 27620、host、run `keeper-20261115-d6cc7913`，在 `sync/keeper-20261115` 隔离 worktree 实施；另一个 Proxy 同步任务不属于 Keeper，没有接管它。发布前再核对远端、原 checkout 与锁归属。

上轮 38 个提交已随 v2.1.0 发布，四组重新判断：#686 登录动画仍排除；#687 只抽取 `27be13bd064b814d29473f2c9ab2869961033d9f` 的原生焦点修复，保留行式凭据、字体／开关／quota 布局及显示偏好，不导入 compact cards；`1e38cba3` 的逐帧 trackAnchor 没有本地 caller。#690 只抽取 `3d3d81527f34eec1d2d95836dde26b3d791bd47a` 的普通对象映射自有属性校验，不恢复 Models、其他品牌、v2 PricingSettings。#692 的 alias modal 本地不存在，仍为行内 Input＋Save，无同一回焦缺陷，保留提示与交互。历史分组与完整来源见 2026-11-08 小节。

新增 53 提交全量列举父链、主线分组并审查最终 diff、PR 理由、测试与共享调用。18 个新增 merge 的 remerge-diff 仅两处非空：`b37c84a1` 合并 router Models 与 live providers，`8af61cf0` 保留 useRequestEventsFeed／useModelPricingData 及测试 import；均属未采纳或待决依赖，无独立原生修复遗漏。没有实际 revert；#710 先删副标题再加 help，以最终树分类。下表贡献数已去重，相加为 53，不按作者日期漏掉较早创建但本次合入 main 的提交。

### 新增稳定版 31 提交

| 来源／精确 merge SHA（贡献数） | 分类、行为、依赖及决定 |
| --- | --- |
| [#693](https://github.com/Willxup/cpa-usage-keeper/pull/693)／`59d6fc166bb9bf83044a1c13866c28e6db69cff2`（2） | **适用。** 原生 full 健康面板两端 tooltip 用 -8px 固定偏移，末端还继承反向 translateX。抽取 `1f9d16eff35579e7e252adbf21c4cf9839c198e2` 的 inset＋border 计算和末端镜像，保留原面板、颜色／字号／响应式。浏览器修前左右偏约 +6／-18px，修后 132 测点均可见、误差 <0.00004px，两端未超出视口。 |
| [#694](https://github.com/Willxup/cpa-usage-keeper/pull/694)／`69da201b683d718082d3bf52288ea5b5b3cc135a`（2） | **排除可选外观。** toolbar API Key hover border 统一，无筛选错误；保留现 UI，不新增改版待办。 |
| [#695](https://github.com/Willxup/cpa-usage-keeper/pull/695)／`621cef1ebee0edb753ce29040c42bdc459c4c99e`（2） | **无相同回归。** 新 compact reset tooltip 的 max-width／换行由 max-content＋nowrap 修复；本地旧行式 `.credentialQuotaResetTooltip` 已 nowrap，位于按钮右侧，无 compact 的 70vw/max-width 覆盖。不引入新卡片规则。 |
| [#696](https://github.com/Willxup/cpa-usage-keeper/pull/696)／`da90f2b6447cb7eb9b3197d3f7a81220707ed067`（14） | **部分适用，其余待确认。** 独立 `ListCPAAPIKeys(ctx)` 改用 `db.WithContext(ctx)`，修复 SQLite 连接池等待时调用方取消无效。临时 SQLite 占住唯一连接，确认 query 等待再取消，修前失败、修后通过；无 SSE／schema／费用依赖。notifier／snapshot/replay／SSE route／live feed／阅读暂停及 CostReadGate／v2 查询依赖属明显架构／交互变化，列第 10 项；一行独立修复不代表整体导入。 |
| [#697](https://github.com/Willxup/cpa-usage-keeper/pull/697)／`d4a01775f601da0ae2389e83d8d5a147f4879c0f`（3） | **排除已移除 provider。** Argon 分组和共享 hasSeparateArgon 分支只用于 Antigravity，还依赖 v2 存量费用；检查 normalize／usage_stats／quota service 后无独立 Codex/Claude 修复，不新增列或恢复 provider。 |
| [#698](https://github.com/Willxup/cpa-usage-keeper/pull/698)／`bf5fb1c05ae0d2c7ec3f80b1d30d5d622b72f287`（4） | **排除未采用页面依赖。** Models／PricingSettings 跨 tab 缓存及写后失效；本地没有 useModelPricingData／目录页，读时计价无相同缓存路径。已包含 e4462577 写后失效复核，不停留于中间实现。 |
| [#699](https://github.com/Willxup/cpa-usage-keeper/pull/699)／`9c18f3af446a1e1ff9f3b5095eebbefd77ff6eed`（2） | **排除未采用组件外观。** 新 SearchInput 的 white-theme clear 图标调整，仅 Models／价格搜索使用，本地没有该文件或 caller。 |
| [#700](https://github.com/Willxup/cpa-usage-keeper/pull/700)／`41b34f12dbef209292765415b860583aad5afc09`（2） | **无相同文件冲突。** modelCatalog.ts 改名避开 ModelCatalog.tsx 的大小写不敏感系统冲突；本地无 Models 模块，不恢复目录页来套改名。 |

### 未发布主线 22 提交

| 来源／精确 merge SHA（贡献数） | 当前适用性、依赖与重评条件 |
| --- | --- |
| [#701](https://github.com/Willxup/cpa-usage-keeper/pull/701)／`0fabaa0485245e05180a89d661662f72bc8fdc7d`（2） | Havana 测试从未来 2026 改历史 2025，避开 tzdata 变化。本地未采用 #656，无 calendar_test.go，全量当前测试无该失败；不改断言／运行时掩盖问题。随 #656 获批后按实际时区资料复核。 |
| [#703](https://github.com/Willxup/cpa-usage-keeper/pull/703)／`ab827c45486cec9a166fd25ad0ecbc971ed5c8dc`（2） | 新卡片／配额历史截图与本地 UI 不同，排除覆盖。 |
| [#707](https://github.com/Willxup/cpa-usage-keeper/pull/707)／`bd208c0521bf142cc24f95dfcfeaa06e5fb8e40c`（2） | Ultra Lite Argon 计入 Antigravity Gemini shared quota，无原生 caller，范围排除。 |
| [#708](https://github.com/Willxup/cpa-usage-keeper/pull/708)／`f152858608463967af69a4ea3f0614e15f2dde2e`（2） | compact card 开关渐变，本地无此 variant，排除可选外观。 |
| [#709](https://github.com/Willxup/cpa-usage-keeper/pull/709)／`a2a3109ec63eaad089fcf23c07ce0f263e76df26`（2） | 共享原生 idle health cell 主题色潜在适用，但未发布，按稳定版策略技术延期；与 #693 箭头独立，本次仍为 #e5e7eb。正式发布后复核明暗对比度与既有 UI。 |
| [#710](https://github.com/Willxup/cpa-usage-keeper/pull/710)／`dbd4d412ec92f9f1412ba2559c6df3499c0fe36c`（3） | 请求记录副标题移到 help，可选交互；当前副标题保留。不导入中间的删除状态，不新增未经请求的外观待办。 |
| [#712](https://github.com/Willxup/cpa-usage-keeper/pull/712)／`636d81126ee79e0c9053061e354f0412714d193e`（5） | Codex SIWC 五个 nullable 元数据字段、decoder／migration／persistence／API／新卡片标签（含换行修正）。原生只读信息潜在可用，但未发布，且当前 Proxy auth-files serializer 无 siwc_bind_supported／siwc_bound／use_siwc／siwc_status／siwc_expires_at。不加无来源列／改变登录范围；正式发布且生产者有字段后再评估兼容增列保存及原 UI 只读显示，不补历史／加动画。 |
| [#711](https://github.com/Willxup/cpa-usage-keeper/pull/711)／`7d288484f9a474b4ec48861f6bce204836f5dc11`（4） | 去每会话 SSE 上限，仅保留全局 64；容量错误初次及 3 次重试后展示，含独立 streak reset 测试。依赖未批准 #696 且未发布，hook 迟到 reject 计数时序仍需浏览器验收；不能称本地已修或限额放宽已批准。#696 决策后按当时稳定版与负载重评。 |

### 原生适配、兼容与历史延期

- #687 在原行式名称入口显式 focus；详情打开时保存入口，刷新／筛选移走入口后关闭回到当前 section 的稳定筛选 checkbox。编辑卸载把连接性判断推迟到提交结束的微任务，兼容同次 commit 删除入口的顺序。正常取消／Escape／关闭动画与焦点陷阱保留，不替换公共 Modal／字段保存逻辑。两类入口消失及名称点击有修前失败回归；浏览器用 Codex auth-file／Claude API Key 合成数据，mock 保存只更新 fixture state。
- #690 映射仅有 codex／claude；constructor／__proto__ 旧实现返回继承对象，已复现并修复；其余未知名称无图标，原生大小写／空白归一化保留，无新 provider 资源。
- 当前 CodexProxy 只读分支 `codex/self-service-oauth`、HEAD `58d64d999f69ea2f2295a3ffb15f34c06549af90`，复核时干净。producer／RESP／management routes／key PATCH blobs 为 `d91c8a2820cdea5a5212b1bb431d7effe25a8a18`／`685eec88ff9ec6b246faf8764b43ae983c327cef`／`569feaf6f3b253980bfb536a6e1d0f9ea4cb7eff`／`eefa18fb0195206c75d1fab30448d10c64403360`。仍兼容 `/v0/management`、原生认证文件、AUTH／SUBSCRIBE usage／LPOP usage、request_id／response_headers／flat tokens＋token_breakdown。API Key PATCH 无 priority，Keeper 不扩展写入；没有修改／推送 Proxy 或连接生产接口／队列。
- #623／#644／#620／#669 生产者前提仍不满足：execution_id／trace_id／node_kind／is_fork／is_compaction、effective_service_tier、stream、is_native_key／access_provider 无来源。继续延期，不强制 execution_id、写回 v8 配置或补造历史。#671 未知 executor fallback 仍需原生契约，不扩展插件／其他 provider。
- #673 仍依赖未批准的持久化费用、时间读取、配额历史交互；#675 候选语义未批准，#680 的 hook 本地不存在。历史 #619／#606／#661／#670 原生／#672／#676 和 total-only 处理保留。#605／#657／#660／#664 容器／工作流批次仍因 Docker CLI 不可用而延期，未改 Docker、依赖／工具链／CI。排名、Key 用户登录、第三方身份发现、xAI／Kimi／Antigravity、Star History 与可选外观按既有范围排除，非待批准新增需求。

### 本候选的验证与输入证据

所有应用检查对同一最终代码／测试／lock／构建配置执行；前端真实 build 后恢复 tracked `web/dist/.gitkeep`，再开始导入 app 的 Go 检查。未复制旧 dist／创建假 embed／加载生产配置或使用真实 DB／队列／凭据写操作／reset grant。工具链 darwin/arm64、Go 1.27.3、Node 26.13.0、npm 11.20.0、Apple clang 21.0.0、CGO_ENABLED=1；SQLite 实际运行，非 CGO=0 验证。

| 检查 | 命令与实际结果（以下最终检查 exit 0，red 单列） |
| --- | --- |
| lock 安装 | `npm --prefix web ci`：239 包，原 lock 未改。内置审计报告 18 项（9 moderate／7 high／2 critical），未自动升级／改 allowScripts；3 个已有安装脚本缺 allowScripts 提示，实际构建通过，不称审计已修复 |
| 定向 red→green | Go `-run '^TestListCPAAPIKeysHonorsInFlightCancellation$'` 修前 exit 1，修后 0；4 个前端文件修前 8 fail／31 pass，修后 39 pass。最初错误 web/src 前缀筛选执行 0 tests，不计回归证据；编辑用例最初顺序未复现，再以 editor 先于 opener 的卸载顺序得到有效 red，未放宽断言 |
| 前端全量 | `NODE_OPTIONS=--no-experimental-webstorage npm --prefix web test -- --reporter=json ...`：1279 pass，158 文件，0 fail／skip。Node 26 workaround 与 README 一致，不跳测试 |
| lint／类型／真实构建 | `npm --prefix web run lint`、`run typecheck`、`run build` 通过。typecheck 不含测试，不能替代 Vitest。Vite 有已有大 chunk 提示，未改阈值隐藏 |
| 后端全量 | `CGO_ENABLED=1 TZ=Asia/Shanghai go test -count=1 -json ./cmd/... ./internal/...`：29 个有测试包、2463 pass（含子测试）、1 skip；另 38 个无测试包。skip 为 `internal/logging/test.TestDedicatedErrorMaintenanceClosesStaleDailyFile`：macOS 无 `/proc/self/fd`，无新增排除 |
| 受影响并发路径 | `CGO_ENABLED=1 TZ=Asia/Shanghai go test -race -count=1 -json ./internal/service/...`：3 个有测试包、415 pass，0 fail／skip |
| 服务端构建 | `CGO_ENABLED=1 go build -o <本轮临时目录>/cpa-usage-keeper ./cmd/server` 通过，`--version` 输出 dev，未启动配置／采集；build info 确认 CGO=1。binary SHA256 `889ff6e7d6cb6e4147449c662177331ec49a05584d53156209e3cff14f7997be`，base＋dirty VCS 信息由完整候选 manifest 解释，不伪称嵌入最终 commit |
| 真实浏览器 | Chromium IAB，本地真实组件／样式，390／1440 px × en／zh-CN／zh-TW × 明／暗，每组 11 桶，共 132 测点。tooltip 可见、两端不越界、无文档横向溢出，箭头误差 <0.00004px。两类详情入口消失后关闭、mock 保存同时移除 editor/opener 均回 stable-filter 且不改勾选，键盘 Enter 开编辑／取消回原按钮。初始 fixture 缺必填 row 字段已修正并 reload，之后无新 console error；早期 fixture 错误与 HMR createRoot 提示原样留证 |

`keeper-validation-manifest-20261115.json` 覆盖 **1091** 个 tracked 输入（源码／测试／lock／构建配置及额外公开资源，不含运行数据／文档）和 **5** 个实际 embed 文件。比旧 1074 清单的公开资源集合更广，不能误认为新增 17 个源码。source digest `1d4e9fde9a7b85bd1abbeeaaca6f2a95f21edd64082a2e3f5ac068a360fed42f`，assets digest `dc52b248133437ae6a818fe99fbf98092579b00dcaa3aec10a16490ac2a4c11c`；暂存前逐文件核对。文档更新不改变应用输入。

证据在 `/Users/vpromisex/Files/Codex/2026-10-10/new-chat/work`：官方 API、完整 91 提交（含旧 38）父链／分组、新 PR diff／remerge、red/green／全量测试、源码／embed／binary manifest、浏览器几何／focus／console 和安全合成 fixture。截图为聊天目录 `outputs/keeper-sync-20261115-narrow-dark.jpg`；临时 Vite 已停止、tab 已关闭、viewport 已 reset，fixture 不入应用提交。

未覆盖：本轮无 Linux／Windows 实际运行、WebKit、实体触摸设备、Docker build 或生产端到端；未采纳 SSE／SIWC／费用迁移／OIDC 等不称已集成验证。macOS `/proc` skip 不用历史 Linux 部署结果冒充本候选通过。

### 发布、部署与本地边界

本批次只含四组适配、必要回归、两份 README／台账。已检查 main push 为 CI，binary release 由 v* tag、dev 由 manual dispatch 触发；容器发布不因本轮普通 main push 自动触发。正常推送已核实 fork/main 后，最终 SHA、远端回读、exact-SHA Actions／check-runs／status、原 checkout 与清理结果保存在本轮 run-result，避免自引用导致循环台账提交。远端／用户工作变更则保留候选、重新整合验证，不覆盖用户改动。

历史部署补充：本地 `keeper-toth-deploy-20261115/run-result.json` 与 server-deployment.json 记载此前单独授权的 toth 部署完成，版本 `bc35c468d8e493aba19ab3d1dc9223f3acb7e918`、地址 `https://cpvn.hoperouter.com/keeper/`。这里只记录已有证据，未在同步期间重新 SSH 或断言服务器此刻状态。**本轮没有服务器访问／部署、tag／Release／镜像发布／workflow dispatch／策略调整或 CodexProxy 修改；GitHub 推送不会升级 toth 运行实例。**

### 全部待确认事项（10 项，均未实施）

本轮没有新的人工批准。skill `/Users/vpromisex/.codex/skills/codexkeeper-upstream-sync/SKILL.md` 明确要求 **“Do not interpret silence, a previous explanation, or an item's presence in the ledger as approval.”** 对费用／统计／管理员认证、迁移与新增 SSE 架构适用其 **“Before changing provider/login scope, the collection protocol, billing/statistical definitions, destructive migration or retention policy, automatic quota-reset-grant use, or substantial architecture/dependencies, discuss a concrete plan unless that plan is already authorized.”**；对界面方案适用 fork-contracts 的 **“Preserve the existing layout, theme and responsive behavior unless the change itself is approved.”**。以下变化待确认，独立修复照常发布；技术延期和明确范围排除不混入此列表。

1. **[#630](https://github.com/Willxup/cpa-usage-keeper/pull/630) 用量分布布局。** 当前 300/250 px、日期行／图例、汇总只看详情。建议保留；可选完整方案是 240/200 px、去两行、汇总切曲线及相应 tooltip。收益紧凑，风险日期可见性和点击语义。需决定保留或采用整组；无迁移，三语言／键盘／触摸／明暗窄屏回归，回退组件并重建。
2. **[#595](https://github.com/Willxup/cpa-usage-keeper/pull/595)／[#621](https://github.com/Willxup/cpa-usage-keeper/pull/621)／[#642](https://github.com/Willxup/cpa-usage-keeper/pull/642)／[#649](https://github.com/Willxup/cpa-usage-keeper/pull/649) 费用历史。** 当前读时估价，改价影响历史估算。建议保持；可选原生方案是验证备份指纹、旧价快照、可恢复费用回填、缺明细费用保留未知，绝不减少旧请求／Token 聚合，只有显式操作才重算。收益历史费用稳定／灵活规则；风险定义、时间与磁盘、迁移恢复。需决定是否采用该不减历史总量方案；验证备份失败／中断恢复／历史总量与费用一致性，回退用验证备份，不能让旧二进制直接开迁移库。
3. **[#627](https://github.com/Willxup/cpa-usage-keeper/pull/627) 配额历史交互。** 当前既有周期呈现。建议保持；可选摘要常显、明细默认折叠、选择周期切图、返回图表滚动。收益易浏览长历史，风险操作与默认内容改变。需决定整组是否采用；无 DB，周期／删除／焦点／触摸／reduced-motion／窄屏回归，回退前端。
4. **[#629](https://github.com/Willxup/cpa-usage-keeper/pull/629)／[#635](https://github.com/Willxup/cpa-usage-keeper/pull/635) 模型速度。** 当前无新增比较图。建议暂不扩展；可选原生每请求 output/latency 与 output/(latency-TTFT) 的 sum/count 均值、可恢复回填及经确认位置的图表，保留旧 totals。收益诊断性能，风险均值口径／缺样本／schema 与布局。需决定是否接受指标、均值及图表；旧 schema／回填重试／无效 TTFT／缓存与 UI 回归，库回退用备份。
5. **[#638](https://github.com/Willxup/cpa-usage-keeper/pull/638) 图表刷新。** 当前动画和 tooltip 手势不变。可批准有限方案：只保留成功数据并修刷新动画，不改现有关闭／触摸／键盘行为、不新增图表。收益少闪烁，风险过期数据和 query scope 竞态。需确认此有限范围；自动／手动、成功／失败、切查询／焦点及明暗窄屏测试，无 DB，可回退前端。
6. **[#655](https://github.com/Willxup/cpa-usage-keeper/pull/655) OIDC。** 当前管理员密码与会话。建议保持；可选默认关闭、启用必填可信 issuer/client 和精确 subject 白名单、保留密码备用，不恢复 Key 用户登录。收益集中认证，风险管理员信任、依赖及残留 session。需决定加入与否及 IdP/主体；mock IdP 拒绝／重放／CSRF／撤销／子路径／限流回归，降级先撤销 OIDC session，schema 回退评估备份。
7. **[#656](https://github.com/Willxup/cpa-usage-keeper/pull/656) 时间读取／日均分母。** 当前固定 1440 分钟，DST/异常午夜读取及缓存边界问题仍在。建议批准后独立适配只读原桶解释、事件／缓存日界和标签，并明确采用实际 1380/1500 等日长分母；不重算历史、不改存储、不带入 v2 费用。收益 DST 正确，风险日读数改变／旧桶兼容。需决定是否接受该范围和实际日长；UTC／上海／纽约／柏林／Santiago／Lord Howe、亚秒／归档／rollup-only／缓存测试，无写库迁移，可回退 reader。#673 不自动获批。
8. **[#658](https://github.com/Willxup/cpa-usage-keeper/pull/658) Credentials 命名／路由。** 当前 /auth-files、旧 API 字段和偏好。建议拒绝破坏性改名；可选英文新称谓并兼容旧 URL／字段／偏好，中文不变。收益称谓准确，风险消费者兼容和重构。需选择保留或兼容方案；新旧 URL/API shape、偏好、quota/reset/stats/request-log 与三语言回归，不删历史，可退显示层。
9. **[#675](https://github.com/Willxup/cpa-usage-keeper/pull/675) 按页面／时间筛 API Key 候选。** 当前全量 active roster。建议保持；可选现有四页下拉仅列窗口已用 key，保留不在候选的已选 key 与无范围 roster，自动／切范围只失效缓存、下次打开加载，手动立即更新。收益列表相关，风险未用 Key 隐藏／边界／缓存过期。需决定是否改候选语义；无迁移，四页、冷热缓存、已选缺失、手动自动、时区/DST、键盘窄屏回归，可退原 hook/API；不增加第三方 discovery 或 Key 登录。
10. **[#696](https://github.com/Willxup/cpa-usage-keeper/pull/696) 请求记录 SSE／阅读暂停。** 当前第一页每 10 秒轮询（`shouldAutoRefreshUsageTab` 仅 eventsPage===1），另可手动刷新；后页不自动刷新。建议采用前先批准独立原生兼容方案：保留 REST／导出／筛选、读时计价及 v0 采集；固定初始 snapshot／有界可重放 cursor，SQLite 提交后通知，按批读取当前 alias／Key 标签；15 秒 heartbeat，有界批次／回放／队列、写超时；浏览历史暂停连接，回顶部恢复，失效／撤销 session 与 app shutdown 关闭并释放。首版保留稳定 #696 的全局 64／每会话 3 上限，不自动采用未发布 #711 的放宽；#711 重试计数先解决迟到回调竞态再评估。无 DB migration，不引入 CostReadGate／v2 存量费用。收益低延迟与阅读稳定；风险长连接／DB 负载、代理缓冲／超时、snapshot/live/history 竞态、重连／过期与暂停语义。需决定保留现有 10 秒轮询，还是批准上述确切原生 SSE 范围和容量策略；需 mock 并发／背压／断连重放／迟到事件／cursor／alias 与价格变化／过期撤销／子路径，以及虚拟列表／键盘／触摸窄屏和代理超时验收。可回退原 endpoint＋前端轮询，无历史重写；部署仍需单独请求。

以上十项不因定时执行、解释过或此前部署请求而获批。#709／#712 等技术延期由稳定版及生产者条件自动触发后续复核，不属于当前人工决策。

## 2026-11-22：v2.1.1 空白健康格主题修复

### 身份、覆盖范围与合并复核

开始时原 checkout／origin/main／GitHub main 同为干净的 `2ee330d77c51f5453e47e725e9cc48e55d411ca5`，ahead/behind 0/0。已读取最新 skill、三份 references、两份 README、完整台账及适用目录，未发现 AGENTS.md。活跃 Keeper 聊天只有本任务；另一项 Proxy 同步属于不同仓库，未接管。common Git directory 的原子锁由长期 Python owner PID `39011`、host `Wills-Mac-Studio.local` 持有，run `keeper-20261122-01a1242c`，开始时间 `05:03:12 +08:00`；工作分支 `sync/keeper-20261122`，隔离 worktree `/Users/vpromisex/Files/Code/RPCodex/keeper-sync-20261122`。没有 stash/reset/clean 用户 checkout 或导入上游 ancestry。

官方 Releases 列表、分支 API、Git ref API 与单独 fetch 对齐：v2.1.1 tag 直接指向 `5c97bee91678e3cd9e75201a8025bfcaadf77681`，不是 target_commitish；发布于上海时间 11 月 15 日 23:08:45。新增范围 `7d288484..e5e8f1a4` 共 **19 提交**：新进入正式版 5、未发布 14。连同上轮未发布 22 个，完整覆盖 v2.1.0 `41b34f12..e5e8f1a4` 的 **41 提交、12 主线组**，其中 v2.1.1 包含 27。旧 22 个的不可变对象／差异与上轮证据一致，重新按现有原生 caller 和正式发布状态分类。

19 个新提交逐一枚举父 SHA、审查四个新 PR 的理由、最终差异与测试依赖，未发现 revert。5 个新增 merge 的 remerge-diff 只有 `b9be5431d600beae7b9bbe761848bc07ce2c8614` 非空：解决 Muse 的套餐映射／测试冲突，使 Power／Maximum 使用 #718 的新 badge，保留隐藏未知套餐断言；属于未采用的 Muse 与未发布标签依赖，无独立原生修复遗漏。最终树而非分支中间状态为判断依据。

### 本次全量分组决定

下表贡献数按 first-parent 增量去重，合计 41；前八组 22 个已于上轮审查，本轮解除“未发布”条件后复核。

| 来源／不可变 merge SHA（贡献数） | 当前行为、依赖、分类与重评条件 |
| --- | --- |
| [#701](https://github.com/Willxup/cpa-usage-keeper/pull/701)／`0fabaa0485245e05180a89d661662f72bc8fdc7d`（2） | 已发布，无同一测试路径：Havana 测试改用 2025 历史回退日；本地未采用 #656，无该 calendar_test.go。随时间方案获批复核，不改现有断言。 |
| [#703](https://github.com/Willxup/cpa-usage-keeper/pull/703)／`ab827c45486cec9a166fd25ad0ecbc971ed5c8dc`（2） | 已发布，排除新卡片／配额历史截图覆盖，当前 README 保留 fork 实际界面与精简说明。 |
| [#707](https://github.com/Willxup/cpa-usage-keeper/pull/707)／`bd208c0521bf142cc24f95dfcfeaa06e5fb8e40c`（2） | 已发布，排除 Antigravity Ultra Lite／Argon。usage_stats 的变化仅在 Antigravity subscription 分支增加 ultra-lite，原生无 caller；不引入持久费用列。 |
| [#708](https://github.com/Willxup/cpa-usage-keeper/pull/708)／`f152858608463967af69a4ea3f0614e15f2dde2e`（2） | 已发布，排除 compact switch 渐变／边框外观；本地使用既有启停按钮，无同一 switch variant，不恢复卡片改版。 |
| [#709](https://github.com/Willxup/cpa-usage-keeper/pull/709)／`a2a3109ec63eaad089fcf23c07ce0f263e76df26`（2） | **适用并适配**子提交 `88c712c71e46523f8c460b100917194910aba7b6`：基础／empty health cell 两处 #e5e7eb 改用既有 --border-secondary。原生认证文件、AI Key 与详情共用 CredentialHealthPanel；旧深色显示亮灰已复现，修后跟随现有主题。保留三种健康颜色、几何、阈值、aria 与操作，不引入 compact layout。 |
| [#710](https://github.com/Willxup/cpa-usage-keeper/pull/710)／`dbd4d412ec92f9f1412ba2559c6df3499c0fe36c`（3） | 已发布，排除可选副标题→help 交互；保留现有可见说明，不复制中间删除态。相应测试变化服务新增 help，无独立原生请求 tooltip 修复。 |
| [#712](https://github.com/Willxup/cpa-usage-keeper/pull/712)／`636d81126ee79e0c9053061e354f0412714d193e`（5） | 已发布但**生产者依赖仍延期**。Codex SIWC 五 nullable 字段、迁移／同步／API／状态卡须成组适配；实际 Proxy serializer 无五字段。待真实提供后，考虑原 UI 只读保存／显示，不补历史或扩展登录。 |
| [#711](https://github.com/Willxup/cpa-usage-keeper/pull/711)／`7d288484f9a474b4ec48861f6bce204836f5dc11`（4） | 已发布，仍依赖待确认 10 的 SSE。去每会话 3 限制、只保留全局 64，容量初次＋3 重试延迟报错；manual refresh 迟到 reject 可提前增加计数的已知边缘问题未消失。发布不等于容量方案获批；当前 10 秒轮询无该 hook。 |
| [#713](https://github.com/Willxup/cpa-usage-keeper/pull/713)／`3f7b595e7a78b876c06a2bd71e554750d8494942`（2） | 新增已发布；依赖 #712，SIWC 字号 12→11、600 字重／1.25 行高，本地无该状态标签。随 SIWC 可用后按旧行式 UI 评估，不单独添加空标签。 |
| [#714](https://github.com/Willxup/cpa-usage-keeper/pull/714)／`5c97bee91678e3cd9e75201a8025bfcaadf77681`（3） | 新增已发布；排除 session hover 浮起、阴影、scroll padding 和三语言标题改名。无认证／session 正确性修复，保留已有会话管理 UI，不恢复已删嵌入／Key 用户路径。 |
| [#718](https://github.com/Willxup/cpa-usage-keeper/pull/718)／`590b5504e0dffc85138c9a0cd8ce4a3035c5c616`（6） | **未发布**；原生套餐识别／显示潜在适用：Claude Max 5x/20x 改 Max/Ultra，Codex pro-lite／pro-5x 映射 pro-10x、promax→pro-50x，增加 Go/Business/Edu；同时隐藏未知套餐、重配 badge 动画与去掉优先级显式取消。暂不移植；正式发布后核实原始 plan 合同与历史值兼容，优先拆分有证据的原生信息修复，保留当前未知 Codex 原值显示和现有编辑交互，不将独立 AccountPool 套餐请求视作 Keeper 改版授权。 |
| [#719](https://github.com/Willxup/cpa-usage-keeper/pull/719)／`e5e8f1a4c85208be29e8ef80f0c262dfbe362a8b`（8） | **未发布且范围外排除**；Meta/Muse DCA 下载、外部 quota POST、provider／subscription registry、品牌／筛选和测试。共享 inspection 只是将 Claude 同一 used-percent 实现改名并增加 Meta，原生没有独立 bug；不恢复已移除 provider、元数据或品牌。内部 merge 冲突已计入此组。 |

### 历史待决与当前 CodexProxy 兼容性

本轮只读 Proxy 的已提交 `codex/self-service-oauth`／HEAD `68988b5f737d784beaf5abee606a194e746513df`，观察时 clean；另一个同步可继续推进自己的隔离候选，本轮未 fetch／修改／推送该仓库。四个合同 blob：producer `d91c8a2820cdea5a5212b1bb431d7effe25a8a18`、RESP `685eec88ff9ec6b246faf8764b43ae983c327cef`、management routes `569feaf6f3b253980bfb536a6e1d0f9ea4cb7eff`、key PATCH `eefa18fb0195206c75d1fab30448d10c64403360`；auth-files serializer blob `258893cdb9828d41975c22e400ad93803072c00e` 未含 siwc 字段。

保持 /v0/management、AUTH／SUBSCRIBE usage／LPOP usage、原生 credential／api-call／reset-quota，队列仍为 request_id／response_headers／flat tokens＋token_breakdown；API Key PATCH 没有 priority。#623／#644／#620／#669 所需 execution/trace/node/fork/compaction、effective_service_tier、stream、is_native_key/access_provider 仍无来源；不强制 execution_id、不回写 v8、不补造历史。#671 仍只有已支持四个原生 executor 的实际合同，不引入任意 fallback。#673 仍依赖未批准费用／时间读取／quota 交互；#675 候选语义未批准，#680 无本地 hook。

#605/#657/#660/#664 容器／workflow 批次继续延期：Docker CLI 仍不可用，没有把正式发布当作验证通过。历史 #619/#606/#661/#670 原生/#672/#676、total-only 及上轮四组修复均保留；未批准的十项未实施。排名、Key 用户登录、第三方发现、非原生 provider、Star History 和可选外观继续按既定范围排除。未连接生产管理端点／队列或 SSH；此结论限于已提交本地源码接口。

### 最终候选验证与输入身份

环境 darwin/arm64、Go 1.27.3、Node 26.13.0、npm 11.20.0、Apple clang 21.0.0，Go 测试／构建显式 CGO_ENABLED=1。仅两处颜色声明属于应用差异，没有新增实现镜像测试。所有 SQLite／队列／quota／凭据测试采用现有临时 fixtures 与 mocks，无生产 .env、数据库、采集队列、真实凭据写操作或 reset grant。

| 本次实际检查 | 退出码／结果 |
| --- | --- |
| `npm --prefix web ci` | 0，239 包、原 lock；audit 18 项（9 moderate/7 high/2 critical），3 个既有安装脚本 allowScripts 提示。未升级／自动修依赖，不声称漏洞已修复。 |
| `NODE_OPTIONS=--no-experimental-webstorage npm --prefix web test -- --reporter=json ...` | 0，158 文件、1279 pass，0 fail／skip；使用 README 的 Node 26 happy-dom 兼容选项。 |
| `npm --prefix web run lint`、`run typecheck`、`run build` | 均 0，真实 Vite build 213 modules，保留既有 >500 kB chunk 提示。typecheck 不替代测试。恢复 tracked 空 .gitkeep 后才开始 Go embedding。 |
| `CGO_ENABLED=1 TZ=Asia/Shanghai go test -count=1 -json ./cmd/... ./internal/...` | 0，29 个有测试包、2463 tests/subtests pass，38 个无测试包，1 skip：internal/logging/test.TestDedicatedErrorMaintenanceClosesStaleDailyFile（macOS 无 /proc/self/fd），无 cached 结果或新增排除。 |
| `CGO_ENABLED=1 go build -o <temporary>/cpa-usage-keeper ./cmd/server`、`--version` | 均 0，输出 dev，build info 确认 CGO=1、darwin/arm64；未加载服务配置。binary SHA256 `6539787c39a5c7ef9355fa128cb4b5963c8b60b1458517eea6d325efc580e09d`。 |
| 真实组件浏览器检查 | Chrome extension，本地合成 Codex／Claude 混合四状态＋全空面板，三语言×明暗×桌面/窄屏共 12 组。修前 empty 两主题均 rgb(229,231,235)，修后 light=rgb(227,225,219)、dark=rgb(58,53,48)；三种有请求状态颜色及 cell 几何不变，无横向溢出、console errors=[]。请求 viewport 1440/390，当前浏览器缩放下实测 CSS 宽 1600/433，以实测值报告；不声称完成精确 390px 验收。 |
| 最终输入／diff 核对 | 1091 个源码／测试／lock／构建配置／公开资源逐文件核对，较 11-15 只改变该 SCSS；5 个真实 embed 文件。临时 fixture 移出源码、Vite 停止、tab 关闭及 viewport reset；应用 diff 仅两处 background。 |

证据在 `/Users/vpromisex/Files/Codex/2026-10-10/new-chat/work`：keeper-review-api-20261122.json、keeper-review-manifest-20261122.json（完整 41 提交父链／12 组／5 新 merge）、四份新 PR diff／remerge、真实测试 JSON／logs、keeper-validation-manifest-20261122.json、keeper-browser-validation-20261122.json 与合成 fixture。source digest `055aa67132c39a1bbe089341aa1f3e5035a9ecdeb2ae85b66bba62a3aea65f1f`；assets digest `9e20f083efc40b743a679212ba3f6ab180f1435508abae8bc05372ce586b78e3`。本轮 digest 明确定义为 path 排序 JSON 对象、紧凑 separators 的 SHA256，不以不同序列化的历史 digest 比较替代逐文件比较。候选身份为 2ee330d7 加选定差异，binary 的 dirty VCS 信息由 manifest 解释，不伪称嵌入未来 commit。README／台账不改变这些 runtime 输入。

未覆盖 Linux／Windows runtime、WebKit／实体触摸、精确 390 CSS px、完整业务页面／生产端到端、Docker 或未采用模块集成。浏览器验证为真实组件 dev bundle，正式前端 build 另行通过，不称浏览器运行的是正式 bundle。仅 CSS 变化，无并发路径改动，本轮不扩大 race；上述 /proc 日志 skip 如实保留。

### 发布与部署边界

发布只包含 #709 两处声明、两份 README 与本台账。main push 当前只触发 CI；binary/container 发布仍仅 v* tag，dev 为 workflow_dispatch。未改工作流／策略、不创建 tag/Release、不发布镜像、不 dispatch、不部署或 SSH、不改 Proxy／AccountPool。历史部署状态保留，不能把本次 GitHub 发布理解为更新 toth。

发布前检查原 checkout／远端未变，显式暂存四文件、核对完整 publication history 及已验证输入。正常推送 fork main 后回读 exact SHA 和 Actions/check-runs/status；真实结果留在本轮 run-result，避免循环自引用文档提交。失败保留唯一候选，成功后只清理自有 worktree／分支／lock；原 checkout 仅在再次确认 clean 且 HEAD 未变后 fast-forward。

### 全部待确认事项（10 项延续，无新增）

本轮没有新的 Keeper 人工批准；AccountPool 的部署、显示邮箱／套餐／渠道和独立查看密码授权不改变 Keeper 的统计／界面／认证范围。skill `/Users/vpromisex/.codex/skills/codexkeeper-upstream-sync/SKILL.md` 明确要求 **“Do not interpret silence, a previous explanation, or an item's presence in the ledger as approval.”** 对费用／统计／管理员认证、迁移与新增 SSE 架构适用其 **“Before changing provider/login scope, the collection protocol, billing/statistical definitions, destructive migration or retention policy, automatic quota-reset-grant use, or substantial architecture/dependencies, discuss a concrete plan unless that plan is already authorized.”**；对界面方案适用 fork-contracts 的 **“Preserve the existing layout, theme and responsive behavior unless the change itself is approved.”**。以下变化待确认，独立修复照常发布；技术延期和明确范围排除不混入此列表。

1. **[#630](https://github.com/Willxup/cpa-usage-keeper/pull/630) 用量分布布局。** 当前 300/250 px、日期行／图例、汇总只看详情。建议保留；可选完整方案是 240/200 px、去两行、汇总切曲线及相应 tooltip。收益紧凑，风险日期可见性和点击语义。需决定保留或采用整组；无迁移，三语言／键盘／触摸／明暗窄屏回归，回退组件并重建。
2. **[#595](https://github.com/Willxup/cpa-usage-keeper/pull/595)／[#621](https://github.com/Willxup/cpa-usage-keeper/pull/621)／[#642](https://github.com/Willxup/cpa-usage-keeper/pull/642)／[#649](https://github.com/Willxup/cpa-usage-keeper/pull/649) 费用历史。** 当前读时估价，改价影响历史估算。建议保持；可选原生方案是验证备份指纹、旧价快照、可恢复费用回填、缺明细费用保留未知，绝不减少旧请求／Token 聚合，只有显式操作才重算。收益历史费用稳定／灵活规则；风险定义、时间与磁盘、迁移恢复。需决定是否采用该不减历史总量方案；验证备份失败／中断恢复／历史总量与费用一致性，回退用验证备份，不能让旧二进制直接开迁移库。
3. **[#627](https://github.com/Willxup/cpa-usage-keeper/pull/627) 配额历史交互。** 当前既有周期呈现。建议保持；可选摘要常显、明细默认折叠、选择周期切图、返回图表滚动。收益易浏览长历史，风险操作与默认内容改变。需决定整组是否采用；无 DB，周期／删除／焦点／触摸／reduced-motion／窄屏回归，回退前端。
4. **[#629](https://github.com/Willxup/cpa-usage-keeper/pull/629)／[#635](https://github.com/Willxup/cpa-usage-keeper/pull/635) 模型速度。** 当前无新增比较图。建议暂不扩展；可选原生每请求 output/latency 与 output/(latency-TTFT) 的 sum/count 均值、可恢复回填及经确认位置的图表，保留旧 totals。收益诊断性能，风险均值口径／缺样本／schema 与布局。需决定是否接受指标、均值及图表；旧 schema／回填重试／无效 TTFT／缓存与 UI 回归，库回退用备份。
5. **[#638](https://github.com/Willxup/cpa-usage-keeper/pull/638) 图表刷新。** 当前动画和 tooltip 手势不变。可批准有限方案：只保留成功数据并修刷新动画，不改现有关闭／触摸／键盘行为、不新增图表。收益少闪烁，风险过期数据和 query scope 竞态。需确认此有限范围；自动／手动、成功／失败、切查询／焦点及明暗窄屏测试，无 DB，可回退前端。
6. **[#655](https://github.com/Willxup/cpa-usage-keeper/pull/655) OIDC。** 当前管理员密码与会话。建议保持；可选默认关闭、启用必填可信 issuer/client 和精确 subject 白名单、保留密码备用，不恢复 Key 用户登录。收益集中认证，风险管理员信任、依赖及残留 session。需决定加入与否及 IdP/主体；mock IdP 拒绝／重放／CSRF／撤销／子路径／限流回归，降级先撤销 OIDC session，schema 回退评估备份。
7. **[#656](https://github.com/Willxup/cpa-usage-keeper/pull/656) 时间读取／日均分母。** 当前固定 1440 分钟，DST/异常午夜读取及缓存边界问题仍在。建议批准后独立适配只读原桶解释、事件／缓存日界和标签，并明确采用实际 1380/1500 等日长分母；不重算历史、不改存储、不带入 v2 费用。收益 DST 正确，风险日读数改变／旧桶兼容。需决定是否接受该范围和实际日长；UTC／上海／纽约／柏林／Santiago／Lord Howe、亚秒／归档／rollup-only／缓存测试，无写库迁移，可回退 reader。#673 不自动获批。
8. **[#658](https://github.com/Willxup/cpa-usage-keeper/pull/658) Credentials 命名／路由。** 当前 /auth-files、旧 API 字段和偏好。建议拒绝破坏性改名；可选英文新称谓并兼容旧 URL／字段／偏好，中文不变。收益称谓准确，风险消费者兼容和重构。需选择保留或兼容方案；新旧 URL/API shape、偏好、quota/reset/stats/request-log 与三语言回归，不删历史，可退显示层。
9. **[#675](https://github.com/Willxup/cpa-usage-keeper/pull/675) 按页面／时间筛 API Key 候选。** 当前全量 active roster。建议保持；可选现有四页下拉仅列窗口已用 key，保留不在候选的已选 key 与无范围 roster，自动／切范围只失效缓存、下次打开加载，手动立即更新。收益列表相关，风险未用 Key 隐藏／边界／缓存过期。需决定是否改候选语义；无迁移，四页、冷热缓存、已选缺失、手动自动、时区/DST、键盘窄屏回归，可退原 hook/API；不增加第三方 discovery 或 Key 登录。
10. **[#696](https://github.com/Willxup/cpa-usage-keeper/pull/696) 请求记录 SSE／阅读暂停。** 当前第一页每 10 秒轮询（`shouldAutoRefreshUsageTab` 仅 eventsPage===1），另可手动刷新；后页不自动刷新。建议采用前先批准独立原生兼容方案：保留 REST／导出／筛选、读时计价及 v0 采集；固定初始 snapshot／有界可重放 cursor，SQLite 提交后通知，按批读取当前 alias／Key 标签；15 秒 heartbeat，有界批次／回放／队列、写超时；浏览历史暂停连接，回顶部恢复，失效／撤销 session 与 app shutdown 关闭并释放。建议首版仍保留 #696 的全局 64／每会话 3 上限；#711 已随 v2.1.1 正式发布，但取消每会话上限尚未批准，且重试计数须先解决迟到回调竞态再评估。无 DB migration，不引入 CostReadGate／v2 存量费用。收益低延迟与阅读稳定；风险长连接／DB 负载、代理缓冲／超时、snapshot/live/history 竞态、重连／过期与暂停语义。需决定保留现有 10 秒轮询，还是批准上述确切原生 SSE 范围和容量策略；需 mock 并发／背压／断连重放／迟到事件／cursor／alias 与价格变化／过期撤销／子路径，以及虚拟列表／键盘／触摸窄屏和代理超时验收。可回退原 endpoint＋前端轮询，无历史重写；部署仍需单独请求。

以上十项不因定时触发、未回复或 AccountPool 的另项授权而获批。#709 已落实；#712/#713 等技术依赖延期与范围外排除不混作人工待决。

## 2026-12-01：审查 v2.1.2／v2.2.0，原生刷新与计价候选修复

### 仓库、并发与完整范围

原 main／origin/main／GitHub 同为 `ea114f81`，clean，无无关本地提交；最新版 skill／三份 references、README、README.zh 和当前台账均已重读，父目录和仓库未发现 AGENTS.md。补充的 CodexProxy 部署指令不授权此同步访问服务器。读取阶段被中断后重新核实状态，之前没有写源码、fetch 或持锁；本轮仅执行一次同步发布流程。开始时无 Keeper 活锁／worktree／后台同步，聊天列表只有本任务，另有独立 Proxy 同步。原子锁 run `keeper-20261201-01a1242c`，长期 owner PID 12961、开始 `2026-12-01 23:29:09 +08:00`；实施在 `sync/keeper-20261201`／`/Users/vpromisex/Files/Code/RPCodex/keeper-sync-20261201`。没有 stash/reset/clean 用户 checkout。

新增范围 `e5e8f1a4..fdbce58d` **210 提交／15 主线 PR／461 最终差异文件**。95 个随 v2.1.2 发布，115 个随 v2.2.0 发布；加上上轮未发布、现进入 v2.1.2 的 #718/#719 共 14 个，覆盖 v2.1.1 至最新正式版的 **224 提交／17 主线组**。两个稳定 tag 直接指向 commit，与 API/fetch 相符；main 恰为 v2.2.0，无未发布增量。不按作者日期漏掉早建分支本次才合入的提交。

全部 210 个 SHA／父链和逐组贡献已保存；分组去重相加为 210。审查 PR 理由、各组最终 diff、原生共享 caller、测试和后续修复，未发现 revert。18 个新增 merge 的 remerge-diff 中只有三处非空：`90f80a97` 的 19 文件解决详情／卡片／quota 展示拆分；`0927ac1a` 的两文件合入新 Pill 控件；`277498fa` 的 10 文件解决 Button／设置卡／Quota History／Key Viewer／样式模块冲突。按最终树检查，均归入对应界面／依赖组，不恢复中间已删除的 identity activity endpoint/index。完整解析保存在本轮 manifest 与 remerge diff；覆盖完成不表示 224 个提交全部集成或未采纳模块通过本地测试。

### 已发布范围的逐组决定

#718（`590b5504`，6）与 #719（`e5e8f1a4`，8）原“未发布”条件已解除。#718 的新套餐原始值在本地仍有可读 Codex fallback，保持旧 pro-lite/pro-5x 与 Claude Max 5x/20x 解释、未知值可见；不强制重新解释旧机器值、隐藏未知套餐、换 badge 颜色或删优先级取消按钮。新 Go/Business/Edu/ProMax 等可原样显示，不宣称具有上游全部规范化标签。#719 Meta/Muse 继续范围排除，不恢复 provider。它们的逐项来源／差异见 11-22 记录；不是已全部适配。

| PR／不可变 merge SHA（新增贡献） | 当前行为、依赖与本次决定 |
| --- | --- |
| [#723](https://github.com/Willxup/cpa-usage-keeper/pull/723)／`82ad42b22cb483a370027559836a02912f9eb040`（32） | 排除可选详情／分模型用量新功能。today/7d/30d API 读 v2 持久费用与新日界，重排累计／近期／quota／model 区；本地读时计价、旧详情布局不覆盖。cache 阈值、富文本 tooltip／range switch 后续修复主要服务新组件；不恢复中途随后删除的 activity endpoint/index。 |
| [#725](https://github.com/Willxup/cpa-usage-keeper/pull/725)／`a0186173c8a740488a81fff78d944a624f62e02f`（2） | 排除 Antigravity Ultra 5x/20x 标签；共享 badge registry 的新增映射无原生 caller。 |
| [#724](https://github.com/Willxup/cpa-usage-keeper/pull/724)／`749298a58f6e923e870c6e1a2e72e10dbbdb01f7`（26） | **部分适配刷新可靠性。** 原生列表定时器不再 abort 正在等待的请求；认证文件与原生 AI Key 对称处理。巡检 hook 合并 generation／controller 归属、手动读取串行、poll 不抢占、完成只通知一次及离页晚响应保护，承接 `5c1aedbe`、`4bc4fd99` 和必要生命周期依赖。排除 card/list 新偏好、拆分布局／工具条／阈值／Muse/SIWC 和新 inspection modal 焦点结构；旧界面／刷新间隔不变。 |
| [#727](https://github.com/Willxup/cpa-usage-keeper/pull/727)／`5cd9ae19d9eb9d1c2e7d3513580e7569da58a409`（24） | 排除共享新 Pill/ChartSurface／palette 和布局改版。溢出／配色修复围绕新控件／未批准速度图；不覆盖旧 responsive 布局或改变 #630/#638 的未批选择。 |
| [#728](https://github.com/Willxup/cpa-usage-keeper/pull/728)／`047ae17d6df33e643af054a47433ac7aec4179aa`（11） | 排除新增 Token Share 缓存率／统计条及样式。Other 的 weighted raw totals 是新增缓存率消费者所需，本地 ribbon 仍仅已有 Token／cost，不存在新行平均值错误；既有总体 cache 统计保留。不为新 UI 添加无消费者 DTO 字段。 |
| [#730](https://github.com/Willxup/cpa-usage-keeper/pull/730)／`aef690e52ca002ec345efd6055b7a2bf79cdedbc`（3） | **待确认 13。** 删除四个拆分维度、六维唯一键、逐桶合并并切表为破坏性迁移；包含 v2 legacy pricing M5/M6 冻结与成本重算依赖。当前十维聚合／历史水位保持，不运行迁移或用 raw 重建。 |
| [#732](https://github.com/Willxup/cpa-usage-keeper/pull/732)／`bfd7d3aae205b3e7410e0319c259dbfe5f3bf0d0`（18） | 依赖延期：quota cycles/segments 持久 Token/cost、独立 checkpoint、90 天后台回填、cost_stale 与重算协调；当前无 cost_usd/cost_available 合同。需先确定 #595/#656，另行核定回填与 retention 语义；#627 的前端交互批准不会自动批准此后端方案。不承诺上游性能收益在本地成立。 |
| [#734](https://github.com/Willxup/cpa-usage-keeper/pull/734)／`40ef5223bdc15f5e3788c9d35a46708a72b6830a`（19） | **部分适配原生时间及 Header 保留。** `62acb390afabfc3d62acef540ddefeab5df3ad80` 在主额度返回后、credits/profile 补查前记 ObservedAt；service 优先用此时间，旧 mock／provider 零值仍回退 now。`955d7983e1eb41063de7aadcb0fdc606d07a4061` 的同周期／时间限定同步适配，避免提前时间戳丢弃补查期间较新 Header 或上一周期尾部。0% 未启动窗口门禁另列待确认 12；不引入 provider registry 扩展／Antigravity/xAI／持久费用／新增 schema。`d7d4b1fe` 的 rejected-zero replacement 回放依赖未采用的 0% 门禁，不单独增加 SupersededHeaders 状态。 |
| [#737](https://github.com/Willxup/cpa-usage-keeper/pull/737)／`80723a1facb0da2a6f45004097f0b1b989170ba4`（2） | **适用。** 计价候选的本地模型需至少一条成功记录；covering model index＋EXISTS，GORM 独立 Statement 支持 Read/Write/transaction。CPA 目录显式列出的模型仍保留，失败请求的实际历史／筛选选项不删除。effectiveModels 传播 ctx，SQLite 等连接取消生效；不改变价格计算定义或数据库。 |
| [#738](https://github.com/Willxup/cpa-usage-keeper/pull/738)／`9c926f1e09d06ec092c6a1e1a6d598e3b2debc9d`（3） | 发布策略／工具验证延期。当前 Linux binary runner 已是 ubuntu-24.04，无 pinned 26.04 的同一 ISA 回归；Docker builder 默认 tags 对齐仍无 Docker CLI 实测。不整体复制 workflows 或改变策略，不冒充 Linux CPU/Docker 验证。 |
| [#740](https://github.com/Willxup/cpa-usage-keeper/pull/740)／`a54b0b1cb0f53e0447b4433422e64fe6b375efef`（6） | **部分适配 ft: 身份保护**：前缀分隔符与 ft: 之间可有空白，保留完整微调 ID，现有 Unicode／普通模型边界不变。可信 provider allowlist／排序另列待确认 11；Gemini effort fallback 非原生无需求，其他家族／LiteLLM provider 扩展不整包恢复。 |
| [#741](https://github.com/Willxup/cpa-usage-keeper/pull/741)／`8138f5470fdaf64a0838b41cefce8b9c83347229`（3） | 依赖待确认 10 的 SSE；当前首次／筛选／翻页已通过普通 HTTP，不存在等待 SSE snapshot 卡 Loading。若批准 SSE，推荐这次 HTTP-first handoff/8s watchdog/退避方案，同时保持动态计价、旧 REST 与原生范围；不引入 CostReadGate。 |
| [#742](https://github.com/Willxup/cpa-usage-keeper/pull/742)／`1f4c395446eec231d357e9992512f58497f61324`（35） | 明确范围外排除：排行榜、GitHub OAuth 注册／上报、UTC snapshots、server identity 与后台同步、Key Viewer／嵌入页面。不恢复已移除功能或新增外部请求；附带纯 hover mixin 不单独引入。 |
| [#743](https://github.com/Willxup/cpa-usage-keeper/pull/743)／`dbfa594d2838508e4a3bff94edd594566b4aeb34`（24） | 排除整套控件／style tokens／PageShell／模块拆分和外观改变。新的 FormField／ConfirmModal／ariaLabelledBy popup caller 本地未采用，既有 Select caller 用显式 ariaLabel；不把新架构 guard 当本地修复。label/Select 整体迁移需既有 caller 复现与保持布局的拆分方案后重评，不以无证据重构替换当前页面。 |
| [#744](https://github.com/Willxup/cpa-usage-keeper/pull/744)／`fdbce58d2701905ec6f79f56b305137f2c6c9b17`（2） | 随 #742 排除；OAuth return_to／seat-limit 与注册轮询只属于已删除 ranking，无原生管理员会话修复。 |

### 兼容与数据边界

只读 CodexProxy 的已提交 `codex/self-service-oauth`、HEAD `6db2d0649f79cf391d9e6431c54d90d8df7ec526`，观察时 clean；producer/RESP/management routes/key PATCH/auth-files serializer blobs 与 11-22 完全相同，依次为 `d91c8a2820cdea5a5212b1bb431d7effe25a8a18`、`685eec88ff9ec6b246faf8764b43ae983c327cef`、`569feaf6f3b253980bfb536a6e1d0f9ea4cb7eff`、`eefa18fb0195206c75d1fab30448d10c64403360`、`258893cdb9828d41975c22e400ad93803072c00e`。仍是 v0 管理与 AUTH/SUBSCRIBE usage/LPOP usage、request_id／response_headers／flat tokens＋token_breakdown；key PATCH 无 priority，SIWC 与执行／tier／stream 等新元数据无来源。本轮没有 fetch／修改／推送 Proxy，也未读取配置或连接服务器、真实管理接口／队列。

#623/#644/#620/#669/#712/#713 仍有生产者前提；#671 未知 executor 仍缺实际原生合同；#673 依赖费用、日界和 quota UI，#675/#680 仍待候选语义。#605/#657/#660/#664 加 #738 容器／workflow 部分仍无本地 Docker 验证。保持旧库 migration、request/token 聚合、费用估算、retention、quota 百分比与重置券显式确认。新增时间字段只在内存 ProviderOutput 使用，不添加 API 字段／schema、不修改历史数据。

### 回归、完整检查与输入身份

- #737 新 SQLite 回归在修复前返回 nonexistent/spaced-nonexistent；修后只包含成功模型，保留 CPA 目录里的本地失败模型，离线回退仅本地成功模型。已核验 query plan 的 model covering/probe index、chained handles、事务回滚。服务测试复现取消连接池等待不生效，修后通过。
- #740 两种元数据源各两个“分隔符＋空白＋完整 ft:”案例，修前 unmatched、修后匹配微调价；旧 Unicode 不 panic／不截错和普通模型边界继续通过。
- #724 两类列表 timer 修前均 abort 操作请求、修后等待原响应且下个空闲周期恢复。巡检合成 hook 23 场景＋列表 2 场景通过。初次整组 red 的 16 失败含未清理旧 pending 引起的级联，另以单独 manual-completion 案例取得独立 red；不把级联数量当 16 个独立 bug。保留新代次／取消／串行等待／失败恢复／只通知一次断言。
- #734 synthetic clock 下 mock 补查延迟 5 秒，修前 ObservedAt 为零，修后记录主响应时刻。真实临时 SQLite 验证 service/history 使用原观察时间推算 countdown；同批队列回归修前丢弃较新／旧周期 Header，修后保留，只替换同周期较旧 Header。最初 service fixture 直接 JSON unmarshal 未设置本地 presence flags，导致无 cycle；修正为契约要求的显式 flags 后通过，未放宽时间／行数断言。

环境 darwin/arm64，Go 1.27.3／Node 26.13.0／npm 11.20.0／Apple clang 21.0.0，Go 显式 CGO_ENABLED=1。所有输入为 synthetic fixtures、临时 SQLite／mock 管理端点／fake clock；不使用生产环境文件、DB、队列、凭据写入或 reset grants。

| 实际检查 | 最终结果 |
| --- | --- |
| npm ci（原 lock） | exit 0，239 包；audit 20 项（10 moderate/7 high/3 critical），未升级、未自动修复或声称已完成安全研判。 |
| Node workaround＋全量 Vitest JSON | exit 0，159 文件／1297 pass，0 fail／skip；NODE_OPTIONS=--no-experimental-webstorage 与 README 一致。 |
| npm lint／typecheck／真实 build | 均 exit 0；恢复 tracked .gitkeep 后才做最终 Go embedding。既有大 chunk 提示保留，无新样式／布局改动。 |
| CGO=1 TZ=Asia/Shanghai go test -count=1 -json ./cmd/... ./internal/... | exit 0，30 有测试包／2477 pass、1 skip；skip 为 internal/logging/test.TestDedicatedErrorMaintenanceClosesStaleDailyFile，macOS 无 /proc/self/fd。新增 quota 纯队列回归使该 parent package 本轮也有测试；没有伪称 cached 为新执行。 |
| 受影响 recursive groups 定向 race | exit 0，8 有匹配测试的包／474 pass，0 fail／skip。命令：go test -race -count=1 -json ./internal/repository/... ./internal/service/... ./internal/quota/... -run 'Pricing\|ModelOptions\|ListUsedModels\|PrimaryQuotaObservation\|PrimaryObservationBeforeSupplement\|TrustedQuotaObservation\|Quota\|Codex\|Claude\|History'。 |
| 较广三组全量 race（额外检查，非通过） | exit 1，仅 TestDecodeRedisUsageMessageReusesExplicitGenerateAllocation 的 AllocsPerRun 断言失败：6 vs 5。未改基线 ea114f81 的独立 clean worktree 中 -race -count=10 同名用例复现失败；没有改／删除／跳过该测试。普通全量包含它并通过；定向 race 按改动合同选择，不称全项目 race 通过。 |
| CGO=1 go build ./cmd/server＋--version | exit 0，dev；真实本轮前端 embed，build info 为 CGO=1，binary SHA256 `8c1fb50ffac568f6fb137510b430c389c5765ef829f65fda9e2142c7977badf2`。 |

最终 source/tests/lock/build/public inputs **1095** 文件，含四个新回归文件；source digest `7478a1cfad97e3f106abacefc817f1720266ce887eee4472b0f01f4dfdb58c23`。5 个真实 embed 文件 digest `139d1eef0796cd3be1140bf2d88a81e661a2441ca741cf654fd18a7de667ad4b`。规则与 11-22 的 path 排序紧凑 JSON 相同，排除文档／runtime／缓存；暂存前逐文件核对。早期主响应时间方案之后增加了同批 Header 依赖，故重新执行最终 Go 全量／受影响 race／构建，不沿用中间候选结果。前端输入未再改变，保留该输入上的完整通过证据。

证据目录仍为聊天 work：keeper-review-api/manifest-20261201.json、15 PR 最终 diff、18 merge-resolution diff、red/green logs、final-go/final-affected-race JSONL、未通过的广泛 race 与 baseline 复现、keeper-validation-manifest/summary-20261201.json。未覆盖浏览器视觉（没有布局／CSS 改动，hook 用真实 React＋mock 测试）、Linux/Windows runtime、Docker、生产端到端／真实账号；未采纳的 migration／pricing policy／rankings 不称已集成测试。全量 race 的上述限制如实保留。

### 发布与部署边界

只提交经过验证的四组部分适配、必要回归、README 和本台账。origin 确认为 fork HTTPS、main push 当前仅 CI，binary/container 只由 tag、dev 只由 manual 触发；不改 workflows、策略、tag、Release、镜像或服务器。推送后 exact SHA/remote readback/Actions/check-runs/status 留在 run-result，不制造文档自引用提交链。原 checkout 仅再次确认 clean/HEAD 未变后 fast-forward；成功后清理自有 candidate/baseline worktrees、临时二进制和锁，失败保留唯一候选。历史部署记录保留，但本轮没有 SSH／部署，也未修改 AccountPool／CodexProxy。

### 全部待确认事项（13 项）

历史十项仍没有新的 Keeper 人工批准；AccountPool 的部署、显示邮箱／套餐／渠道和独立查看密码授权不改变 Keeper 的统计／界面／认证范围。skill `/Users/vpromisex/.codex/skills/codexkeeper-upstream-sync/SKILL.md` 明确要求 **“Do not interpret silence, a previous explanation, or an item's presence in the ledger as approval.”** 对费用／统计／管理员认证、迁移与新增 SSE 架构适用其 **“Before changing provider/login scope, the collection protocol, billing/statistical definitions, destructive migration or retention policy, automatic quota-reset-grant use, or substantial architecture/dependencies, discuss a concrete plan unless that plan is already authorized.”**；对界面方案适用 fork-contracts 的 **“Preserve the existing layout, theme and responsive behavior unless the change itself is approved.”**。以下变化待确认，独立修复照常发布；技术延期和明确范围排除不混入此列表。

1. **[#630](https://github.com/Willxup/cpa-usage-keeper/pull/630) 用量分布布局。** 当前 300/250 px、日期行／图例、汇总只看详情。建议保留；可选完整方案是 240/200 px、去两行、汇总切曲线及相应 tooltip。收益紧凑，风险日期可见性和点击语义。需决定保留或采用整组；无迁移，三语言／键盘／触摸／明暗窄屏回归，回退组件并重建。
2. **[#595](https://github.com/Willxup/cpa-usage-keeper/pull/595)／[#621](https://github.com/Willxup/cpa-usage-keeper/pull/621)／[#642](https://github.com/Willxup/cpa-usage-keeper/pull/642)／[#649](https://github.com/Willxup/cpa-usage-keeper/pull/649) 费用历史。** 当前读时估价，改价影响历史估算。建议保持；可选原生方案是验证备份指纹、旧价快照、可恢复费用回填、缺明细费用保留未知，绝不减少旧请求／Token 聚合，只有显式操作才重算。收益历史费用稳定／灵活规则；风险定义、时间与磁盘、迁移恢复。需决定是否采用该不减历史总量方案；验证备份失败／中断恢复／历史总量与费用一致性，回退用验证备份，不能让旧二进制直接开迁移库。
3. **[#627](https://github.com/Willxup/cpa-usage-keeper/pull/627) 配额历史交互。** 当前既有周期呈现。建议保持；可选摘要常显、明细默认折叠、选择周期切图、返回图表滚动。收益易浏览长历史，风险操作与默认内容改变。需决定整组是否采用；无 DB，周期／删除／焦点／触摸／reduced-motion／窄屏回归，回退前端。
4. **[#629](https://github.com/Willxup/cpa-usage-keeper/pull/629)／[#635](https://github.com/Willxup/cpa-usage-keeper/pull/635) 模型速度。** 当前无新增比较图。建议暂不扩展；可选原生每请求 output/latency 与 output/(latency-TTFT) 的 sum/count 均值、可恢复回填及经确认位置的图表，保留旧 totals。收益诊断性能，风险均值口径／缺样本／schema 与布局。需决定是否接受指标、均值及图表；旧 schema／回填重试／无效 TTFT／缓存与 UI 回归，库回退用备份。
5. **[#638](https://github.com/Willxup/cpa-usage-keeper/pull/638) 图表刷新。** 当前动画和 tooltip 手势不变。可批准有限方案：只保留成功数据并修刷新动画，不改现有关闭／触摸／键盘行为、不新增图表。收益少闪烁，风险过期数据和 query scope 竞态。需确认此有限范围；自动／手动、成功／失败、切查询／焦点及明暗窄屏测试，无 DB，可回退前端。
6. **[#655](https://github.com/Willxup/cpa-usage-keeper/pull/655) OIDC。** 当前管理员密码与会话。建议保持；可选默认关闭、启用必填可信 issuer/client 和精确 subject 白名单、保留密码备用，不恢复 Key 用户登录。收益集中认证，风险管理员信任、依赖及残留 session。需决定加入与否及 IdP/主体；mock IdP 拒绝／重放／CSRF／撤销／子路径／限流回归，降级先撤销 OIDC session，schema 回退评估备份。
7. **[#656](https://github.com/Willxup/cpa-usage-keeper/pull/656) 时间读取／日均分母。** 当前固定 1440 分钟，DST/异常午夜读取及缓存边界问题仍在。建议批准后独立适配只读原桶解释、事件／缓存日界和标签，并明确采用实际 1380/1500 等日长分母；不重算历史、不改存储、不带入 v2 费用。收益 DST 正确，风险日读数改变／旧桶兼容。需决定是否接受该范围和实际日长；UTC／上海／纽约／柏林／Santiago／Lord Howe、亚秒／归档／rollup-only／缓存测试，无写库迁移，可回退 reader。#673 不自动获批。
8. **[#658](https://github.com/Willxup/cpa-usage-keeper/pull/658) Credentials 命名／路由。** 当前 /auth-files、旧 API 字段和偏好。建议拒绝破坏性改名；可选英文新称谓并兼容旧 URL／字段／偏好，中文不变。收益称谓准确，风险消费者兼容和重构。需选择保留或兼容方案；新旧 URL/API shape、偏好、quota/reset/stats/request-log 与三语言回归，不删历史，可退显示层。
9. **[#675](https://github.com/Willxup/cpa-usage-keeper/pull/675) 按页面／时间筛 API Key 候选。** 当前全量 active roster。建议保持；可选现有四页下拉仅列窗口已用 key，保留不在候选的已选 key 与无范围 roster，自动／切范围只失效缓存、下次打开加载，手动立即更新。收益列表相关，风险未用 Key 隐藏／边界／缓存过期。需决定是否改候选语义；无迁移，四页、冷热缓存、已选缺失、手动自动、时区/DST、键盘窄屏回归，可退原 hook/API；不增加第三方 discovery 或 Key 登录。
10. **[#696](https://github.com/Willxup/cpa-usage-keeper/pull/696) 请求记录 SSE／阅读暂停。** 当前第一页每 10 秒轮询（`shouldAutoRefreshUsageTab` 仅 eventsPage===1），另可手动刷新；后页不自动刷新。建议采用前先批准独立原生兼容方案：保留 REST／导出／筛选、读时计价及 v0 采集；按 #741 先用 HTTP 返回初始列表／总数／有界 cursor，再接独立 SSE 增强；SQLite 提交后通知，按批读取当前 alias／Key 标签；15 秒 heartbeat、有界批次／回放／队列、写超时，8 秒握手检测及有上限退避，保证代理缓冲时初始列表仍可用；浏览历史暂停连接，回顶部恢复，失效／撤销 session 与 app shutdown 关闭并释放。建议首版仍保留 #696 的全局 64／每会话 3 上限；#711 已随 v2.1.1 正式发布，但取消每会话上限尚未批准，且重试计数须先解决迟到回调竞态再评估。无 DB migration，不引入 CostReadGate／v2 存量费用。收益低延迟与阅读稳定；风险长连接／DB 负载、代理缓冲／超时、snapshot/live/history 竞态、重连／过期与暂停语义。需决定保留现有 10 秒轮询，还是批准上述确切原生 SSE 范围和容量策略；需 mock 并发／背压／断连重放／迟到事件／cursor／alias 与价格变化／过期撤销／子路径，以及虚拟列表／键盘／触摸窄屏和代理超时验收。可回退原 endpoint＋前端轮询，无历史重写；部署仍需单独请求。

11. **[#740](https://github.com/Willxup/cpa-usage-keeper/pull/740) 价格导入来源政策。** 当前元数据匹配保留未知供应商候选作为兜底，既有原生优先级仍在；本轮只修 ft: 身份，不改变来源集合。建议如需收紧，独立批准“仅可信原厂／官方云，OpenRouter/Vercel 作为最后兜底；未知转售商、订阅套餐和本地零价运行时不参与自动匹配”，只影响预览候选，现有手工价格／历史行不重写，仍需用户显式应用价格。收益减少错误参考价格，风险原先能匹配的自定义模型变为 unmatched、候选排序变化。需决定是否采用该来源政策及允许的云／聚合源；验证两个 catalog、OpenAI/Anthropic、官方变体／微调／Unicode／零价／missing、人工配置不变。无迁移，可回退匹配实现；已显式应用的价格需要另行恢复配置，不能自动反写。

12. **[#734](https://github.com/Willxup/cpa-usage-keeper/pull/734) 未启动 0% 周期记录政策。** 当前主动刷新观察到零已用和滚动 reset 时仍可能建立／移动周期；此次只修时间与 Header 归属，保留该记录语义。建议在独立批次只对未来 manual/scheduled/inspection 的原始确切 0% 观察不创建无实际启动证据的新周期，不移动已有 absolute 锚点；保留真实 UsageHeader baseline、relative→absolute 升级、跨窗口长度和同批 Header 启动证明，并在可信替代被拒绝时回放原 Header。收益减少空周期／边界漂移；风险真实零用量观察不再形成可见周期、原始零与四舍五入零的区别。需决定是否接受此仅向前的新记录规则；不删除／重算历史，不触碰 grant。须做两家原生 provider、各刷新来源、同批／跨批、补查延迟、拒绝后回放、重启／删除／时区与 race 回归。无 schema migration，可回退代码，但已省略的观察不能事后凭空重建。

13. **[#730](https://github.com/Willxup/cpa-usage-keeper/pull/730) 六维 Overview 汇总迁移。** 当前仍十维唯一键，保留 model_alias/response_service_tier/endpoint/executor_type 拆分。建议先保持；若批准，只做原生兼容独立方案：成功且可恢复的备份后按有界 bucket 合并至六维，核对全部历史请求／Token／错误、动态计价读取和消费 API 结果，再原子切换表／索引；不重放 raw、不清空汇总、不重置聚合水位，不顺带批准 v2 存量费用升级。收益可能减少 SQLite 行数／索引开销；风险破坏性切表、磁盘／耗时和失去维度后的消费者兼容。需决定保持还是批准此兼容迁移范围；须以含归档／已删明细的旧库 fixtures、备份失败／中断恢复／事务／逐桶 totals／查询 parity 及性能证明验证。回退必须恢复已验证备份，不能让旧 binary 直接打开新结构库。

上述 13 项没有因定时执行、此前解释或未回复获批；永久范围排除与等待生产者／工具的技术延期不混入人工待决。

## 2026-12-06：审查 v2.2.1，原生额度与可选 Key 明文保护

### 身份、并发与完整覆盖

最新版 skill、三份 references、两份 README 与台账已读，父目录及仓库未发现 AGENTS.md；用户附加 Proxy 部署指令不构成本次服务器访问授权。开始 main／origin/main／GitHub 均为 `b951d737`、clean，仅原 worktree；聊天／进程与 Git common lock 检查没有另一 Keeper 同步。原子锁 `keeper-20261206-01a1242c`，长期 owner PID 53470，开始 05:00:25 +08；候选在 `sync/keeper-20261206`／`keeper-sync-20261206` 隔离实施。没有 stash/reset/clean 用户工作区。

完整 `fdbce58d2701905ec6f79f56b305137f2c6c9b17..f47829741d6a3b65a95eeab8b4cf257a4614cb8b` 共 **45 提交／9 组**，其中正式版至 `ee142df20b04b90d5acf7749e1eff02f932e1113` 为 43，未发布 2。逐 SHA／父链、各组最终 diff、PR 理由、共享 caller 与后续修正均核对；9 个 merge 的 remerge-diff 全空，没有额外合并解决或 revert。范围及完整分组保存在本轮私有 review manifest；不能理解为全量集成。

### 正式版及未发布逐组决定

| PR／不可变 merge SHA（新增贡献） | 当前行为、依赖及决定 |
| --- | --- |
| [#745](https://github.com/Willxup/cpa-usage-keeper/pull/745)／`461369111fdec1fc18364a5145dee5993ef0059a`（2） | **工具验证延期**：Alpine apk upgrade、Go 1.26.11、SQLite driver 1.14.53／SQLite 3.54.1、x/*、Node 24.23.0、i18next 26.3.4、Happy DOM 21.0.4、Vite 8.1.7、Vitest 5.1.2 与 lockfile。当前原生版仍使用 SQLite 3.53.3；本机无 Docker CLI，无法完成 skill 要求的容器验证，上游镜像／CI 输入也不等于本 fork 候选。整个相互关联的依赖批次不标为已修复；有 Docker 或精确候选的等效 CI 后重新适配。未引入 OIDC/x/sync 等本地无用依赖，未运行 audit fix。 |
| [#746](https://github.com/Willxup/cpa-usage-keeper/pull/746)／`f50bf0eab30c167e87621d32245ae82615851c4e`（4） | **范围排除**：Ranking Powered By 图标、链接、tooltip 与 reduced-motion refinements；本地没有排行榜 caller，不导入资源／文案／请求。 |
| [#747](https://github.com/Willxup/cpa-usage-keeper/pull/747)／`01e8c78d63477e5df91e8ce6fb43af8037e0c425`（2） | **原生部分适配**（子提交 `31162f41`）：Codex Desktop 0.173.0-alpha.4.1／build 26.1123.91003，Claude CLI 2.1.334，用于现有 quota usage/profile 与复用模板的显式 reset 请求。沿用端点、beta／originator／account headers 和确认语义；Antigravity/Grok 不恢复。依据上游正式版，不根据本机客户端随意改 fingerprint；mock 出站请求验证，无真实额度调用。 |
| [#748](https://github.com/Willxup/cpa-usage-keeper/pull/748)／`b26000024145ea875c4fbe2033a1ba1a88bf36c4`（2） | **范围排除**：Total Cost 榜、排行 API allowlist／USD BigInt 格式及布局，仅已移除排名消费者使用。 |
| [#749](https://github.com/Willxup/cpa-usage-keeper/pull/749)／`4a637438e487a6a2c2f79a43c141edac746c9f0d`（23） | **部分适配独立原生交互修复**（`7da8ef37`／`5f38b1ad`／`d5655cf2` 的必要子集）：在旧 AuthFileCredentialsSection 中按现有 min(320px,82vw) border-box 宽度限制 right；打开聚焦首个可用项，Tab／Shift+Tab 按 radio 组选中项循环，全部 disabled 时回退 dialog；Cancel／Escape／完成恢复触发器，外部点击保留自然焦点，增加 aria-controls。保留旧按钮／CSS／呈现，未引入 336px 改版、portal 或新的动效依赖。StartupGate 闪现修复在本地**等效无需改动**：App 既有 checking 静默壳且没有 StartupPage。排除 FirstReveal、count-up、section 动画、为新 transform 配套的 portal／Key Viewer 和首揭示门控，既有轮询／布局不覆盖。 |
| [#752](https://github.com/Willxup/cpa-usage-keeper/pull/752)／`7ab75ce937ef62a7cf13657ecf0e8288b6d9f736`（2） | **依赖／范围延期**：静默 unknown plugin executor 需可验证的 v2 breakdown EvidenceTokenBreakdown 路径；本地 resolver 只有 executor／identity／strict 证据，仍按已知四个原生 parser 处理，非原生 producer 被拒绝。不能只删 warning 或新增无来源证据而改变统计路由；等待真实原生新 executor 合同与独立兼容解析方案。当前 anomaly/fallback warning 保留。 |
| [#753](https://github.com/Willxup/cpa-usage-keeper/pull/753)／`a831728962aad637b833fd733ba809f21611af58`（6） | **范围排除**：上报客户端徽标、Overall 榜删除、榜单默认值和 tooltip 重排；无本地原生管理 caller，不导入第三方资源与 Key Viewer。 |
| [#754](https://github.com/Willxup/cpa-usage-keeper/pull/754)／`ee142df20b04b90d5acf7749e1eff02f932e1113`（2） | **原生适配**（子提交 `2edb19b9`）：HIDE_API_KEY_PLAINTEXT 默认 false，config→app→管理员 API settings→现有页面透传；true 时省略 apiKey，标记 hideApiKeyPlaintext，隐藏全局查看和逐项复制，保留 masked display／别名／鉴权。设置响应增加 no-store；false 仍返回原生明文。未引入 plugin source/access_provider 扩展、卡片改版、Key 登录或存储迁移；SQLite／备份仍保留原始 key。配置需要使用者另行设置并重启；本次未部署或修改生产配置。 |
| [#755](https://github.com/Willxup/cpa-usage-keeper/pull/755)／`f47829741d6a3b65a95eeab8b4cf257a4614cb8b`（2，**未发布**） | **单独审查、未集成**：提取 useTooltipDismiss 复用七处 Escape／outside-pointer 逻辑，保留 guard／事件阶段，未添加缺失能力；属于未发布的复用重构，PR 本身尚未实际浏览器验收。现有原生 tooltip/Escape 与先前回归保持，正式发布或实际缺陷出现后重评，不以此重排抽屉。 |

### CodexProxy、历史待决与数据保护

只读 sibling Proxy 已提交源码，分支 `codex/self-service-oauth`、HEAD `6db2d0649f79cf391d9e6431c54d90d8df7ec526`，clean；五个 producer／RESP／management route／key PATCH／auth serializer blobs 与 12-01 相同。仍为 v0 管理、AUTH／SUBSCRIBE usage／LPOP usage、request_id／response_headers 和 flat tokens＋token_breakdown；API key priority 和 SIWC／执行／tier 等延期前提没有消失。不 fetch、修改或推送 Proxy，不 SSH、不读取生产配置、不访问实际队列／数据库／凭据／额度券。

历史 13 项均重新审阅且没有新批准，详细的当前行为、推荐具体范围、收益风险、用户决定、测试／迁移／回退要求保持 [12-01 全部待确认事项](#全部待确认事项13-项)：① #630 分布布局；② #595/#621/#642/#649 费用历史；③ #627 配额历史交互；④ #629/#635 模型速度；⑤ #638 图表刷新；⑥ #655 OIDC；⑦ #656 日界／实际日长；⑧ #658 命名／路由兼容；⑨ #675 按窗口候选；⑩ #696/#711/#741 原生 SSE／容量；⑪ #740 价格来源；⑫ #734 未启动 0% 周期；⑬ #730 六维汇总。没有将 AccountPool 授权或沉默视作批准。#732 依赖费用／日界及独立回填方案，#623/#644/#620/#669/#712/#713 等生产者阻塞保持；#671 与 #752 等待真实原生证据，#680 依赖 #675；历史容器／workflow 延期继续。永久排除与工具阻塞不混为人工待确认。

skill 明确要求 **“Do not interpret silence, a previous explanation, or an item's presence in the ledger as approval.”**；其语义边界要求 **“Before changing provider/login scope, the collection protocol, billing/statistical definitions, destructive migration or retention policy, automatic quota-reset-grant use, or substantial architecture/dependencies, discuss a concrete plan unless that plan is already authorized.”**；fork-contracts 要求 **“Preserve the existing layout, theme and responsive behavior unless the change itself is approved.”**。这使上述 13 项继续待确认，独立修复照常提交发布。

### 测试、构建与输入身份

- `npm --prefix web ci` 退出 0，239 packages；未改 package.json/lock，当前 audit 汇总 21（10 moderate／8 high／3 critical），没有执行逐告警归因或宣称已修复，#745 容器验证阻塞保留。
- 新增前端 red 回归：Key 隐藏、320px 横向安全界和焦点循环共 3 项在旧实现失败；适配后相关 Codex／Claude reset 和 Key interaction 通过。完整 `NODE_OPTIONS=--no-experimental-webstorage npm --prefix web test -- --reporter=json ...` **159 文件／1300 测试通过、0 skip**；lint、typecheck 与真实 Vite build 均退出 0。
- `CGO_ENABLED=1 TZ=Asia/Shanghai go test -count=1 -json ./cmd/... ./internal/...` 最终 **30 测试包／2483 测试（含 subtest）通过、1 skip**；`internal/logging/test.TestDedicatedErrorMaintenanceClosesStaleDailyFile` 因 macOS 无 `/proc/self/fd` 跳过。新的 config 与 API fixtures 首轮缺必填假配置／request-intent header 已纠正，未删除、跳过或放宽断言。SQLite version pin、旧 schema／备份／历史总量及原生 collection 既有回归在完整 suite 内执行。
- `CGO_ENABLED=1 TZ=Asia/Shanghai go test -race -count=1 -json ./internal/quota/... ./internal/api/... ./internal/config/...` **4 测试包／897 测试通过、0 skip**；全部相关 recursive groups。12-01 service allocation 的 broad-race 基线问题未修改，本轮没有重跑无关的 service 全组 race，也不宣称全项目 race 通过。
- 真实 frontend dist 先于 Go app-import 测试；构建后恢复原有 tracked `.gitkeep`，5 个实际 embed 文件与最终重建一致（CSS index-K0jRyoN3、JS index-BThB4nZO）。仅前端注释／README 整理后的最终重建与测试资产相同。`CGO_ENABLED=1 go build -o <仓库外临时文件> ./cmd/server` 与 `--version` 退出 0（dev），不启动采集服务。
- Toolchain：Go 1.27.4、Node 26.14.0、npm 11.21.3、Apple clang 21.0.0，darwin/arm64、CGO=1；Node26 测试按 README 禁用实验 webstorage，没有测试排除。
- CUA 原生 Chrome 访客窗口用仅合成数据的本地 React fixture 验证确认框首焦点、Tab／Shift+Tab、Escape 恢复、alias 保存、隐藏与默认控件、桌面和 DevTools **320px**、明暗主题。未点击真实 grant；fixture 的操作仅内存 mock。截图 `keeper-qa-light320-20261206.png` 留仓库外，访客窗口已关，临时 fixture 不提交。未跑 WebKit／真实触屏、生产端到端、Linux／Windows 运行时、Docker 或线上代理验收。
- 全部 tracked source／tests／构建配置／导入资源等 1079 输入（规则与逐路径 SHA 保存在私有 manifest）摘要 `6f3ec9f73a7398764062809e1fb5faa5e683637ce94315d0aec43998b933a5a7`；embed 摘要 `7eac1d0976bc865f2fb3fc266bf56f1d27afa41ccca2710fcfd17801864dd5d8`；CGO binary SHA256 `b90345cefa77a17d08716d13a4e757e9ccf08dc5a5363e3e37ecb18315623b78`。manifest 使用排序 path→SHA256 map 的 compact JSON 摘要，README／台账不属于 runtime 输入。

### 发布及本地边界

候选仅包含上述三组原生适配、回归与文档；没有上游 ancestry merge。当前 main push 仅 CI，tag／manual 才是二进制与容器发布；未改 workflow／仓库策略，不创建 tag／Release、不 dispatch、不发布镜像。提交／normal push 后按 exact SHA 核实远端与 Actions／checks／status，实际结果保存本轮运行回执；空 checks 不等于 CI 成功。原 checkout 仅在仍 clean 且可安全快进时更新，清理仅本轮隔离 worktree／branch／锁与临时服务。**本轮不部署服务器。**


## 2026-12-06 待确认项目复评

本节给出截至本次复评的有效决定。之前两次记录中的「13 项待确认」是当时状态。用户在本轮授权自行评估并集成有益部分，13 项中 3 项适配、10 项采用现有方案。无待确认事项。

本次从 fork 的 `main` 提交 `45b2a57b6d73b6b1b44d76daf3b357094c033c42` 建立独立工作树。开始时原检出干净，未发现另一项同步，持有本仓库独占锁。按 Asia/Shanghai 记录。复核的 19 个上游变更提交均属于正式版历史，最新正式版仍为 v2.2.1（`ee142df2`），主分支仍为 `f4782974`。此前已审查的两个未发布提交维持原决定，本轮没有推进审查边界。[上游正式版](https://github.com/Willxup/cpa-usage-keeper/releases/tag/v2.2.1) · [已审查的主分支提交](https://github.com/Willxup/cpa-usage-keeper/commit/f47829741d6a3b65a95eeab8b4cf257a4614cb8b)

| 上游项目及提交 | 决定 | 行为及依据 |
| --- | --- | --- |
| [#630 · 2cb53b46](https://github.com/Willxup/cpa-usage-keeper/commit/2cb53b46deb4fc06cc6b8182676101f5285ade48) | 保留分布图布局 | 保留日期、图例和现有高度。汇总入口继续打开详情，读者可以随时看到所选日期。 |
| [#595 · 44c2e390](https://github.com/Willxup/cpa-usage-keeper/commit/44c2e39007f348bc8c3f5ab064765a14df41030d)、[#621 · ecad3013](https://github.com/Willxup/cpa-usage-keeper/commit/ecad3013a335954193aa8facd350e207e2935ab5)、[#642 · b8d0485d](https://github.com/Willxup/cpa-usage-keeper/commit/b8d0485de5808791c502996787140ebce8382d44)、[#649 · 4a9a14ab](https://github.com/Willxup/cpa-usage-keeper/commit/4a9a14aba4ad9c99c19bdcd5ec6aea9d4c726b57) | 保留读时费用估算 | 看板按当前保存价格估算同一批请求。旧明细可能已清理，回填历史价格无法还原当时的真实报价。只有另行定义结算账本、适用起始日和旧账处理方式时再考虑冻结费用。 |
| [#627 · d1d56533](https://github.com/Willxup/cpa-usage-keeper/commit/d1d56533db5bf7c6347b140876a79dccccfb92a8) | 保留配额历史的现有交互 | 继续直接展示已有周期。默认折叠和自动滚动会增加查看常用明细的步骤。 |
| [#629 · e5b5f04b](https://github.com/Willxup/cpa-usage-keeper/commit/e5b5f04b3764d1ffeb654c0df59ef45634f69249)、[#635 · 1b30badb](https://github.com/Willxup/cpa-usage-keeper/commit/1b30badb334caac1b99044f9884b88ca35bcbab2) | 维持现有延迟和首 Token 耗时指标 | 模型生成速度需要新样本、分母、汇总列和历史回填。缺少有效 TTFT 的请求会影响比较，当前保留可解释的现有指标。 |
| [#638 · 1cce5e5b](https://github.com/Willxup/cpa-usage-keeper/commit/1cce5e5b46ecf780db42a2aef0655bf915d529f9) | 集成总览刷新的有限方案 | 卡片、趋势和用量分布仅复用同一查询成功的数据。切换 Key 或时间范围时即时隐藏旧值，迟到的响应不能覆盖新查询，包括切回仍新鲜的缓存。普通刷新失败保留同范围成功值并显示错误，401 清除数据。保留原有提示框手势和图表布局。 |
| [#655 · 59354601](https://github.com/Willxup/cpa-usage-keeper/commit/59354601562d2f466d5816eab1faf96eb505d993) | 沿用管理员密码和会话 | 现有需求由单管理员入口覆盖。引入 OIDC 需要额外维护可信身份源、主体映射及撤销策略。 |
| [#656 · e153b8d8](https://github.com/Willxup/cpa-usage-keeper/commit/e153b8d8e97d5edc2190b3288bb15ea7e1571a78) | 集成原生时间读取和显示修复 | 按真实日期边界查询旧小时桶、日桶、原始事件和缓存。日桶 RPM、TPM 按实际分钟数计算，重复钟面按时刻排序并显示偏移，半小时切换日的小时选择器与 API 使用相同的时间间隔。 |
| [#658 · f298d065](https://github.com/Willxup/cpa-usage-keeper/commit/f298d0654c04b24ab26b17c827aaf4d2a81024ed) | 保留凭据名称和已有路由 | 已有书签、接口字段、偏好和外部调用方继续使用原有名称。单纯改名收益有限。 |
| [#675 · 930a0d97](https://github.com/Willxup/cpa-usage-keeper/commit/930a0d97138e6ead69b7a222e80b2bdb7296efe0) | 保留全部有效 API Key 选项 | 窗口内零调用的 Key 仍可选，管理员可以检查闲置或断流渠道。 |
| [#696 · da90f2b6](https://github.com/Willxup/cpa-usage-keeper/commit/da90f2b6447cb7eb9b3197d3f7a81220707ed067)、[#711 · 7d288484](https://github.com/Willxup/cpa-usage-keeper/commit/7d288484f9a474b4ec48861f6bce204836f5dc11)、[#741 · 8138f547](https://github.com/Willxup/cpa-usage-keeper/commit/8138f5470fdaf64a0838b41cefce8b9c83347229) | 保留请求明细轮询 | 首页每 10 秒刷新，后页支持手动刷新。当前用途无需更短时延，新增 SSE 的连接上限、代理缓冲、断线重放与鉴权失效会增加维护成本。 |
| [#740 · a54b0b1c](https://github.com/Willxup/cpa-usage-keeper/commit/a54b0b1cb0f53e0447b4433422e64fe6b375efef) | 收紧自动价格预览来源 | 两份目录共用来源筛选。可识别的 OpenAI、Anthropic 家族仅采信本家、对应官方云以及兜底的 OpenRouter、Vercel。通用目录保留列入可信名单的按量报价。未知转售、订阅套餐和本地运行时不能给出自动建议，显式零价、缺失价格、地区和微调身份仍分别处理。预览不写价。 |
| [#734 · 40ef5223](https://github.com/Willxup/cpa-usage-keeper/commit/40ef5223bdc15f5e3788c9d35a46708a72b6830a) | 保留精确 0% 的配额观察 | 滚动重置时间可能产生空周期，但零用量也是可查看的观测。省略后无法补回。继续保存零观察，已有观察时间和响应头归属修复仍适用。 |
| [#730 · aef690e5](https://github.com/Willxup/cpa-usage-keeper/commit/aef690e52ca002ec345efd6055b7a2bf79cdedbc) | 保留十维汇总 | 旧库仍能按模型别名、响应服务层级、端点和执行器追溯。没有足以抵消丢失历史维度风险的本地性能证据。 |

### 数据和接口边界

- 自然日可以有 23、23.5、24 或 25 小时。旧汇总行继续沿用各自写入时的键，读取时将午夜跳时的旧日桶映射回所属日期。Overview 与 Latency 各自沿用原小时锚点，无法把旧小时拆分到两个自然日的长日场景使用已有日汇总。修复作用于图表日桶速率及时间查询，整段窗口按 24 小时折算的日均估算仍沿用既有定义。
- 价格预览只给出建议，手工配置可继续使用。一次更新实际价格仍会影响历史费用估算。没有数据库迁移、原始数据回填、归档重写或额度操作。依赖持久化费用和配额历史新交互的 #673 仍超出当前范围。#745 的容器依赖升级维持技术延期。
- 只读核对本地 CodexProxy 已提交源码 `6db2d064`，生产者、RESP、管理路由、Key PATCH 与凭据序列化的五个 blob 和上次一致。Keeper 继续仅采集原生 Codex／Claude，使用 v0 管理接口及 AUTH、SUBSCRIBE usage、LPOP usage。未访问真实队列或服务器。


### 验证

- 前端按锁文件安装，Vitest 全部 161 个文件、1313 项通过。ESLint、TypeScript、Vite 生产构建通过。Node 26 按开发说明禁用了实验性 Web Storage。当前 `npm ci` 报出 21 条依赖审计提示，本轮未升级依赖。
- Go 在 darwin/arm64 上使用 CGO 和实际 SQLite 3.53.3。全量 `go test -count=1 ./cmd/... ./internal/...` 的 30 个有测试包共通过 2598 项（含子测试）。日志测试 `TestDedicatedErrorMaintenanceClosesStaleDailyFile` 因 macOS 缺少 `/proc/self/fd` 跳过。受影响的 repository、timeutil、pricingmetadata 递归 race 通过 729 项，service 的定价、总览及时间相关 race 通过 175 项。全包 race 不在本次验证范围内。
- 实际 Vite 产物先于 Go 测试生成并嵌入服务端，CGO 构建及 `--version` 通过。使用 Go 1.27.4、Apple clang 21、Node 26.14.0、npm 11.21.3。SQLite 回归使用临时数据库、独立预置的旧汇总行和模拟价格目录。覆盖 UTC 亚秒开闭边界、上海校验、重复整点、跳过午夜、半小时切换、冷启动／增量缓存与按当前价读取。使用历史上已发生的哈瓦那重复午夜验证规则，避免将操作系统时区数据库中会更新的预测写成永久测试事实。
- 在真实 Chrome 中加载生产构建，所有 API 使用合成数据。1280 像素浅色和 320 像素深色均验证同查询刷新保留原图表、切 Key 后先隐藏旧值再显示新值，以及回拨区间两端的偏移。没有连接生产服务，未进行 Linux／Windows 运行时、Docker、WebKit 和真实触屏验收。
- 已验证源码、测试、构建输入及图标共 1094 个，SHA-256 汇总为 `0235cd4f667b2c0c82beafcf0fb819a1670763a36f761cf782aa6115545fcda1`。五个嵌入文件的汇总为 `bc1097b4cbb81f72faca0d41914003f573307d7a88a132a39f11a36213242458`。CGO 验证二进制为 `46c697222aefed102df666ff49c7a91dc88b8ef3f70a6fcf03f70aafa32d5fff`。逐路径哈希、测试日志及推送后的精确提交与 CI 回执留在本次运行记录。


## v2.2.2 选择性同步与本地客户看板

通过 GitHub Releases、独立 ref 抓取和提交对象核对主线，v2.2.1 到 v2.2.2 之间无其他稳定版。检查以主线合并结果分组，组内含中间修正和合并提交。表内每个链接指向该组最终上游提交。旧 #745 的容器工具链升级仍需在可运行 Docker 的环境验证，未改依赖。

| 上游提交 | 提交数 | 本地选择和依据 |
| --- | ---: | --- |
| [#755 · f4782974](https://github.com/Willxup/cpa-usage-keeper/commit/f47829741d6a3b65a95eeab8b4cf257a4614cb8b) | 2 | 部分移植。将 Escape 的捕获与清理放入现有 usePortalTooltip。悬停提示先关闭，第二次 Escape 才传给抽屉。保留本地交互，不引入缺失的额度组件。 |
| [#756 · 14f7caea](https://github.com/Willxup/cpa-usage-keeper/commit/14f7caea27a0339d1cf9cc1ba86d86143c52b81c) | 3 | 排除。工作流改名和上游发布任务引用需要一起改动，本项目沿用现有 CI 与标签发布策略。 |
| [#757 · 8eef705f](https://github.com/Willxup/cpa-usage-keeper/commit/8eef705fdb48c5074ad12748ab7a263ffbf29cdf) | 8 | 部分移植 9e135def。Tab 和 Shift+Tab 从页面空白位置返回最上层弹窗。用本地 aria-controls 核实移动搜索框的归属。未改变选择器布局。CSV/XLSX 导入需要历史写入和持久价格，本项目不支持。保留 554ff376 之前明确测试的按聚合重置口径。5e82200a 的额外追踪和别名列不放入客户视图，管理员导出沿用既有字段。 |
| [#758 · ffc50c13](https://github.com/Willxup/cpa-usage-keeper/commit/ffc50c13a04995e85d7e502b359692309303ea3c) | 52 | 排除。演示传输、排行、模拟用户和 Pages 发布独立于真实采集。只读页面从本机已有统计生成，不加载演示服务。 |
| [#759 · 65b02bd6](https://github.com/Willxup/cpa-usage-keeper/commit/65b02bd651a8e957a512bc8d2215711841e65357) | 26 | 技术延期。已核对支持的代理生产者只向 tokens 写出总 cache_creation_tokens，缺少 5m、1h、30m、12h 分档。现有按读时价格估算不使用上游历史成本回填。等生产者具备可信拆分、定价与迁移口径明确后再评估。 |
| [#762 · 9574bafb](https://github.com/Willxup/cpa-usage-keeper/commit/9574bafbe80d36b49b54e5e293aa933129cadc8b) | 2 | 不引入新的 Codex 券选择协议。该功能需要额度列举、指定 ID 兑换、失效后的重选与确认联动。本轮保留管理员现有手动操作，客户页面无额度操作。 |
| [#763 · 5f85ed07](https://github.com/Willxup/cpa-usage-keeper/commit/5f85ed07e0b9ecd4968584f5d250733d42623d01) | 23 | 排除本地账期、手动续期、自动顺延、撤销和排序。其维护日期无法证明订阅可用。4a2a9ab4 针对清除本地订阅后消失的抽屉编辑按钮，该入口在本地不存在。 |
| [#764 · b835dc56](https://github.com/Willxup/cpa-usage-keeper/commit/b835dc560e3229ae7718e45231f6a900cbb30e15) | 8 | 部分移植 1674e2fd。仅为 Claude 保存最近一次主动检查所得的规范套餐和观测时间，保护迟到结果、换号、删除恢复和元数据同步。Codex 继续读取 ID token，保留原生套餐别名。排除依赖成本快照、周周期定价和套餐假设的回报率计算、历史重写、其他供应商与实验页面。 |
| [#773 · 3b9fe1e8](https://github.com/Willxup/cpa-usage-keeper/commit/3b9fe1e862e467b21c8da01062e84203b3132fda) | 5 | 未发布。排除 OMC 能力发现、插件管理接口、ZCode 和相应配额迁移。本地只有原生两类凭据。 |
| [#774 · 1785a02b](https://github.com/Willxup/cpa-usage-keeper/commit/1785a02b67e6d2b0e46e88c9c982495fb8bd02d9) | 3 | 未发布。WorkBuddy 企业和个人余额依赖 #773。排除。 |
| [#775 · 18d6bfe1](https://github.com/Willxup/cpa-usage-keeper/commit/18d6bfe1d431e4a2c20694e092662e1fc0052d80) | 2 | 未发布。Qoder 额度池依赖 #773。排除。 |
| [#776 · cb440410](https://github.com/Willxup/cpa-usage-keeper/commit/cb440410280da3a75432d610679dafabf54bf3a0) | 2 | 未发布。Trae 区域余额、货币和无限权益依赖 #773。排除。 |
| [#777 · 83f31212](https://github.com/Willxup/cpa-usage-keeper/commit/83f31212cba49832e6eaf522e7c71089184699c2) | 2 | 未发布。Doubao Work 点数、卡片次数及估算标记依赖插件。排除。 |
| [#778 · fddb43f1](https://github.com/Willxup/cpa-usage-keeper/commit/fddb43f1648e8a2383cd19f44f6526fa60ebff1b) | 2 | 未发布。OpenCode Zen Free 的独立类型、过滤器和跳过额度检查仅作用于该插件。排除。 |

### 本地适配与验证

- 客户看板默认关闭，开启后每 30 秒在独立目录原子替换单个 HTML 文件。数据库查询按列投影，模板仅接收编号、允许的套餐名、规范供应商和数值统计。使用现有 5 小时缓存，按身份类型和索引区分 OAuth 与 API Key。节点链接仅允许不带路径、查询和凭据的 HTTPS 域名。访问控制由独立静态站点提供。此功能不提供按客户的租户隔离，管理界面及原始导出仍属内部资料。
- 迁移只增加两个可空列，未改变已有计量、归档、采集协议、重置和登录。临时 SQLite 旧表升级及重做保留数据。回退程序可忽略新增列，移除客户站点时需要另行撤下快照。无真实额度请求或重置。
- 先重现悬停提示不能按 Escape 关闭、弹窗失焦后 Tab 逃逸和 Claude 套餐丢失。使用临时库验证换号期间的迟到结果、旧观测、无套餐返回、元数据刷新、同索引不同类型、闲置账号、取消写入、缺失健康缓存和敏感字段排除。
- darwin/arm64，Go 1.27.4、Apple clang 21、CGO=1、Node 26.8.1、npm 11.19.0。`npm --prefix web ci`、`NODE_OPTIONS=--no-experimental-webstorage npm --prefix web run test`（161 文件，1,317 项）、`npm --prefix web run lint`、`npm --prefix web run typecheck`、`npm --prefix web run build` 均退出 0。锁文件未改，安装报告 21 条依赖审计提示。先构建真实 Vite 资产再验证嵌入。
- `CGO_ENABLED=1 TZ=Asia/Shanghai go test -mod=readonly -count=1 -json ./cmd/... ./internal/...` 退出 0，2,603 项通过。原有 TestDedicatedErrorMaintenanceClosesStaleDailyFile 因无 /proc/self/fd 跳过。相同环境对 `./internal/repository/... ./internal/quota/... ./internal/board/... ./internal/config/... ./internal/app/...` 增加 `-race`，退出 0，1,207 项通过。`go build -mod=readonly -o <临时位置> ./cmd/server` 和 `--version` 退出 0。
- 模拟管理端和 RESP 订阅在回环环境验证本机快照周期刷新、模拟调用、Token、子路径和未认证管理请求被拒绝。Chromium 合成样本验证 320、821、1240 像素和明暗主题，未连接外部站点。未在本机运行 Docker、其他系统或真实触屏验证。
- 使用排序路径到 SHA-256 的紧凑 JSON 清单。1102 个源代码、测试和构建输入的汇总为 `205a300ee7a5e9fb903c833781d2ab4fc361211bdb46e7782d0473ee8c147038`。五个嵌入资产为 `4937c0c180ee1b5c95d943f84b5c8adbbc95aa7ae1ae0d58d757c64600e40c09`。验证程序为 `e8776c2a28f39d9bd93e0cae849cdcb0cfef64ba00b0022ce621c5954be96e6b`。
- 以上为本地验证结果。正式推送、远端提交与对应 CI 状态以独立回读为准。未创建标签或 Release，未触发手工发布。

### 客户看板展示补充

本地需求延续上面的审查边界。客户只读快照按 Claude 和 Codex 分组。仅对符合格式的 OAuth 邮箱保留域名和用户名开头最多三位，至少隐藏一位并移除加号标签。排除文件名回退、API Key 显示名及异常地址，不将完整地址传入模板。管理员、现有认证、数据采集和统计口径保持原样。

基线 `2d420b0d`，沿用上述工具链和命令。前端构建、lint、类型检查、1,317 项测试，Go 2,604 项及相关包竞态检测 1,208 项均通过。原 macOS 环境仍跳过 `TestDedicatedErrorMaintenanceClosesStaleDailyFile`。使用模拟服务和临时库验证掩码、健康状态、Token、刷新及管理鉴权，未使用真实凭据。按上节相同方法计算的输入清单 SHA-256 为 `bb7d28b9d1515f984276834b85b6fb4d303915c6520190ba7197dd0dbc305119`，前端嵌入资源散列保持不变。
