# CodexKeeper

[English](README.md)

基于 [CPA Usage Keeper](https://github.com/Willxup/cpa-usage-keeper) 精简的独立统计服务，面向 CodexProxy，只采集原生 **Codex 和 Claude**。保留原版页面布局、图表、浅色／深色主题和响应式界面。

## 保留与移除

保留总览、实时监控、分析、请求明细、导出、Token／缓存／延迟／错误／费用统计、账号名称与别名、Codex／Claude 额度和订阅信息，以及 Codex／Claude 额度历史。管理员密码登录、会话管理、SQLite 存储和备份继续保留。

移除社区与本地排行、排行上报和资料、API Key 用户登录及独立视图、其他供应商的凭证与额度支持、旧队列名称探测、HTTP 采集降级。通过其他供应商转发的 Claude／GPT 模型不会计入原生 Codex／Claude。

直接使用当前 CodexProxy 的管理接口和 RESP 数据流，不需要再向 CodexProxy 集成代码。价格目录仍作为通用数据源使用，供应商专属价格选择规则仅保留 OpenAI／Anthropic。

## 原版 Keeper 交互只读站

可选的只读站复用原版总览、实时监控、分析、请求明细及凭证页面。所有读者都能看到同一节点的模型、请求时间、Token、估算费用和脱敏账号。请只向有权查看这些统计的人开放。额度来自本机已有缓存，可能过期或暂缺。读者无法发起额度刷新、修改配置、读取原始日志或导出数据。

1. 为 `CUSTOMER_VIEW_PORT` 选择空闲的非特权端口。将 `CUSTOMER_VIEW_TOKEN` 设为 32 个随机字节的小写十六进制编码。私有环境文件中的 `CUSTOMER_VIEW_PASSWORD_HASH` 使用单引号包裹的 bcrypt 哈希，访问密码最长 72 字节，须与所有管理凭据分开。端口留空即可关闭。
2. 将独立 HTTPS 站点转发到 `127.0.0.1` 的只读端口。保留原始 Host 与客户会话 Cookie，剥离 Authorization。强制以网关令牌覆盖 `X-Keeper-View`，以连接来源地址覆盖 `X-Keeper-Client`。关闭缓存，隔离管理入口。升级时先验证匿名访问数据接口返回 401，再移除网关 Basic Auth。降级前先恢复网关鉴权。
3. 客户在网页上只输访问密码。会话仅对当前域名有效，最长保持 7 天。退出或服务重启后需要重新登录。验收时检查 `/auth-files` 的脱敏账号及 `/settings` 的 404。站点导航链接仅适用于可选的静态快照。

### 可选的统一登录

设置 `KEEPER_UNIFIED_LOGIN=true` 后，两种角色都从上述 HTTPS 站点的根路径登录。登录页只要求密码，角色由服务端判定。客户使用独立的访问密码，仅可查阅脱敏数据。管理员使用已有的 `LOGIN_PASSWORD_HASH` 或 `LOGIN_PASSWORD`，可访问完整管理功能，沿用管理会话有效期。若两种密码同时匹配，登录会失败。请先用不同的密码分别验证客户与管理员权限。

启用前关闭静态快照，启用管理员认证，并为交互站配置上述三项参数。网关须保留请求方法、原始 Host 和会话 Cookie，覆盖内部请求头并禁用缓存。旧 `APP_PORT` 只留下 `APP_BASE_PATH` 下的 `/healthz`，请撤销原管理入口的公网转发。切换后需重新登录，退出后再输入另一套密码即可切换角色。关闭该选项会恢复原管理监听器，回退前须确认其访问范围。

## 独立的客户只读看板

每个实例可以从本机已有统计生成一份脱敏 HTML。默认关闭。页面显示当前启用的原生账号编号、已知套餐、近 5 小时调用与成功率、每 10 分钟的健康状态，以及账号累计 Token。闲置账号显示无调用。账号编号只在本实例内有效。

1. 创建专用空目录，设置 `CUSTOMER_BOARD_DIR` 为它的绝对路径。Keeper 要有写权限。输出文件为 `keeper-status.html`，Unix 权限为 `0640`。可以通过目录的 setgid 位让静态服务器的专用只读组继承读取权限。
2. 如需切换节点，在 `CUSTOMER_BOARD_SITES` 填写空格分隔的 HTTPS 站点，例如 `https://one.example.org https://two.example.org`。这些链接对所有读者可见。保持测试站点独立。浏览器仅在用户选择链接后访问相应站点。
3. 客户域名用独立 HTTPS 站点及独立访问控制，只允许访问该文件。其余路径拒绝访问。建议返回 `Cache-Control: private, no-store`。禁止将客户域名反代到 Keeper 管理端，禁止提供数据目录或目录列表。管理员登录、接口及导出仍包含内部资料，不应将管理员密码或会话交给客户。
4. 启用后每 30 秒更新本地文件，写入失败会保留上次的完整页面。检查页面上的快照时间。关闭时先撤下站点，再清空配置并清理已发布的文件。关闭生成不会自动撤回旧文件。

**同一站点的所有读者看到相同的节点统计。** 共用账号的调用会一起计入，不能据此向单个客户计费。需要每个客户只能看自己的数据时，请勿开放此页面。页面按 Claude 和 Codex 分组。OAuth 邮箱仅保留用户名的前 0 至 3 位与域名，例如 `abc***@gmail.com`。至少隐藏一位，去除加号标签。无法识别邮箱时只显示编号。模板不接收完整邮箱、任意别名、凭据文件名、API Key、提示词或请求明细。没有增加登录角色、收费接口、采集订阅或跨节点同步。

本次选择性适配 [v2.2.2](https://github.com/Willxup/cpa-usage-keeper/releases/tag/v2.2.2)。提示框先于抽屉响应 Escape，弹窗操作失焦后可用 Tab 返回。已有的主动额度查询取得 Claude 套餐后，本地会保留最近一次有效结果。该标签不能证明订阅仍有效。没有额外发起额度查询。旧数据库升级仅为账号表增加两个可空字段，已有明细和累计值不变。

## Docker 内网部署

每个 CPA 实例只运行一个 Keeper 采集器。CodexProxy 需要开启 `usage-statistics-enabled: true`，允许 Docker 网络访问管理接口，并配置管理密钥。这里使用的是管理密钥，不是调用模型的客户端 API Key。

```sh
cp .env.example .env
# 在 .env 中填写 CPA_MANAGEMENT_KEY 和私有 LOGIN_PASSWORD。
# 如果 Docker 网络名称不同，设置 CPA_DOCKER_NETWORK。
docker compose --project-directory . -f deploy/docker-compose.example.yml up -d --build
```

示例加入已有的 `sub2api-production_default` 网络，通过 `cpa:8317` 访问 CodexProxy。容器名或端口不同，请修改 Compose 中的地址。镜像从本项目本地构建，不会拉取原版 Keeper。`./data` 持久化保存数据库、日志和备份。

建议使用新的数据目录。本项目不提供旧 Keeper 历史导入，也不会自动清空已有数据库；保留历史数据库迁移以便安全升级，因此复用旧数据库可能仍会展示其中已有的其他供应商数据。

**采集不需要域名。** 页面默认只映射到宿主机 `127.0.0.1:8080`，可用 SSH 隧道访问，也可通过 HTTPS 反向代理提供远程访问。独立域名是可选项；使用 `/keeper` 子路径时设置 `APP_BASE_PATH=/keeper`，反向代理应保留此前缀。`CPA_PUBLIC_URL` 用于页面中的“返回 CPA”链接。

普通 HTTP 反向代理不能转发 RESP 数据流，采集地址保持 Docker 内网的 `REDIS_QUEUE_ADDR=cpa:8317`。

如需与 CodexProxy 使用相同管理密码，可将 `LOGIN_PASSWORD` 留空，把 CodexProxy 的 bcrypt `remote-management.secret-key` 填入 `LOGIN_PASSWORD_HASH`。在 `.env` 中用单引号包住哈希值，避免 `$` 被替换。两种密码配置只能选择一种；以后修改 CPA 密码时，也需要更新 Keeper 的哈希。

如需在 Keeper 中查看和下载 CPA 请求日志，设置 `CPA_REQUEST_LOG_ACCESS_ENABLED=true`，默认关闭。CPA 中必须已有对应日志；日志可能包含请求和响应内容。

## 采集机制

先订阅 `usage`，再用 `LPOP usage` 补收积压记录；断线后重复此流程。有效记录先写入 SQLite 收件箱，再做统计。数据库写入失败时重试已经收到的同一批记录，初始间隔由 `REDIS_QUEUE_RETRY_INTERVAL` 控制，默认 1 秒。

上游协议没有持久化确认机制，进程在接收与落库之间崩溃仍可能丢失记录。错误事件只有实时推送，没有积压补收。请保持采集器持续运行。

## 选择性同步上游

已选择性适配上游截至 [v1.15.11（`71a41cc2`）](https://github.com/Willxup/cpa-usage-keeper/commit/71a41cc2d1cce8d75b42473adf31f2616ad8085e) 的相关更新，继续仅支持 Codex／Claude；延期与排除项见[同步台账](docs/upstream-sync.md)：

- 额度刷新失败会替换旧的成功快照，延迟返回的缓存不会覆盖更新的手动刷新结果。
- 请求详情根据已有元数据标记流式响应；缺失时保留“未知”，并可通过可聚焦提示查看完整端点。User-Agent 支持复制完整值，不受页面截断影响。
- 原生 Codex 消息仅提供总 Token 时，保留上报总量，不补造输入／输出分类，也不按未知分类估算费用。只影响新接收记录，不回填历史。

- Claude 响应头额度更新、5 小时／7 天额度历史、部分窗口合并修复，以及 Max 5x／20x 订阅标识。历史从新观察数据开始积累，不补算此前的额度记录。
- Codex 订阅到期查询及 Codex／Claude 请求头更新。
- 上游账号提供可用额度重置券时，支持 Claude 重置；必须在界面选择并确认后才会使用。
- 凭据统一编辑、焦点恢复和供应商筛选直达链接。优先级仅支持原生认证文件；当前 CodexProxy 不支持 API Key 优先级写入，其编辑框保留别名与启停。
- Token 堆叠图、占比色带、实时延迟散点图，以及元数据差异同步和延迟聚合优化。

当前用量分布图布局保持不变。执行／会话节点元数据存储等待支持的 CodexProxy 输出对应字段后再评估；采集继续兼容当前以 request ID 标识的消息。

另已审查 v2.0.0、v2.0.1，并独立移植两项修复：弹窗延迟初始聚焦不再抢走已被校验聚焦的字段；UTC 下 90 天截止日零点后的小数秒记录留在热表。这不是升级到 v2；费用持久化、历史重建、CPA v8 管理接口、OIDC、路由改名及新增图表交互均未引入，逐项决定与验证限制见台账。

继续选择性移植 v2.0.2 的原生修复：响应头明确恢复 Codex 限流状态时更新缓存，旧标记不能覆盖较新刷新；成功修改凭据后，旧元数据快照不能覆盖本地结果；两处请求列表共用精确端点别名显示，原始端点及导出不变。已审查 v2.0.3，不引入可选布局改动、第三方身份发现或当前生产者没有的元数据字段。

选择性适配 v2.1.0 的四组独立修复：凭据详情／编辑入口消失时恢复焦点，健康提示框箭头对齐两端时间桶，品牌图标拒绝对象继承属性名，以及 API Key 列表等待 SQLite 时响应调用方取消。请求明细首页每 10 秒轮询，翻到后页暂停自动刷新。

另已审查 v2.1.1，独立适配空白健康格的主题色修复：无请求时间桶跟随现有明暗主题，成功／警告／失败颜色不变。SIWC 继续等待支持的 CodexProxy 提供元数据，现有轮询与凭据布局保留。

已审查 v2.1.2／v2.2.0，独立适配凭据刷新／巡检竞态保护、计价候选排除仅失败的本地模型并响应查询取消、渠道前缀带空白时保留微调模型身份，以及主额度观察时间与较新响应头的保留修复。历史总量、计价、界面和轮询保持原有行为；逐项决定见同步台账。

已选择性审查 v2.2.1：更新原生额度请求的客户端头，修复重置确认框窄屏越界与键盘焦点逃逸。设置 `HIDE_API_KEY_PLAINTEXT=true` 并重启后，API Key 设置接口省略明文、界面隐藏查看／复制按钮，脱敏值与别名编辑保留。默认关闭；此选项不加密 SQLite 或备份。排行榜与入场动效继续排除，依赖升级等待所需容器验证，完整边界见台账。

总览刷新时保留当前查询的趋势，切换 API Key 或时间范围时清除旧值。自然日图表按项目时区计算，回拨时重复的钟面时间显示 UTC 偏移。价格导入预览优先采用可识别原生模型的原厂及官方云报价，OpenRouter、Vercel 可作兜底。只有未知转售商、订阅套餐或本地运行时报价的模型需要手工定价。保存价格后，历史费用继续按当前价格估算。

已有数据库首次升级会先备份，再将每桶延迟散点样本上限从 2500 缩为 1000；总计数、最大值和分位数统计结构保留。实时 API 用延迟散点数据替换原响应分布字段，外部调用方需要随 Keeper 一起适配。

`USAGE_RAW_RETENTION_DAYS=0` 默认永久保留归档明细；设置为 90 或以上，才会按请求时间清理过期归档。热表始终保留 90 个本地自然日，历史汇总与备份使用各自保留策略。已删除的明细无法用于后续重算。小于 90 的非零值会回退为永久保留并记录警告。

## 本地开发与检查

需要 Go 1.26+、支持 CGO／SQLite 的 C 编译器和 Node.js 24。

```sh
npm --prefix web ci
npm --prefix web run build
go run ./cmd/server --env .env --host 127.0.0.1

go test ./cmd/... ./internal/...
go build -o /tmp/codexkeeper ./cmd/server
npm --prefix web run typecheck
npm --prefix web run lint
npm --prefix web test
```

Node.js 26 的内置 localStorage 与现有 happy-dom 测试环境冲突，测试时使用：

```sh
NODE_OPTIONS=--no-experimental-webstorage npm --prefix web test
```

为减少无关改动，Go 模块名和内部二进制名称仍为 `cpa-usage-keeper`；项目链接和版本检查已指向 `vpromise/CodexKeeper`。

MIT 协议，保留原项目贡献者版权，见 [LICENSE](LICENSE)。
