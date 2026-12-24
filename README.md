<p align="center">
  <img src="https://raw.githubusercontent.com/DGZSbot/ai-icon/refs/heads/main/WorkBuddy.png" alt="WorkBuddy2API" width="120">
</p>

<h1 align="center">WorkBuddy2API Panel</h1>

<p align="center">
  <b>把腾讯 CodeBuddy 账号变成 OpenAI 兼容 API 的多账号网关 · 附 Web 控制台</b><br>
  Web 面板 · OAuth 浏览器登录 · 账号池轮转 · 熔断与冷却 · 会话粘性 · **联网检索** · 定时签到 / 活跃 / 旅行 / 保活 · <b>成长任务一键完成（17/18）</b> · 流式 / 非流式
</p>

<p align="center">
  <img alt="Go" src="https://img.shields.io/badge/Go-1.26.10-00ADD8?logo=go&logoColor=white&style=flat-square">
  <img alt="API" src="https://img.shields.io/badge/API-OpenAI%20%7C%20Anthropic-412991?style=flat-square">
  <img alt="Deploy" src="https://img.shields.io/badge/Deploy-Single_Binary%20%7C%20Docker-2496ED?style=flat-square">
  <img alt="License" src="https://img.shields.io/badge/License-MIT-green?style=flat-square">
</p>

---

> **本项目是 [Sliverkiss/workbuddy2api](https://github.com/Sliverkiss/workbuddy2api) 的增强分支**（fork）。
> 在上游基础上重构了可视化运维层；对上游的同步止于其停更前的最后一次更新（`ea8b1e5`），此后由本分支独立演进。
> 差异概览见 [与上游的差异](#-与上游的差异)；上游设计的精巧之处（账号池调度、错误分类、提示词体系）原样保留，详见下文与上游 README。
>
> 感谢 [linguo2625469/workbuddy2api-panel](https://github.com/linguo2625469/workbuddy2api-panel/)，以及原仓库删库后的延续 [HanawaBanana/workbuddy2api](https://github.com/HanawaBanana/workbuddy2api)。

> [!IMPORTANT]
> **本仓的源头 [Sliverkiss/workbuddy2api](https://github.com/Sliverkiss/workbuddy2api) 早已删库停更**：原仓库连同代码、issue 与提交历史整体消失，不再可访问。本仓属于那次删库之后延续下来的分支，链路为 `Sliverkiss/workbuddy2api` → `linguo2625469/workbuddy2api-panel` → 本仓，**中间每一环都没有官方支持与后续保障**。
>
> **本仓的直接上游 [linguo2625469/workbuddy2api-panel](https://github.com/linguo2625469/workbuddy2api-panel) 已于 2026-10-21 宣布停止维护**：不再更新代码、不跟进上游变化、不再处理新的 issue / PR。原话给出的原因是上游开始禁用反代、作者精力有限，以及批量小号 / 售卖额度的滥用。
>
> 本仓不是它的官方延续，是自用增强分支，**仍在按自己的节奏维护**——已合入的修复不回退，问题与 PR 在本仓处理。
>
> **维护方式披露**：本仓的 issue / PR 处置、代码审查、测试与修复实现由 **Ekko Studio + Hermes Agent**（AI 编码 agent）辅助完成，合并与发布决策由维护者本人作出。这与上游停更前一贯的披露方式相同，请知悉后再使用或参与贡献。
>
> **关于作者与维护节奏**：本仓作者现实身份是一名在读大学生、摄影爱好者，也是玉林市公共汽车公司的公交迷。因家庭经济困难，周末需兼职于玉林市某公司从事相关工作，业余还有自己的兴趣与生活。**这不代表作者有全部精力投入维护**——本项目是兴趣驱动，更新随缘、响应不定，可能出现较长时间没有提交；也请不要把它当作有 SLA 的商业项目或有求必应的服务。作者没有跑路，只是精力有限，看到的问题会在有余力时处理。
>
> 尽管时间有限，作者仍保有一部分精力用于维护本项目——在自己的电脑上对相关请求做抓包分析（自有设备、本人账号），据此定位并修复接口变化。**感谢上游仓库及相关维护者，在作者最艰难的时期仍给予支持、陪着这个项目继续开发；也感谢腾讯 WorkBuddy 提供的相关服务。**
>
> **AutoBot CI（开发中）**：本仓正在开发 `.github/workflows/autobot.yml` + 根目录 `AutoBot.yml`——每天定时 clone 一批同类实现（含本仓上游与其他参考仓库），由 agent 读代码写差异报告，再按报告写 Go 实现并开 PR。**该流水线目前处于开发阶段**：分片策略、报告质量与自动 PR 的筛选规则都还在调整，可能误报、漏报、开出需要人工打回的 PR，请勿把它的产出当作既成能力依赖；稳定性与信任度以后续说明为准。
>
> 风险自评：**上游随时可能彻底收紧导致通道不可用**；因使用非官方客户端导致的账号风控 / 封禁，由使用者自行承担。

> [!WARNING]
> **郑重提醒**——这段话针对两类人：**现实中与作者同校的使用者**，以及**拿本项目搭建对外中转站、做批量小号 / 售卖额度等恶意滥用的人**。
>
> 作者无法追踪、也不会去追踪任何人的行为，不对任何人行使监控。但必须把话说清楚：上述用法**严重违背上游项目作者与维护者的初衷**，也是消耗本仓作者维护动力的最大来源——本项目免费、开源、由一名学生用课余时间维护，不是给任何人拿去转卖的资源。
>
> 如果哪一天这个项目**确确实实让作者心力憔悴、不再有动力维护，本仓会像上游那样停止维护**，且不另行通知。上游的今天，可能就是本仓的明天，请自重。
>
> 同样的底线也适用于**同校使用者**：若有人出于一己私利，或以作者无法理解、也不知情的行为，把本项目的情况反映到**学校信息中心**、作者所在的**二级学院**，乃至**学院院长与校方其他上级领导**，藉此换取奖学金等个人好处，**本仓也会同时停止维护**。这不是赌气——接受核查、说明与后续处理所占用的时间与心力，已经超出本仓能承受的维护成本。

## 项目简介

WorkBuddy2API 是一个自托管的 **OpenAI 兼容反向代理网关**，将腾讯 CodeBuddy（`copilot.tencent.com`）账号包装为统一服务。入站支持 `chat_completions`（`POST /v1/chat/completions`）、`codex_responses`（`POST /v1/responses`）与 `anthropic_messages`（`POST /v1/messages`，同样接受 `POST /messages`）。

- 官方不提供 OpenAI 形态的开放 API，本项目通过 **OAuth 设备授权**（面板「添加账号」或 `login.sh`）获取账号凭证，在网关侧做 token 自动刷新、账号池调度与流量治理；
- 面向 **个人多账号** 场景：多账号共享、单号故障自动换号、冷却 / 熔断防止雪崩、会话粘性保证多轮上下文不跳号；
- 对客户端暴露 `chat_completions`、`codex_responses` 与 `anthropic_messages`。模型名原样交给上游，不把 `claude-*` 改写成别的模型。

> ⚠️ 合规须知：本项目是**非官方**网关，使用 CodeBuddy 账号作为上游，**仅限本人授权账号、本机 / 私有环境测试**。详细边界见[安全与合规](#安全与合规)。

## 合作伙伴

<a href="https://www.ipwo.net/?ref=githubworkbuddy2apipanel"><img width="5120" height="601" alt="30f235b8d74c22bdf31db956230949a6" src="https://github.com/user-attachments/assets/e74e1c0a-d60f-46df-ae2f-84cbfb796db2" /></a>

IPWO 住宅代理：为全球 API 连接提供灵活的网络支持。
覆盖 195+ 个国家和地区的 9000 万+ 住宅 IP 资源，支持 HTTP(S)、SOCKS5 协议，以及国家和城市级定位。适用于 API 接入、跨境开发、网络连接测试及数据采集等场景。动态支持免费测试，静态IP低至9.9元/月/条。90折扣码：`0200`

注册地址：https://www.ipwo.net/?ref=githubworkbuddy2apipanel

## 核心能力

| 能力 | 说明 |
|---|---|
| 🔑 **OAuth 一键登录** | `login.sh` / 面板设备授权流程，三站点可选（CN / 官方国际站 / 旧桌面端），自动落盘凭证并加载新账号 |
| 🔄 **多账号池** | 快过期积分优先（硬优先）+ 成本分层 + **可选选号策略**（加权随机 / 轮询 / 顺序耗尽，`pool.selection_strategy`，热生效）+ Top-5 候选 + 防惊群 |
| 🛡️ **熔断与冷却** | 429 软冷却 600s 起指数退避（封顶 `soft_rate_max`）、404 固定 60s 短冷却、402 硬冷却至次日 04:00、连续失败熔断、在途租约限流 |
| 🧲 **会话粘性** | 同一会话（`conversation_id`）尽量绑定同一账号，TTL 滚动续期，失败自动解绑，可镜像 Redis 防重启丢失；支持**按模型缓存时间统计自动设定 TTL**（默认开启，可手动按模型覆盖，见下） |
| ⏰ **定时任务** | 签到（09/21 点，末尾自动跑**连登管家**：兑换已解锁档位 + 抽完抽奖次数）+ 活跃上报（10 点，点亮连登 / 解锁领养 + streak 自检；国际号另跑**网页会话腿**，见下）+ 猫猫旅行（09/21 点，独立排程）+ token 保活（22 点）+ **成长任务队列**（11 点，自动跑一遍任务中心待办），各类独立开关 |
| ⚡ **流式 + 非流式** | 出站强制 `stream:true`；SSE 帧按规范白名单重建；非流式由本地聚合为单响应 |
| 🧠 **推理模型兼容** | DeepSeek 思维链注入（`thinking.type=enabled` + 默认档）、`reasoning_content` 多轮回填、effort 档位自动对齐到模型支持的**最近档**（同距优先模型默认档，行里显示生效档位）；网关侧 `thinking.*` 档位策略（客户端优先 / 网关优先 + 作用域「只档位 / 档位与开关」，含按模型覆盖、`off` 尊重与保存后热生效） |
| 💬 **系统提示词体系** | 网关自有提示词替换客户端 system（默认 `custom`），从源头消灭 system 来源的内容误报；`passthrough` 遇拦截自动降级重试 |
| 🗑️ **指纹脱敏** | 出站请求体黑名单指纹字段清洗（可关闭），与提示词体系两层叠加 |
| 📊 **可观测** | 每请求一行表格日志（TTFB / token 速率 / uid）；**运行日志按天落盘**（重启回填、按今日/3 天/7 天导出 ZIP）；**上游劣化滑窗告警**（5 分钟窗内 TTFB≥8s 占比≥30% 或 5xx≥10% 时打一条聚合 WARN——「全 200 但每个请求 20 秒」这种无告警停摆从此可见）；`/healthz` 带 `service` 身份标识可接负载均衡 / 宿主探活 |
| 💾 **状态持久化** | 池状态本地原子落盘 + Upstash Redis 异步镜像（可选），重启择新恢复 |
| 🌐 **账号级代理池** | 账号可绑定出站代理（机场订阅导入，多号共用出口 IP）；未绑定 = 直连，行为零变化，见 [账号级代理池](#账号级代理池) |
| 🎬 **媒体生成 + MCP** | 生图 / 改图 / 出视频（异步任务，可阻塞等结果）与 `POST /mcp`（MCP 工具：生成图片、改图、生成视频、查任务、列媒体模型）；记账、换号、错误策略与对话走同一条路径。另有**可选**的「裁掉右下角水印」后处理（默认关闭）。3D 生成（`/v1/3d/*` + `generate_3d` / `get_3d_task`）代码已就绪但**默认关闭**，打开后临时云凭证由网关用已登录账号自动签发（默认，无须手工收集；也可手工覆盖，见下） |
| 🖥️ **Web 控制台** | 内嵌单页面板（明暗主题），账号运维 / 模型档位查询 / 在线改配置（热生效）/ 运行日志 / 积分任务 |

### 模型名与域前缀

请求里的 `model` 可带 `cn:` / `global:` 前缀（`cn:deepseek-v4.1-flash` / `global:deepseek-v4.1-flash`），它是**网关侧的选号协议**，出站前剥掉、上游只认裸名。**不带前缀默认固定走 cn 域**，不是两域负载均衡：`/v1/models` 的条目全部带 `cn:` / `global:` 前缀，没有裸名条目（issue #320）。

两个域是不同站点——模型目录、免费窗口、积分各自独立，同名模型的价格常不一样（例：`cn:deepseek-v4.1-flash` 倍率 `x0.11`，`global:` 同名限时 `x0.00`），所以跨域要**点名**。

客户端只肯发裸名、又想让它走别的域，两条路：

**A. 裸名域偏好**（`models.bare_realm`，面板「设置 → 裸名域偏好」，保存即热生效）：

| 档位 | 行为 |
|---|---|
| 留空 / `cn` | 固定走 cn（默认，现状零变化） |
| `global` | global 有健康号**且**该域目录里确有这个模型才走 global，否则回 cn |
| `auto` | 两域目录都已知时按「可接号数」取多，平手回 cn |

目录未知的域不参与选择（宁可回 cn 也不把裸名打到没有该模型的域上——上游回请求级 4xx 不换号）；显式 `cn:` / `global:` 前缀与模型映射目标永远不被改写；只对对话主路径（`/v1/chat/completions`、`/v1/messages`、`/v1/responses`）生效。代价：目录冷缓存时首个裸名请求会多一次上游目录探测（CN 10 分钟 / global 1 小时各一次）；上游刚上架的新模型在目录刷新前裸名打不到，用 `cn:新模型` 显式点名。

**B. 模型映射**（`models.aliases`，面板「模型映射」是同一份配置，键不带前缀＝两域都生效）：

```
deepseek-v4.1-flash=global:deepseek-v4.1-flash
```

改道后这个裸名只走国际站号，国际站满了回 `429 pool_busy` 而不会回落 cn（别名是单目标，没有兜底链）；要保留 cn 兜底就用上面的 `bare_realm: global`，或让客户端直接发 `global:` 前缀。

### 模型缓存时间统计（智能设定会话粘性）

会话粘性的 TTL 不再只有一个全局值：网关从**实时请求事件**（与请求日志同源）推断每个模型的前缀缓存存活时间，并可按模型自动设定 TTL，辅助设置会话粘性参数。

**记录方式**（`internal/cachestat`）：

- 按 `realm:model` 分模型统计；同模型、同账号、同会话的相邻两次成功请求为一组样本。
- `gap = 本次请求开始时间 − 上一次请求写入缓存时刻`（写入时刻 ≈ 上一次请求开始 + TTFB）。
- 本次缓存命中（`hit/(hit+miss) ≥ 50%`）→ **有效样本**：缓存至少活了 `gap`（下界）；本次整段未命中（`hit=0` 且 `miss>0`）→ **失效样本**：缓存在此之前已失效（上界）。
- 仅接受续轮（本次 prompt token 不少于上一次）且 `gap ∈ (0, 7d]` 的样本（多日缓存也能观测到）。**只有间隔 ≥5 分钟、prompt（hit+miss）≥10000 token 的空闲样本参与建议值**：连续任务内间隔 <5 分钟的命中只计入 `active_valid` 展示计数；<10K token 的短 prompt 上游基本不缓存（命中恒为 0），会把失效样本污染成分钟级。
- 样本按 `(模型, 会话)` 记忆上一轮，不按账号：会话换号后那个号的前缀已经落后，必然 miss。**失效样本要求本次账号 == 上一轮账号**；命中样本不论账号都算数（命中就是缓存确实活着）。
- 每模型保留最近 512 个空闲有效样本、256 个空闲失效样本（按时间淘汰），默认只用最近 72h 内的样本。

**建议值计算**：

- `L = max(空闲有效样本)`（观测到的最长空闲命中，已知至少能活这么久），`建议值 = ceil5m(L × 1.2)`（加 20% 余量，向上取整到 5 分钟）。不用分位数：观测到的间隔分布被用户行为截断（大多数人几分钟就回来），P90 反映的是「用户多久回来一次」而不是缓存寿命——实测 deepseek 的 P90 只有 18 分钟，但同一账号 23.8 小时后仍然命中。
- 只有 `gap > L` 的失效样本才算上界证据（`gap ≤ L` 的失效与已观测到的命中直接矛盾：账号切换、前缀变化、上游偶发未命中）；这类样本 ≥ 5 个时取 `U = P25(它们)`，`建议值 = min(建议值, floor5m(U × 0.9))`。
- 没有上界时只有下界证据：若建议值低于当前生效 TTL，视为证据不足不调整（只上调、不下调），避免仅凭「还没观察到更长的命中」就把 TTL 调小、反而丢掉仍有效的缓存。
- 建议值限制在 5 分钟 ~ 7 天（上游上下文缓存官方口径是「数小时到数天」）；空闲有效样本不足 `min_samples`（默认 20）时不产出建议，沿用全局 `session_sticky.ttl`（默认 30 分钟）。

**自动应用**（`session_sticky.smart_ttl`，默认 **开启**）：

- 后台按 `eval_interval`（默认 5 分钟）刷新统计并落盘；这**不是**改参频率——同一模型两次调整至少间隔 `auto_apply_interval`（默认 6h）。
- 建议值相对当前生效值变化不足 `max(5 分钟, 当前值 × change_threshold_percent%)`（默认 20%）时不改，避免频繁改动。
- 手动 `model_ttl` 覆盖该模型时跳过自动调整。
- 关闭后停止自动更新，TTL 按「手动按模型 TTL > 上一次生效值 > 全局 TTL」解析。

**配置**（`config.json` 的 `session_sticky` 节，全部热生效，无需重启）：

| 键 | 默认 | 说明 |
|---|---|---|
| `smart_ttl` | `true` | 智能设定会话粘性：自动应用建议值；关闭后冻结上一次生效值 |
| `model_ttl` | `{}` | 手动按模型 TTL：`{"deepseek-v4.1-flash":"15m","global:glm-5.3":"1h"}`，裸名同时作用于 cn/global |
| `auto_apply_interval` | `"6h"` | 同一模型两次自动调整的最小间隔 |
| `eval_interval` | `"5m"` | 后台刷新统计/落盘的节拍（只影响统计刷新，不影响改参频率） |
| `sample_window` | `"72h"` | 统计样本窗口 |
| `min_samples` | `20` | 建议值生效所需的最少空闲有效样本数（间隔 ≥5 分钟、prompt ≥10K token） |
| `change_threshold_percent` | `20` | 建议值相对当前生效值的变化阈值（%，合法 0~90） |
| `ttl` | `"30m"` | 全局兜底 TTL（数据不足/无模型值时使用） |

统计状态持久化在状态文件同目录的 `cache-stats.json`。开关与参数在面板 **配置 → 模型缓存时间统计（会话粘性）** 区块查看和切换；同一区块展示每个模型的有效/失效样本数、最近有效/失效时间、有效最大 / 失效 P25、建议 TTL、当前生效 TTL 与来源（手动 / 自动 / 上一次生效 / 全局），数据来自 `GET /panel/api/cache_stats`。

## 🎬 媒体生成：生图 / 改图 / 出视频 / MCP

网关除了对话，还把 WorkBuddy 的**媒体模型**包成 OpenAI 形态的 HTTP 接口，并额外给出一个 **MCP（Model Context Protocol）** 端点——Claude Code / Codex / Cursor / DeepSeekRuntime（DSH）这类 agent 配一行就能拿到「出图 / 出视频」工具，不必自己实现一遍鉴权、轮询和记账。

### 接口一览

| 方法 | 路径 | 用途 |
|---|---|---|
| POST | `/v1/images/generations` | 文生图 |
| POST | `/v1/images/edits` | 改图 / 图生图；`image` 可传公网 URL、`data:` URL 或 multipart 文件 |
| POST | `/v1/videos` | 提交视频任务（OpenAI Videos 资源的路径，等价于下一行）。缺省秒回 `task_id`（异步，客户端自己轮询）；`wait=true` 才阻塞到出片后回 200 |
| POST | `/v1/videos/generations` | 同上 |
| GET | `/v1/videos/{task_id}` | 查任务（`queued` / `in_progress` / `completed` / `failed`） |
| GET | `/v1/videos/{task_id}/content` | 取成品字节（流式转发签名直链，不落盘；任务没出片回 409） |
| POST | `/v1/videos/tasks` | 查任务，body `{"task_id":"..."}`（给不方便用路径参数的客户端） |
| POST | `/v1/3d/generations` | 文生 / 图生 3D；默认异步返回 `job_id`（需 `features.three_d_enabled`） |
| POST | `/v1/3d/tasks` | 查 3D 任务，body `{"job_id":"..."}` |
| GET | `/v1/3d/{job_id}` | 查 3D 任务 |
| POST | `/v1/images/strip-watermark` | 裁掉底部纯白留白（顺带去水印），默认关闭；见「去水印」 |
| POST | `/mcp` | MCP（JSON-RPC 2.0，Streamable HTTP 形态），见下 |

视频回执按 OpenAI Videos 的 Video 资源出（`object:"video"`、`status` 四态、`seconds` 是字符串、`progress` 只有 0/100、`error` 是 `{code,message}` 对象），另带 `data[].url` / `videos[].url` / `usage.credit` 这几个自解释字段。OpenAI 的 Videos API 本身已于 2026-09-24 关停，这里对齐的是它还留在各家 SDK 里的形状。图片侧 `response_format:"b64_json"` 由网关取直链后转 base64（上游无视该参数）；`n>1` 直接回 400 —— 上游一次只出一张，宁可拒绝也不静默少给。

模型名照旧带域前缀：`cn:hunyuan-image-alpha`、`cn:hunyuan-image-alpha-edit`、`cn:minimax-video-h3`、`cn:kling-video-v3`。`/v1/models` 会把媒体模型单列并带 `image_generation` / `video_generation` 标记（`modalities.output` 分别是 `["image"]` / `["video"]`）；没配 `model` 时生图用 `cn:hunyuan-image-alpha`、生视频用 `cn:minimax-video-h3`。

### 生图 / 改图

```bash
curl -s http://127.0.0.1:7863/v1/images/generations \
  -H "Authorization: Bearer $WB2API_KEY" -H 'Content-Type: application/json' \
  -d '{"prompt":"一只戴礼帽的柴犬，像素风","size":"1024x1024"}'

# 改图：image 支持公网 URL / data: URL / multipart 文件
curl -s http://127.0.0.1:7863/v1/images/edits \
  -H "Authorization: Bearer $WB2API_KEY" -H 'Content-Type: application/json' \
  -d '{"model":"cn:hunyuan-image-alpha-edit","prompt":"把背景换成星空","image":"https://…/in.png"}'
```

回执**原样透传**上游（`{created, data:[{url}], usage:{credit, …}}`），网关不转存字节——图是签名直链，约 24h 有效，要长期保存请自行落盘。实测 5.71 积分/张（`cn:hunyuan-image-alpha`）。

> 改图的输入图必须是上游**取得到**的地址。拿「刚生成的那张图的签名直链」直接回投给改图接口，实测上游会回 `invoke model error`（它取不到/不认那个 URL）；用 `data:` URL 或自己可控的公网地址最稳。

### 出视频（异步任务）

```bash
# 提交（缺省就是异步：秒回 task_id，不占连接等出片）
curl -s http://127.0.0.1:7863/v1/videos/generations \
  -H "Authorization: Bearer $WB2API_KEY" -H 'Content-Type: application/json' \
  -d '{"prompt":"一杯热咖啡，热气缓缓上升","seconds":4}'
# → {"id":"1312831544-WandVideo-…","object":"video","task_id":"…","status":"queued", …}

# 查（GET 不阻塞：立刻回当前状态；status=completed 时 data[].url 就是成品）
curl -s http://127.0.0.1:7863/v1/videos/1312831544-WandVideo-… \
  -H "Authorization: Bearer $WB2API_KEY"

# 非要同步也行（自己的请求预算够长再这么用：minimax 约 124s、kling 约 473s）
curl -s http://127.0.0.1:7863/v1/videos/generations \
  -H "Authorization: Bearer $WB2API_KEY" -H 'Content-Type: application/json' \
  -d '{"prompt":"一杯热咖啡，热气缓缓上升","seconds":4,"wait":true,"timeout_seconds":900}'
```

请求参数：`prompt`（必填）、`model`、`seconds`（实测 4-15）、`resolution`、`aspect_ratio`（`16:9` / `9:16` / `1:1`）、`negative_prompt`、`enable_audio`（默认 `true`）、`watermark`（默认 `true`）、`image`（图生视频，公网/签名 URL）、`last_image`（尾帧）、`reference_images` / `reference_videos` / `reference_audios`（参考素材，`["url", …]` 或上游原形 `[{"image_url": …}]` 都收，网关补成上游的对象数组）、`wait`（缺省 `false`，异步秒回 `task_id`；`true` 才同步等到出片）、`timeout_seconds`（同步等待上限，配合 `wait:true` 生效：缺省 900，封顶 1800）。除 `wait` / `timeout_seconds` 与三个 `reference_*` 的形状转换外，都原样交给上游。

回执（出片后）：

```json
{"id":"…","object":"video","task_id":"…","status":"completed","model":"cn:minimax-video-h3",
 "created_at":1793801279,"completed_at":1793801403,"size":"768P","seconds":4,
 "data":[{"url":"https://aigc-output-video-….cos.ap-guangzhou.myqcloud.com/….mp4?q-signature=…"}],
 "videos":[{"url":"…"}],
 "usage":{"credit":57.14,"output_video_tokens":200000,"output_video_duration":4,"output_video_coefficient":1},
 "hint":"视频地址是签名直链（约 12 小时有效）；需要长期保存请自行落盘。"}
```

实测口径（2026-11-04，CN 池）：

| 模型 | 请求 | 实际扣费 | 出片耗时 | 回执 size |
|---|---|---|---|---|
| `cn:minimax-video-h3` | 4s / 16:9 / 有声 | 57.14 | ≈124s | `768P` |
| `cn:minimax-video-h3` | 4s 图生视频 | 57.14 | ≈124s | `768P` |
| `cn:kling-video-v3` | 4s（实际出 5s） | 102.86 | ≈473s | 不回该字段 |

几个必须知道的坑：

- **上游不校验 `aspect_ratio` / `resolution`**：`4:3`、`999x999` 都能提交成功并正常出片。网关同样不假装校验（只把合法值写进文档），免得把上游未来支持的比例挡在外面。
- **上游 `usage` 只回一次**：第一次查到 `completed` 时回，之后重复查询没有 `usage`（kling 连 `size` 都不回）。网关在任务台账里缓存这次用量，重复查询照样能拿到 `credit` / `size` / `seconds`。
- **计费只记一次**：提交不扣钱，出片完成那一刻按 `usage.credit` 记一次（任务台账里的「已记账」标记 + 同步/异步两条路径共用同一把锁），重复查询、并发查询都不会重复记账。
- **任务是账号级可见**：上游任务只对提交它的账号可见，账号结构里没有数字租户 id 可以反推，所以网关自己维护「task → 账号」台账；**台账在进程内存里**，重启后查询会退化成逐个账号试、命中即收养（此时若上游不再回 `usage`，这次查询就不带积分明细，但也不会重复扣费）。
- **kling 慢一个量级**：minimax 一出片约 124s、kling 约 473s，所以 `POST /v1/videos/generations` **缺省异步**——秒回 `task_id`，出片后自己 `GET /v1/videos/{id}` 取。以前缺省是同步等到出片，但任何客户端的单次请求预算都远小于出片时长（实测 DSH 插件 dsh-imagegen 的提交预算是 120s），提交必然在 120s 被客户端掐断：上游任务已建好、积分照扣，客户端只看到断连（面板日志里就是 `video | 499 | total=120.0s | out=interrupted`）。要同步必须显式 `wait=true`，那等于自己认下这段等待预算。
- **MCP 侧仍默认阻塞**：`generate_video` 的工具描述承诺「默认阻塞等到出片」，所以 MCP 入口在调用方没写 `wait` 时自己补一次 `wait:true`；显式 `wait:false` 照旧秒回 `task_id`，再用 `get_video_task` 收片。

### 生 3D（异步任务，默认关闭）

> **状态说明（请先读）**：这条链路要的是官方签发的 `ck_t_` 形式**临时云凭证**，不是账号的 OAuth
> access token。签发协议已从官方桌面客户端（5.9.3）静态提取并于 **2026-11-14 真机验证通过**：
> 网关默认用已登录账号自己的 access token 调官方 `/v2/api-keys` 自动签发（与官方客户端
> `connect_cloud_service` 同款行为），提交 → 轮询 → 终态 → 计费 → 产物下载全链路实测可用，
> 约 30 积分/次（3.1 文生 + PBR），产物为 COS 签名直链。

开启（`config.json`）——默认零配置，打开开关即可：

```json
{
  "features": {
    "three_d_enabled": true
  }
}
```

凭证怎么来（`features.three_d_auto_token`，默认 true）：

- **自动签发**：网关拿提交账号的 access token 调 `POST /v2/api-keys`
  （body `{name:"workbuddy-connect-cloud-service", expire_in_seconds:900, temporary:true}`）换
  `ck_t_`，按账号缓存到过期前，上游 401/403 拒绝时自动重签；并发同账号只签一次。请求的 900s
  TTL 上游并不严格执行（实测签发 27 分钟后仍有效）。静态 API Key 账号（`ck_`/`pt_` 前缀）没有
  OAuth 身份，签不出来，该账号的 3D 请求回 503。
- **手工覆盖**：`three_d_temp_tokens` 仍然可用，键是账号 UID、`"*"` 兜底；填了的账号直接用手工
  凭证、不再签发。显式 `"three_d_auto_token": false` 可整体退回「只用手工凭证表」。
- 凭证只进内存，不写日志、不回显到面板、不进错误信息。

`three_d_temp_tokens` 的键是账号 UID，特殊键 `"*"` 作为兜底（不区分账号的凭证）。凭证只进内存，
不写日志、不回显到面板、不进错误信息；官方 TTL 未证实，过期后上游会拒绝，换一份即可。

```bash
curl -s http://127.0.0.1:7863/v1/3d/generations \
  -H "Authorization: Bearer $WB2API_KEY" -H 'Content-Type: application/json' \
  -d '{"prompt":"Q版古代灯笼，PBR材质","model":"3.1","enable_pbr":true}'
# → {"job_id":"…","status":"SUBMITTED"}

curl -s http://127.0.0.1:7863/v1/3d/tasks \
  -H "Authorization: Bearer $WB2API_KEY" -H 'Content-Type: application/json' \
  -d '{"job_id":"…"}'
```

MCP 对应 `generate_3d` / `get_3d_task`（开关关闭时这两个工具不出现在 `tools/list` 里）。文本、`image_url`、`image_base64` 或 `multi_view_images` 至少给一种；支持 `model=3.0|3.1`、`enable_pbr`、`face_count`（10000～1500000）、`generate_type`、`polygon_type`、`result_format`。`LowPoly` 需要 3.0；`Sketch` 需要 prompt 加图片，不支持 3.1；`polygon_type` 仅用于 LowPoly。多视角需同时给单图 `image_url`/`image_base64`，不能与 prompt 同时提供；视角枚举为 `back`、`left`、`right`、`top`、`bottom`、`left_front`、`right_front`。默认 `wait=false`；`wait=true` 时每个进程最长等待 600 秒，`timeout_seconds` 只能把这段时间**缩短**、不能延长。

几个边界要清楚：

- **凭证缺失 / 开关关闭**：分别是 `503 three_d_credential_missing` 与 `403 three_d_disabled`，都不打上游。
- **上游鉴权**：TC3-HMAC-SHA256，`Credential=hy-3d.<临时凭证>`，service `ai3d`、version `2025-05-13`、region `ap-guangzhou`；签名算法与凭证签发均已真机验证。
- **查询回到提交账号**：任务台账在进程内存；**重启后**查询退化为有界探测（与视频同一套：负缓存 / 每分钟额度 / 换号），命中即收养。探测撞限流只暂停探测，不罚账号。
- **记账**：查到终态且有 `ResultCreditConsumed` 时按积分记一次，重复查询、并发查询都只记一次；用量快照存在台账里，后续查询仍能看到 `usage.credit`。
- **重启收养终态任务不补记账**：避免给重启前可能已经记过的任务重复计费；若从未观察过终态，重启后才查到 DONE 的任务可能漏记。
- **单租户前提**：网关只有一个共享 API key，台账只记「提交账号」不记「调用方」——持有 key 即可查任意 `job_id`。这与视频功能是同一信任模型，多租户场景请勿直接暴露。

### MCP 端点（`POST /mcp`）

MCP 端点走 **Streamable HTTP** 的纯 POST 形态（不提供 SSE 流、不维护 session）：客户端发一条 JSON-RPC 就回一条 JSON-RPC。鉴权与 REST 相同（`Authorization: Bearer <api_key>`）；`GET /mcp` 回 405 + `Allow: POST`（客户端据此退回纯 POST）。

```bash
curl -s http://127.0.0.1:7863/mcp \
  -H "Authorization: Bearer $WB2API_KEY" -H 'Content-Type: application/json' \
  -d '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"c","version":"0"}}}'
```

工具（7 个；`generate_3d` / `get_3d_task` 仅在 `features.three_d_enabled` 打开时出现，`strip_watermark` 仅在 `features.watermark_strip_enabled` 打开时出现）：

| 工具 | 说明 |
|---|---|
| `list_generation_models` | 列可用的生图 / 出视频模型（读目录旁路缓存，不打上游），带计费与直链时效说明 |
| `generate_image` | 文生图，参数 `prompt`（必填）、`model`、`size`、`quality`、`n`；同步回 URL |
| `edit_image` | 改图，参数 `prompt`（必填）、`image`（URL 或 `data:` URL，必填）、`model` |
| `generate_video` | 出视频，参数 `prompt`（必填）、`model`、`seconds`、`resolution`、`aspect_ratio`、`negative_prompt`、`enable_audio`、`image`、`last_image`、`wait`（缺省 `true`） |
| `get_video_task` | 查任务 / 收片，参数 `task_id` |
| `generate_3d` | 文生 / 图生 3D，默认返回 `job_id`；支持模型版本、PBR、面数和多视角输入 |
| `get_3d_task` | 查 3D 任务，参数 `job_id`；返回 GLB/OBJ 产物与实际积分用量 |

客户端配置（Claude Code / DSH / 任何支持 HTTP MCP 的宿主）：

```json
{"mcpServers":{"wb2api":{"type":"http","url":"http://127.0.0.1:7863/mcp",
  "headers":{"Authorization":"Bearer <api_key>"}}}}
```

约定：**工具执行失败**（上游 4xx/5xx、任务 failed）回 `result.isError=true` + 上游原话进 `content[0].text`，让模型自己读到「时长只支持 4-15 秒」这类可行动信息；**参数不合法**（缺 `prompt` / 缺 `task_id` / 未知工具）才走 JSON-RPC `-32602`。工具调用内部直接复用网关自己的 HTTP handler（`httptest` 形态），所以换号、错误策略、记账、请求日志与 REST 完全同一条路径——不会出现「REST 记了账、MCP 漏了账」这种分叉。

### 去水印（可选，默认关闭）

成品右下角有「AI生成 / WORKBUDD>.」水印。它是**白色半透明**、锚在右下角（距右边 / 下边各约 10px）：1024 / 1536 边长档量出来固定 **111×51px**，1344×1792 档约 126×80px，**不随画布缩放**。

两条路，按需选：

1. **白底上它本来就不显眼**——纯白区像素均值 255.0 / 标准差 0.1，成品最终排在白底上时肉眼看不出来，可以不处理。
2. **要彻底去干净就裁**：让画面底部真有一条纯白留白，再把这条留白整条裁掉，水印必然一起消失（水印最高约 80px，留白 ≥ 90px 才安全）。

模型不总肯留白（实测：杯子 38.5%、猫 31.2%、深色木桌那张只有 1.0%），所以稳的打法是两步：

```bash
# 1) 生成时直接要留白（不给白边就补一刀）
curl -s http://127.0.0.1:7863/v1/images/generations   -H "Authorization: Bearer $KEY" -H "Content-Type: application/json"   -d '{"model":"cn:hunyuan-image-alpha","size":"1024x1536",
       "prompt":"……；画面最下方三分之一是完全纯白留白，不要有任何物体、阴影、反光、文字"}'

# 留白不够？用改图补一条白边（约 5.71 credit）
curl -s http://127.0.0.1:7863/v1/images/edits   -H "Authorization: Bearer $KEY"   -F image=@photo.png   -F 'prompt=把图片最下方约三分之一区域涂成纯白色（#FFFFFF）空白留白，不要改变上方画面'

# 2) 裁掉留白（本地解码裁剪，不扣积分）
curl -s http://127.0.0.1:7863/v1/images/strip-watermark   -H "Authorization: Bearer $KEY" -H "Content-Type: application/json"   -d '{"image":"https://….myqcloud.com/….png","min_blank_px":90}'
```

回执（`data_url` 是裁好的图，`return:"meta"` 时只回数字不返回图）：

```json
{
  "object": "image.strip",
  "width": 1024, "height": 1536, "out_width": 1024, "out_height": 944,
  "boundary": 944, "blank_px": 592, "blank_ratio": 0.385, "blank_lum": 254.4,
  "min_blank": 90, "white_lum": 248, "safe": true, "format": "png",
  "data_url": "data:image/png;base64,…",
  "usage": {"credit": 0, "hint": "本地后处理，不消耗上游积分"}
}
```

参数：`image`（必填：上游产物域 URL / `data:` URL / 裸 base64）、`min_blank_px`（默认 90）、`keep_blank`（裁完在内容下方留几像素白边，默认 0）、`format`（`png` / `jpeg`，省略跟随输入）、`quality`（JPEG 默认 92）、`return`（`data_url` 默认；`meta` 只回数字，适合先校验留白够不够）。

留白不够时回 **422 `no_blank_strip`**，`gateway_hint` 里带实测数字和下一步（先 `edit_image` 涂白）。MCP 侧同名工具 `strip_watermark`，回 MCP `image` content（base64）+ 文本元数据。

开关 `features.watermark_strip_enabled`（默认 `false`，面板保存后热生效）：关着时端点回 **403 `watermark_strip_disabled`**，MCP 的 `strip_watermark` 也不出现在 `tools/list` 里，其它生成接口完全不受影响。默认关是因为它要把成品图回读、解码、再 base64 回传（1024×1536 PNG 约 2.5MB → base64 3.4MB），只在真要彻底去水印时划算。

边界：只裁「整条纯白留白」，不做 inpainting；`min_blank_px` 调小会切到画面内容；裁切会改画幅，介意就 `keep_blank` 少裁一点。图片地址只允许上游产物域（`.myqcloud.com`），防止被当成 SSRF 跳板。

## 代理池与账号绑定

面板「代理池」支持一行一个批量添加，接受 `http`、`https`、`socks5`、`socks5h` URL，包括用户名密码。空行忽略，重复项跳过，无效行单独报告，其他有效行仍保存。例如：

```text
http://user:password@127.0.0.1:8080
https://127.0.0.1:8443
socks5://user:password@127.0.0.1:1080
socks5h://127.0.0.1:1081
```

账号池每行的代理菜单保存后立即生效：

| 模式 | 出站行为 |
|---|---|
| 默认随机 | 每个 HTTP 请求独立从可用节点中随机选择；该请求的重定向和响应流保持同一节点 |
| 直连 | 使用原有直连传输 |
| 固定代理 | 只用绑定节点；节点故障时保留绑定并返回代理错误 |
| 固定地区（绑定请求） | 请求体 `{"mode":"region","region":"CN|广东"}`：按出口画像的地区分组，在同地区启用且未判不健康、未达绑号上限的节点里选绑号最少的一条，落盘为 `region` 绑定（`region` + 当前 `proxy_id` + `auto:true`）；之后当前节点故障只在本地区内换节点 |

分区默认出口（面板「代理池 → 分区默认出口」）按 realm 指定：`cn` 与 `global` 各一条，账号行没单独指定代理时取它。查表顺序是**账号绑定 > realm 默认 > 随机池 > 直连**——账号行里点过「直连」的号不会被 realm 默认覆盖。

**地区自动分组与分配**：代理出口画像里的国家、省级地区和城市（`ip-api.com` 的 `country` / `regionName` / `city`）会在面板「代理池」里按 `region_key`（国家码 + 省级地区，如 `CN|广东`）自动分组、显示分组统计并可按地区筛选；香港、澳门、台湾、新加坡按地区级（`HK`/`MO`/`TW`/`SG`）分组，避免 ip-api 的区/县/英文名把同一地区拆碎，台湾显示名统一为「台湾」。没有画像的节点归「未知地区」，不参与按地区自动分配。账号行的代理下拉和「添加账号」的出口下拉都按地区分组，并提供「固定地区」。`proxy-pool.json` 的 `settings.max_bindings_per_proxy`（默认 `0` = 不限）限制按地区分配时每个代理最多绑几个号；达到上限或同地区没有可用节点时分配报错，不会超绑。**固定地区绑定**（`mode:region`）在节点被判不健康（连续失败达到 `failure_threshold`）后立即在本地区内换到绑号最少、未到上限的可用节点；同地区没有可用节点就保持原绑定，绝不跨地区，手工指定/直连绑定不动。旧式 `fixed + auto` 绑定仍按 `settings.rebind_minutes`（默认 `0` = 关闭）的连续不可用分钟数改绑；该设置不影响 `region` 绑定。改绑在代理测活结果更新时检查，`downSince` 仅保存在内存（重启后重新计时）。

池为空时默认随机使用直连。池中已有节点但没有可用节点时返回错误。代理故障不处罚账号，不触发额外换号重试。聊天、图片、搜索、嵌入、token 刷新、余额和账号后台任务使用同一账号路由入口。加号（OAuth 登录）另有一条专用规则，见下；更新下载沿用原出站行为。

**加号出口（`features.login_bind_proxy`，缺省 `true`，热生效）**：登录那一刻账号还不存在，上面那张查表三级在它身上全部落空，旧行为必然是直连机房 IP。打开这个开关后，`POST /panel/api/login/start` 先从号池里随机挑一条**启用**节点（优先「启用且健康」），`auth/state`、`auth/token`、`login/account` 三个端点全部经这条出口发出；账号落盘后立刻写成该号的**固定绑定**，随后的注册激活、签到、余额刷新与所有任务/聊天都走同一条出口——「哪条 IP 注册的号就一直用哪条」。一条启用节点都没有（或开关关掉）时回落直连并在日志里留一行，不让没配代理的部署因此加不了号；有启用节点但一条都不健康时**仍从启用节点里挑**，宁可让这次登录报代理错误、用户重试，也不静默换成机房 IP。登录响应的 `proxy` 字段回显本次出口（`直连` 或 `代理 <节点名>`），完成时的 `login/poll` 也会回显绑定结果。面板「添加账号」弹窗的「出口」下拉可手动选择：`auto`（缺省，随机可用代理）、`direct`（直连，落盘后写 `direct` 绑定）、`region:<地区键>`（固定地区，同地区绑号最少且未到上限的可用节点）或具体节点 ID（落盘后写该节点的固定绑定）；对应请求体 `{"site":"cn","proxy":"auto|direct|region:<key>|<node id>"}`。`region:<key>` 落盘为 `region` 绑定，节点故障只在本地区内切换；`auto` 落盘为 `fixed + auto`，开启 `rebind_minutes` 后可被自动改绑；手动指定节点不带 `auto`。手动选择优先于 `login_bind_proxy` 开关。

HTTP/HTTPS 使用标准代理传输；`socks5` 在本机解析目标域名，`socks5h` 由代理解析。各节点复用独立连接池，沿用现有 DNS、TLS、响应头超时和流式空闲控制。禁用或删除只关闭空闲连接，在途请求继续完成。

自动测活默认每 60 秒运行，单次超时 10 秒，最多 8 个节点并发。默认检测 `https://www.workbuddy.cn/`，最终响应为 2xx/3xx 即成功。新增节点与重启后的节点先检测，首次成功后进入候选；连续失败 3 次自动禁用，之后连续成功 2 次恢复。面板可修改 URL、间隔、超时与阈值，也可单独或全部检测。手动禁用优先，检测成功仍保持禁用。业务限流、余额不足等响应不影响测活状态。

`features.proxy_exit_lookup`（缺省 `true`，热生效）打开后，代理健康探测成功时**经该代理**向 `ip-api.com` 查一次出口画像（出口 IP、国家、省级地区、城市、住宅或机房、ISP、ASN），每个节点 6 小时内不重查，面板代理行显示出口信息，出口 IP 变化时打一行日志；账号代理下拉与「添加账号」出口下拉的选项也带上出口 IP 便于按出口选择。出口画像同时用于面板的地区自动分组和按地区自动分配；查不到就空着，归「未知地区」。用途包括排查「同一机房的多个出口一起被降权」和把不同账号分散到不同地区出口。不想让节点访问第三方时显式写 `false`；免费档只有明文 HTTP，代理运营方能看到这次请求。

节点、手动启停、账号绑定与测活设置原子保存到 `state_file` 同目录的 `proxy-pool.json`，健康状态仅保存在内存。代理列表、接口响应和错误日志不返回密码；编辑时密码留空保持原值，从 URL 删除用户名可移除认证。被账号或 realm 默认引用的节点禁止删除（HTTP 409），需先解除引用；从面板删除账号时同步清理绑定。

管理接口沿用面板鉴权：

| 方法 | 路径 | 用途 |
|---|---|---|
| GET / POST | `/panel/api/proxies` | 列表与批量添加（`{"lines":"..."}`） |
| PATCH / DELETE | `/panel/api/proxies/{id}` | 编辑（`name`、`url`、`password`、`enabled`）与删除 |
| POST | `/panel/api/proxies/{id}/check` | 排队检测单个节点 |
| POST | `/panel/api/proxies/check` | 排队检测所有节点 |
| PUT | `/panel/api/proxies/health` | 保存 `url`、`interval_seconds`、`timeout_seconds`、`failure_threshold`、`success_threshold`、`max_bindings_per_proxy`、`rebind_minutes` |
| PUT | `/panel/api/accounts/{uid}/proxy` | 保存 `{"mode":"random"}`、`{"mode":"direct"}`、`{"mode":"fixed","proxy_id":"..."}` 或 `{"mode":"region","region":"CN|广东"}`（固定地区，响应带当前 `proxy_id`；节点故障只在本地区内切换） |
| PUT | `/panel/api/proxies/realm/{realm}` | 保存 `cn` / `global` 的分区默认出口（`random` / `direct` / `fixed`，不支持 `region`） |

### 订阅内容直接导入

除了逐行 URL，同一个输入框也接受**订阅正文**，自动识别三种形态：

- 明文 URI 列表（一行一个，`#` 开头为注释）；
- 整段 base64 订阅（机场/V2Ray 常见形态）；
- Clash / mihomo 的 YAML 配置全文（只取 `proxies:` 段，`proxy-groups:` 等一概不看）。

`ss` / `vmess` / `vless` / `trojan` / `hysteria2` / `tuic` 等协议**不由本网关解析**——传输层只支持 `http`/`https`/`socks5`。这些节点不会被静默丢弃：导入结果里单列「不支持 N 个」并逐条给出协议名，可操作的做法是在本机另起一个 mihomo 导出 socks5 端口，再把那个 `socks5h://` 地址导入（本机 Clash 的 mixed 端口优先用 `socks5h`，让 Clash 侧解析目标域名；用 `socks5` 时本机会先解析再发 IP，部分节点可能因此探测失败）。

网关**不抓取订阅 URL**：面板进程去 GET 任意外部地址是 SSRF 面（内网探测、云元数据端点），需要有独立的域名白名单与出站审计才安全。把订阅内容（或订阅返回的正文）粘进输入框即可。

## 额度窗口探针

上游的免费额度窗口按**首次请求**起算。某条「账号 × 模型」的配额打满后，上游 429 会给一个「将在 … 重置」的绝对时刻；到点之后如果没有任何请求进来，新一轮窗口就不会开始，额度一直空转——等下一条真实请求进来，起点才被动落到那一刻，中间那段白扔。

网关原来的处理到「解除冷却」为止（允许请求进来），是**被动**的。`schedule.window_probe_enabled`（默认 `true`）打开后，429 带重置时刻时会登记一条窗口（落 `state.json` 的 `model_windows`，跨重启存活），到点由排程主动发一个最小请求（`max_tokens=16`、单条 user 消息）把新一轮窗口的计时起点钉住。

四种结果的处置：

| 探针结果 | 动作 |
|---|---|
| 2xx | 清掉该 (账号, 模型) 的 6004 冷却，删窗口记录 |
| 429 + 更晚的重置时刻 | 换成上游新给的墙钟，计数归零（确实进入了新一轮等待） |
| 429 + 同样/更早的时刻 | 上游还没放开：计数 +1，15 秒后重试 |
| 其它错误 | 同样重试；连续 20 次（约 5 分钟）放弃，下一次真实 429 会重新登记 |

刻意**不**做主动扫描「还没被限流的配额线」（那是另一种功能：请求量随账号 × 模型数增长，与「已知满了、只等起窗」不是一件事）。账号被停用时探针不发请求，只把记录往后推。

## 🎯 成长任务一键完成（17/18）

官方「成长计划」的 18 个成长任务中，**17 个可在面板上一键纯 API 完成**——无需安装官方客户端、无需人工交互，点一下「一键完成」即自动推进进度、等待异步计分落定并**自动领奖**。剩余任务展示操作指引。

### 任务覆盖与奖励

| 任务 | 奖励 | 一键完成方式 |
|---|---|---|
| `first_buddy` | +300c +8e | 解锁上报 → 同意协议 → 领养第一只 Buddy |
| `create_canvas` | +300c +5e | 设计画布创建事件组（Ardot 遥测） |
| `chat_5` | +100c | 对话活跃上报 ×5（自动补足差额） |
| `Model_chat_GLM5.2` | +100c +5e | glm-5.2 真实对话一次（发一条短消息） |
| `RichMeow_Chat` | +100c +5e +UR Buddy | 桌面端对话事件链（6 事件，含成功回执） |
| `Buddy_App` | +100c +5e | Buddy 应用「发现→进入→授权」事件链 |
| `Buddy_App_QQ` | +50c +5e | 企鹅教师助手进入事件链（与上一条共用） |
| `automation_1` | +100c +5e | 定时任务创建成功事件 |
| `Library_read` | +100c +5e | 资料库阅读点击（web 域上报） |
| `template_5` | +100c +5e | 模板使用事件组 ×5 |
| `playbook_prompt` | +100c +5e | 灵感案例「做同款」发送事件 |
| `expert_5` | +100c +5e | 真实专家召唤+使用链 ×5（专家市场拉真实专家 → 真实对话 → 使用事件） |
| `Expert_team_use_3` | +100c +5e | 专家团召唤+使用链 ×3 |
| `Hp_Appearance` | +100c +5e | 主题设置 + 皮肤生效事件 |
| `Expert_lighthouse` | +100c +5e | 轻量云专家召唤+使用链（真实对话 requestId，**可免费领一个月轻量服务器**） |
| `skill_1` | +100c +5e | 真实对话 + 技能加载事件（skill_info） |

**全新账号一键全做完 ≈ +1950 credits +78 能量**，其中仅数个任务涉及真实对话（`Model_chat_GLM5.2` 一条、`expert_5`/`Expert_team_use_3`/`skill_1` 各数条 fast-model 短对话），其余全部为行为事件上报，零对话消耗。

### 不可自动的 1 个

| 任务 | 原因 |
|---|---|
| `Expert_Philanthropy` | 需真实捐款（服务端领奖时校验捐赠回执，已实测无法绕过） |

### 实现原理（简述）

任务计分走 `/v2/report` 行为上报，但**不同任务认不同客户端指纹**：CLI 指纹（`www.codebuddy.cn`）、桌面指纹（`copilot.tencent.com` + `desktopUAFor` 给出的桌面 UA + `workbuddy-desktop` 事件族）、web 指纹（`www.workbuddy.cn` + Node/axios 形态的 `/v2/report`）。网关为每类任务构造对应指纹的判据事件链（`internal/upstream/desktop.go`）；专家类任务额外要求真实专家 id 与真实对话回执（`internal/upstream/streak.go` 之外的 expert 序列）。上报 200 ≠ 计分——面板在执行后轮询任务进度，达标即自动调用 Web 域领奖接口。

> 两个曾经写错、已按真机抓包纠正的点：桌面 UA 不是硬编码版本号，而是与业务链路同源的 `desktopUAFor`（版本由配置驱动，CN 5.11.3 / GL 5.9.4）；**`/v2/report` 路径**不带 `x-client-platform`、`Origin`、`Referer` 或任何 `sec-ch-*`——官方 report 是纯 Node 形态的 11 个头，往这里补 Client Hints 反而是破功。别把两处混为一谈：`/console/account`（`profile.go`）与任务领奖端点（`tasks.go`）**确实**带 `x-client-platform: web`，那是另一条链，删了必坏。

> ⚠️ 行为事件按天幂等：重复点「一键完成」不会重复扣资源，已达标的任务自动跳过。
> 补充（issue #174）：**白名单外**的任务只要进度已达标也会入队，以「只领奖」形态执行（不跑任何动作、不消耗对话配额）——避免任务达标但没人 claim、积分卡在 2000/2100/2300 上不去。

### 🧭 任务中心（面板新视图）

「任务中心」视图把散落的任务能力收拢成一处：

- **全账号任务扫描**：一键拉取每个账号未完成且可自动化的成长任务（含小程序口径），列表一目了然
- **执行队列**：把待办按账号排队执行——账号内串行（与单任务/一键完成共用互斥锁），账号间可选并发（1-3）；执行进度实时更新到每个条目。**同一队列也可按排程每日自动跑**（`schedule.growth_hours`，默认 11 点；排程轮次账号间固定串行）
- **实时任务卡**（`GET /panel/api/tasks/live`）：进入页面即拉，按所选间隔（关 / 1 / 2 / 5 分钟，默认 2 分钟，选择记在浏览器本地）自动刷新，不需要先点扫描；只有还有待办 / 可领 / 查询失败的账号才列任务，全部领完的只计入汇总。一轮对每个启用账号发一次任务表 GET（国内版小程序口径、国际版默认口径，失败不重试），后端缓存 60 秒（多标签页共用，`fresh=1` 在 15 秒内仍回缓存），同一时刻只跑一轮且在后台进行——请求最多等 25 秒，之后带着上一份快照返回（`refreshing: true`）。页面不在前台（切走视图 / 标签页在后台）不轮询，账号任务弹窗的 30 秒静默刷新同样遵守
- **日志分频道**：运行日志按「任务 / 对话 / 系统」三个频道筛选——对话流量再大，任务结果也不会被冲掉；日志条目带频道徽标与时间
- **错误汇总（按时间窗口）**：运行日志的「错误汇总」页签按 1 小时 / 6 小时 / 24 小时（默认）/ 7 天窗口聚合 WARN/ERR——优先读按天落盘的日志（重启后仍在），落盘未启用时退回内存环并提示覆盖范围。主表按「类型」汇总（次数、较上一窗口、涉及账号/模型数、首次/最近、活跃/已停止、24 桶分布条），点击展开到「账号 × 模型」明细；每条错误带问题域（账号/模型/请求/上游/任务/网关）与级别，`info` 类（客户端中断、续写救援等）折叠在下方独立区块。行内「确认」存服务端 `panel-error-acks.json`（与 state 同目录，跨浏览器一致）：确认后行仍显示（灰显），该错误再次发生自动回到未确认；页签徽标 = 未确认的严重+警告行数。

任务中心扫描会合并小程序口径待办（`Sequential_Tasks_*`，默认列表不可见）。accept 带登记回读：上游有过 200 但没落账的情况，未生效会再试一次。

### 🧱 模型规则（面板新视图）

贵模型（`deepseek-v4-pro`、`kimi-k3.1-pro` 这类）只给少数账号用，其余账号只跑便宜常用模型——否则一个号把自己的额度打穿，整个池子连便宜模型都跟着不可用。逐条点 `model_toggle` 太慢，所以做成「规则」：一条规则是一批模型 + 黑/白模式，挂到账号上即刻生效，改规则内容时所有挂了它的账号一起变。

- **黑名单（deny）**：规则里的模型对该账号不可用；**白名单（allow）**：只有规则里的模型可用。多条 deny 取并集、多条 allow 取并集，**deny 优先**
- 模型名可带 `cn:` / `global:` 前缀区分域；不带前缀＝两个域都命中。一条 allow 规则若在该账号所属域**一个模型都没命中**（典型的跨域误挂），视作没挂，不会把这个号静默封死（规则卡上标 `仅 cn 域` 提示）
- 与 `model_toggle` 手动单点开关叠加（任一为禁即禁），但**都优先于**自动冷却；规则不会自愈，重启后从 `state.json` 的 `model_rules` 恢复
- 规则卡片上的「应用」可一次给一批账号挂/摘同一条规则
- **积分线（`min_credits`，只对黑名单）**：填 N 后这条黑名单只在账号积分**低于** N 时生效——高积分的号照旧能用这些模型。用来治「同一批号有的还剩几千分、有的只剩几百」：把贵模型圈进一条带积分线的黑名单，低分的号自动不跑，余额涨回来自动恢复，不用改规则（issue #309）。余额未知（新号还没跑过余额刷新）按 0 算，也就是照拦。白名单配积分线会被拒绝：那会变成「低分号只能用这几个」，语义不同，请用黑名单圈出贵模型
- **按「N 日内到期」挂/摘规则（issue #409）**：账号表多一列「N 日到期」——列头 `−`/`+` 调 0~365 天（存本机偏好，按东八区自然日，含今天与第 N 天），单元格是这些天内到期批次的 `Σ remain`，悬停看逐日明细（`estimated` 标「推算」）。头部「执行」一键双向同步：N 日内有到期积分的号清空规则去烧快到期积分，没有的号挂满全部规则（已是目标态跳过）。头部「自动」三档：关 / 仅挂载（只给无到期号挂满，绝不去勾）/ 执行（双向）。自动档只在模型规则页每轮 overview 刷新渲染完后跑（切档本身不立即执行），串行请求、失败号 30s 冷却、与手动互斥、运行中切档即时生效（已发出的请求撤不回，运行中切「关」停发后续）。只看 overview 本地快照（零额外上游请求），期限数字随余额刷新漂移；面板关着不自动跑；禁用号也照列（快照冻结）

**错误码**：本域所有可选账号都被规则挡住某个模型时，`/v1/chat/completions` 回 **400 `model_not_allowed`**（不是 503 `no_healthy_account`——规则不会自愈，503 会被客户端当成上游抖动反复重试），`error.gateway_hint` 带 `model_rules: N/M account(s) blocked by model rules`。换模型才有用。

### 连登兑换与抽奖（自动）

成长中心连登档位（连续登录 7/14/28 天）兑换后发放积分 / 能量 / 补签卡 / **抽奖次数**，抽奖次数只能从兑换获得。网关把它挂在每日签到排程末尾自动跑闭环（见[定时任务](#定时任务)）：档位解锁当天自动兑换、有抽奖次数自动抽完，全程无需人工盯。

## 🪟 Windows 桌面使用（托盘 + 静默启动）

发布包用 `-H=windowsgui` 构建，双击 `wb2api.exe` 不再弹出 cmd 窗口；启动后自动用默认浏览器打开控制台，系统托盘右键菜单顶部显示「积分剩余/总额」与「今日消耗积分」（与控制台顶部卡片、用量页「今天」同源），并可「打开控制台」或「退出」（退出走完整优雅停机，池状态先落盘）。桌面日志按天写到 `%APPDATA%\workbuddy2api\wb2api-YYYY-MM-DD.log`（保留最近 7 天），窗口隐藏后仍可排障。

- 账号凭证默认平铺在 `%APPDATA%\workbuddy2api\workbuddy-<uid>.json`；旧 `./auths`、`%APPDATA%\auths` 和 `%APPDATA%\workbuddy2api\auths` 里的账号文件会尝试复制过去（同名文件不覆盖）。**任一旧账号复制失败或目标目录不可写时会保持原 `auth_dir`**，不会把号池切空；确认新目录加载正常后旧副本可自行删除。
- 面板 / 请求 / 任务日志仍与 `state_file` 同目录（默认 `./data/`），不随账号目录搬迁；旧日志文件不会自动迁移。
- 不需要自动打开控制台时设环境变量 `WB2A_NO_BROWSER=1`。
- 需要临时看控制台输出时设 `WB2A_CONSOLE=1`（自行用 `go build` 编译的 exe 才会生效；发布包本身是 GUI 子系统，没有控制台）。
- 自行编译隐藏 cmd：`go build -ldflags="-H=windowsgui" -o wb2api.exe ./cmd/server`。

### 非桌面 / 容器部署影响

- Linux / macOS 无系统托盘，**默认不自动打开浏览器**；需要时显式设 `WB2A_OPEN_BROWSER=1`，无头环境保持默认即可，不会每次启动去执行 `xdg-open`。
- 服务器 / 容器部署**不搬凭证目录**：`auth_dir` 默认仍是程序目录 `./auths`（`%APPDATA%` 那套只在 Windows 生效），`auths/` + `data/` 的挂载与备份习惯不变，升级不需要改路径。
- `login.sh` 默认仍写程序目录 `./auths`，与容器挂载流程一致；若服务端显式设置了 `auth_dir`（包括 Windows 桌面默认目录），给 `login.sh` 设同一个 `WB2A_AUTH_DIR` 指向**容器内实际路径**，不要直接写宿主 `$APPDATA` / `$XDG_CONFIG_HOME` 路径。备份 / 迁移也按实际 `auth_dir` 与 `state_file` 目录进行。

## 🪟 Windows 常驻运行（开机自启 + 崩溃重启）

二进制**不自带守护**：进程退出后不会自己回来，也没有内置服务（SCM）模式。把面板当本地网关用时（上游客户端写死 `127.0.0.1:<端口>`），进程不在等于该 provider 整体不可用——客户端立刻拿到 `connection refused`，不会重试。所以「开机自启 + 退出即重启」得由系统侧提供，下面两种任选一种。

先确认三件事：`wb2api.exe` 的绝对路径（工作目录就是放 `config.json` 的地方）；配置里 `listen` 默认只绑 `127.0.0.1`，不用额外放通防火墙；手动跑一次能起（首次会自动生成含随机 `api_key` 的 `config.json`），再交给常驻项。

### 方案 A：NSSM（推荐，真正的服务）

NSSM 按「进程退出」拉起，不看退出码——面板无论因何退出都会回来，日志也一起接管：

```powershell
nssm install wb2api-panel 'C:\wb2api\wb2api.exe'
nssm set wb2api-panel AppDirectory 'C:\wb2api'
nssm set wb2api-panel Start SERVICE_AUTO_START
nssm set wb2api-panel AppExit Default Restart
nssm set wb2api-panel AppStdout 'C:\wb2api\service.log'
nssm set wb2api-panel AppStderr 'C:\wb2api\service.log'
nssm start wb2api-panel
```

WinSW 同理（`<startmode>Automatic</startmode>` + `<onfailure action="restart"/>`），不另举例。

### 方案 B：任务计划程序（系统自带，不需要装东西）

管理员 PowerShell 执行，把路径换掉：

```powershell
$exe = 'C:\wb2api\wb2api.exe'
$act = New-ScheduledTaskAction -Execute $exe -WorkingDirectory (Split-Path $exe)
$trg = New-ScheduledTaskTrigger -AtStartup
$set = New-ScheduledTaskSettingsSet -RestartCount 999 -RestartInterval (New-TimeSpan -Minutes 1) `
       -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries -ExecutionTimeLimit ([TimeSpan]::Zero)
Register-ScheduledTask -TaskName 'wb2api-panel' -Action $act -Trigger $trg -Settings $set -RunLevel Highest
Start-ScheduledTask -TaskName 'wb2api-panel'
```

两个坑：
- `-ExecutionTimeLimit 0`：默认任务跑满 3 天会被结束掉，常驻进程必须关掉这个限制；
- 这里的「失败后重启」**只对非零退出码生效**——进程自己正常退出（码 0）或被人 `taskkill` 掉，任务不会重来。所以要做到「任何原因退出都拉起」，用方案 A。

### 更新时的注意事项

「一键更新」的设计是**先停旧进程 → 换二进制 → 起新进程**，中间有几秒端口空窗，这期间的请求会失败一次（客户端一般不重试）。两件事别忘：

1. 常驻项若在旧进程退出后立刻拉起，可能抢在 updater 起新进程之前占住端口——更新完确认只有一个进程在跑：`Get-Process wb2api` 与 `netstat -ano | findstr :7863` 的 PID 要对得上；
2. 更新前后各打一次 `curl http://127.0.0.1:7863/healthz`，确认新进程确实起来了（面板右下角也会显示版本号）。

> 内置服务模式（`wb2api.exe install-service` 走 SCM）没有做：更新重启要连带重写服务控制逻辑，且 CI 只有 Linux 构建机，Windows 服务生命周期没法做回归。用上面两种效果等价。

## 🍎 macOS 菜单栏启动器（第三方，不在本仓库）

macOS 上不用自己拼常驻方案：社区维护了一个菜单栏启动器，常驻图标里能启停 `wb2api`、看账号池健康度、一键更新（下载 → sha256 校验 → 停服 → 原子替换 → 重启，失败回滚），模型清单里能直接复制免费模型的 ID。

- 源码与 Release：[`hardwin2023/workbuddy2api-panel`](https://github.com/hardwin2023/workbuddy2api-panel)（`macapp/` 目录，`swiftc` 直接编译，不需要 Xcode 工程）
- 更新源已指向本仓库的 Release，资产按 `darwin-<arch>.zip` 选取，`checksums` 走 GitHub 每个资产自带的 sha256 `digest`（拿不到就中止，不降级）

**这属于第三方项目，本仓库不构建、不验证它**：我们的 CI 只有 Linux 构建机（`binaries.yml` / `docker-ghcr.yml`），Swift 应用在这里没有回归手段。把它单独放一个仓库 + 这里给个入口，是刻意选择——避免往本仓库塞一份没人能在 CI 上验过的代码。它读的 `/v1/models` 字段（含 `credits` / `promo_*`）由本仓库保证向后兼容：新增字段只增不改，旧客户端读到多少还是多少。

DMG 未公证，首次打开需要右键 →「打开」。

## 🆚 与上游的差异

本分支相对 [上游 master](https://github.com/Sliverkiss/workbuddy2api) 的增量（均已在真实多账号环境验证）：

### 新增

| 能力 | 说明 |
|---|---|
| **Web 控制台** | `internal/panel`，前端 go:embed 单文件进二进制，零外部依赖。账号池可视化（健康色条 / 积分量条 / 冷却倒计时）、积分到期分布、单号运维、批量任务、日志查看、明暗主题 |
| **请求指标与脱敏日志** | 面板展示完成成功率 / HTTP 成功率 / 平均耗时 / 最近请求，响应带 `X-Request-Id`；JSONL 只归档请求元数据，不写提示词、响应正文或凭证。请求记录表带**调用来源**（客户端 IP / User-Agent，按 `logging.request_client_info` 可关），支持按 IP / UA / 模型 / 账号 / 请求 ID 与结果筛选 |
| **浏览器内 OAuth 添加账号** | 面板「添加账号」按钮完成设备授权 → 凭证落盘 → **热加载进池（免重启）**，替代命令行 `login.sh` 流程 |
| **在线配置编辑（热生效）** | 面板直接改 `config.json`：API 密钥 / `soft_rate` / 脱敏开关 / 池参数 / 任务排程**立即生效**；装配期字段（listen 等）保存后提示需重启。写入采用深合并 + 原子替换，保留未知键 |
| **模型窗口额度避让** | `pool.model_quota_skip_percent`（issue #305）：上游在每条响应的 `usage.quota` 里给出该 (账号, 模型) 24h 窗口的**已用百分比**与重置时刻（只对免费/促销档模型下发，付费档没有该字段）。配成 N（1~100）后，百分比达到 N% 就把这个组合停车到窗口重置，不用先撞一次 6004。`0` = 关闭（默认，行为与旧版一致）。停车走 6004 同一张模型冷却表：选号跳过、面板「模型锁」可见、到点自动恢复；全池都被停时客户端拿 `429 insufficient_quota` + `gateway_hint: model_quota_window`。代价：百分比是整数粒度（1% 一步），阈值以下仍会烧到接近耗尽；`shared_models` 非空（多模型共享一个窗口）时只停当前这个模型 |
| **延迟感知选号** | 账号级 TTFB（首字节等待）EWMA 以**乘性**因子进入选号权重（`internal/pool/latency.go`）：`factor = 1/(1+ewma/ref)`，`ref` 取**本批候选里 EWMA 的中位数**——全员一起变慢时比值不变、不降权，只有单号慢才降；下限 0.15（慢号仍参与兜底，也仍有流量自证变快）；临期号豁免（积分过期是确定性损失，响应慢只是体验问题）；无样本账号 1.0（不奖不罚，否则新号永远选不到）。只喂**流式**成功的首字节耗时——非流式的「TTFB」实为全部生成耗时，量纲不同不能混。`/status` 透出 `latency_ewma` 便于核对。代价：EWMA 按**账号**聚合不分模型，长思考模型会连带压低这个号在其它模型上的权重 |
| **入站 IP 黑名单** | `security.ip_blacklist`（issue #244）：单个 IP 或 CIDR 列表，命中即在入口回 `403 ip_blocked`，不选号、不写请求日志（扫描流量不再刷面板）。面板「日志」页可改，保存即热生效。判定用的客户端 IP 只在**直连对端是回环/私网**时采信 `X-Forwarded-For` 首段（Caddy 同机反代、Docker 桥接都属这类），否则用 TCP 对端地址——否则拉黑能被一行 header 绕过，也能被反过来栽赃。`/healthz` 与 `/panel/` 豁免：坏规则不会让探活失败触发重启，也不会把运维关在面板外 |
| **付费变体可见（面板 + `/v1/models`）** | 上游 `/v3/config` 的 `ModelRateLimitCap.lines` 声明「免费模型 → 付费变体」对（国际版 `deepseek-v4.1-flash → deepseek-v4.1-flash-sg`、国内 `hy3 → hy3-x`）。官方客户端把它并进免费那一行，免费额度撞顶后按积分继续跑；此前网关两侧都不提它，用户只能靠试（issue #144 → #310）。现在面板「模型与档位」单列该条目、标「付费变体」并指回免费 id，`/v1/models` 也列（`name` 带「（付费）」后缀，`paid_variant_of` 指回免费 id），客户端下拉里就能选到。**它不进 auto/preset 候选链**，`models.allowed` / `models.hidden` 同样按名字生效。网关**不会自动改道**到付费变体：那等于替你花积分 |
| **积分任务体系** | 任务列表 / 接受 / 领取接口 + 面板弹窗；「一键完成」覆盖 **25 个任务**（对话 / 领养 / 桌面行为链 / 模板 / 灵感案例 / 专家召唤 / 技能尝鲜 / 主题 / 资料库等），推进进度、等待异步计分落定后**自动领奖**，纯 API 零客户端依赖 |
| **模型繁忙度（面板）** | 「模型与档位」列出官方 `/v2/chat/busy` 的实时繁忙度（idle/normal/busy/congested/unavailable），只在 `繁忙 / 拥堵 / 不可用` 时挂色标——它解释了 chat 侧偶发的 429 / 6021 queue.full。**只读观测**：不参与选号；服务端偶发对整批回 `unknown`（实测同批重查可在 idle/unknown 间跳），故取不到就不标；同页每行另有**网关档位**下拉（首项＝模型支持的最高档，其余为具体档与 `off`；写入 `thinking.model_defaults` 精确键、保存即热生效，策略关闭时整体禁用并显示生效档）与**下游可见**开关（与 `models.hidden` 同一份黑名单：关掉的模型从 `/v1/models` 隐藏、点名调用被拒，行尾置灰并排到列表末尾） |
| **联网检索（官方 agenttool）** | `POST /v1/search` 透传官方 `{base}/agenttool/v1/search`（`{query,max_results}` → `{results[].title/url/snippet/date,total_results}`，查询免费；对 DSH（DeepSeek Harness，按 UA 含 `deepseek-harness` 识别）额外启用 DeepSeek Search API 兼容：接受 `count` 作为条数，`date` 缺失时补 `null`、`title`/`snippet` 缺失时补空串；其余客户端保持上游原文逐字节透传）；同一 base 还提供 `POST /v1/fetch`（`{"url":"https://…"}` → `{"content":"<markdown>"}`，透传官方 `agenttool/v1/webfetch`）。另提供 DeepSeek **官方形状的别名** `POST /v1/tools/search`、`POST /v1/tools/fetch`（官方文档的端点是 `{base}/v1/tools/search` 与 `/v1/tools/fetch`；**别名一律走 DeepSeek 兼容形状、不看 UA**，因为路径本身就是「我要官方 schema」的声明——`dsh-free-search` 这类客户端会把填的 `.../v1` 强制改写成 `.../v1/tools/search`，靠配置绕不开）。DeepSeek 官方的 `need_content` / `ori_question` / `localization` 三个字段**当前被忽略**：上游 snippet 接口没有正文开关，`need_content:true` 不报错但响应里不会有整页正文（`content` 缺省为空）；需要正文请用 `"deep":true` 走综述式检索；加 `"deep":true` 则改走官方**综述式**检索 `agentic_search`（服务端多轮检索 + 抓页 + 带引用综述，回 `done` 帧原文：`synthesis.content` + `results` 整页正文 + `statuses` + `partial` 降级标记）——实测单次 18~66s、prompt ~48K tokens，故默认走 snippet 快路径（~1s）。另在 `/v1/messages` 与 `/v1/responses` 上落地服务端联网工具：客户端（Claude Code / Codex）只声明 `{"type":"web_search_20250305","name":"web_search"}`（或 Responses 的托管 `{"type":"web_search"}`），网关侧先让模型自己写检索词（探测）、执行检索、把结果注入上下文，再走既有流式管道出答案。Anthropic 侧按协议回报 `server_tool_use` + `web_search_tool_result` 块（含来源 URL，且**不**降级成客户端可执行的 `tool_use`）；没声明该工具的请求零额外开销；检索失败如实告知模型（不静默当成「网上没有」），联网不可用则降级为普通对话。这条服务端执行每轮先多打一次非流式上游（模型不需要搜索时等于双跑一遍、积分翻倍、首字被探测轮整段拖住），设 `features.hosted_web_search_enabled=false` 可整条关掉（不探测不检索不注入，直接按普通对话跑，热生效；issue #396） |
| **嵌入（OpenAI 兼容）** | `POST /v1/embeddings`（`{model:"bge-m3", input}` → `data[].embedding`）。上游嵌入与对话是两套注册表，`bge-m3` 不在 `/v1/models` 目录里——搜不到不代表没有。开关 `features.embeddings_enabled`，**默认关闭**（关着回 403 `embeddings_disabled`，不是 404）；未知模型上游回 11351，本端映射成 404 `model_not_found`；**单条 `input` 上限约 8192 token**（bge-m3 的 `max_position_embeddings`），超了上游回 11353（包在 500 壳里、实为 TEI 413），本端钳成 400 `input_too_large` 且不换号——只限单条，没有单独的条数/总量上限（仍受 8 MiB 请求体上限约束）；同一个 token 预算对应 8189（重复单字）~2.8 万（英文）字符，别按字符数截断 |
| **语音合成 / 语音识别（官方 audio 端点）** | `POST /v1/audio/speech`（OpenAI 形状：`{input, voice?, response_format?}` → `audio/wav`，24kHz 单声道）与 `POST /v1/audio/transcriptions`（multipart，字段 `file` 或 `audio` → `{text}`）。上游是官方独立端点（`{chatBase}/v2/audio/speech` 的 SSE+PCM、`{chatBase}/agenttool/v1/asr` 的 multipart），**不在 `/v1/models` 目录里**。开关 `features.tts_enabled` / `features.asr_enabled`，**默认关闭**（关着回 403 而不是 404）；协议来自官方桌面端包内 `main/server.js` 的静态反查，已于 2026-11-20 用真号跑通 TTS→ASR 闭环（未抓包对照）。只出 `wav` / `pcm`：上游只产 PCM，声称 mp3 等于撒谎；`voice` **只有 `f191_female_cn_tts2.5_flash` 一个可用**（省略即用它），传 OpenAI 音色名（`alloy` 等）上游回 500 + code 10000 `get voice config failed`，网关按请求级错误直接透传并提示省掉 `voice`；`/v1/audio/transcriptions` 的音频上限 **3MB**（上游硬限，超过回 413 `audio_too_large`），音频必须是 WAV/WebM 等带容器头的格式——裸 PCM 上游回 502 + code 15053 `ASR recognition failed`，网关按请求级透传并提示换容器；`response_format` 认 `json`（默认）/ `text`，`srt` / `vtt` / `verbose_json` 上游没有时间戳故回 400 |
| **托管出图（Responses `image_generation`）** | 客户端（Codex / ChatGPT 那套用法）只声明 `{"type":"image_generation"}`，网关侧先让模型**自己写提示词**（探测），再走本网关的出图管道（选号 / 白名单 / 记账与 `/v1/images/generations` 同口径），成品以 `image_generation_call` 输出项交付：`result` 是 base64，非流式插在 `output` 首位、流式在 `response.created` 之后补 `output_item.added/done`。单请求只出一张（与 `n>1` 拒绝同口径）；出图失败照样回到文本回答，但注入的是「出图接口不可用」，模型不能假装已生成。没声明该工具的请求零额外开销 |
| **成长任务队列每日排程** | `schedule.growth_hours`（默认 `[11]`）+ `schedule.growth_enabled`：面板任务中心的执行队列按排程每日自动跑一遍（扫描待办 → accept → 动作 → 达标领奖），与手动入口共用同一队列与账号锁；`POST /admin/tasks/growth/run` 可手动补跑 |
| **国际版每日活跃（网页通道）** | 国际版每日 30/50 积分只认「**跑完的网页 agent 会话**」——桌面身分 chat/completions 与 `/v2/report` 只点亮连登，积分不动（issue #111 实测）。排程的国际版活跃腿因此完整复刻网页端链路：`POST /console/as/conversations/` 建会话 → `GET .../{id}/session` 取沙箱 `link`/`token` → ACP over SSE（`initialize` → `session/load` → `session/set_model` → `session/prompt`）→ 轮询 `data.status` 到 `completed` → `stop`（失败再 `delete`）。三个必须照抄客户端的细节：ACP 鉴权用**沙箱 token**（账号 token 一律 401 `12801`）、走浏览器身份 UA/Origin、跑完必须收尾（单号活跃会话上限 10 条，漏收尾攒满就再也建不出会话）。模型钉 `deepseek-v4.1-flash`（国际版 x0.00，打卡不扣积分）；当日成功一次后不再重复建会话。国内版零调用 |
| **首启自动生成配置** | 目录下无 `config.json` 时自动生成推荐配置（含 `crypto/rand` 随机 `api_key`），双击即开：无 cmd 窗口，自动打开控制台，托盘可「打开控制台 / 退出」 |
| **升级自动补齐新配置项** | 启动时若 `config.json` 缺当前版本才有的键（例：`pool.quota_scan_enabled`），按默认值补写进文件并在日志点名补了哪些——缺键在运行时本来就是默认值（`Load` 先铺默认再解析），补写只为让升级后的开关在文件里看得见（issue #341）。**只加缺的键**：已有值（`UseNumber` 保原字面量）与手写未知键一个字节不动，写盘走原子替换并留 `config.json.bak`；什么都不缺时不重写文件 |
| **粘性会话内容回退** | 客户端不发 `conversation_id` 时，用 `system + 首条 user` 哈希派生会话键（`d-` 前缀），通用 OpenAI 客户端也能享受粘性 |
| **余额后台刷新** | `schedule.balance_refresh_minutes`（默认 5）周期查余额并更新池，积分冷却（余额耗尽）账号余额恢复自动解冻。**两次余额刷新之间 `credits_expiry_buckets` 是本地估算**：按 FEFO（最早到期日先扣）本地预扣，而上游实测先扣发放更早的包（如长期体验包先于近期活动包），因此桶的 remain 分布可能漂移（`Σ remain == credits` 仍成立），下一次余额刷新整体纠回；依赖「N 日到期」做自动决策的脚本请先触发余额刷新或调小刷新间隔（issue #409） |
| **模型降级路由（6004）** | `pool.model_fallback`：`{"deepseek-v4.1-flash":"deepseek-v4-flash"}`。上游 `6004`「该模型使用量超限」是**模型级**限流（实测见过 8 小时窗口），此时账号健康、等价模型可用——配了表就**同账号改道等价模型**继续服务。仅 `6004` 触发（`11102`/`11101`/普通 429/5xx 不降级）；冷却仍记在原模型名下（记成等价模型会把好的也冷却，降级白做）；不写持久状态，到期自动回原模型；全池该模型冷却（选号返回空）时也先试降级再报 503。例外：`deepseek-v4.1-flash → deepseek-v4-flash` 这一对多一道门 —— 单个账号 6004 只换号不降级，本域账号**全部**处于该模型的 6004 冷却中才切 v4（降级不消耗换号次数）；否则一个号的额度用尽就会把别的号还留着的 v4.1 额度提前换成 v4。本地限流映射页的降级链（`pool.model_limits`）**不**受这道门控。缺省空 = 不降级。面板在限流提示里标注「⤳ 已路由至 <等价模型>」，否则用户看到「v4.1 限流」会以为服务断了。另附 `POST /panel/api/accounts/{uid}/model_toggle`：**手动**关闭某 (账号, 模型) 组合（永久语义、仅手动解，且优先于一切自动冷却——否则「我关了它，一次自动恢复又开了」） |
| **余额趋势视图** | `internal/balance` 每 30 分钟在余额刷新之后顺手记一个水位（不额外打上游，按账号节流），落盘 `data/balance_history.json`（近 30 天原始点 + 365 天日粒度，点数超 20 万自动折叠）。面板「余额趋势」：多账号水位折线（cn/global 分域，两域积分不同源、不做跨域总计）、每日变化柱状图（不完整日淡化）、按账号明细（当前 / 最低 / 最高 / 净变化 / 今日消耗 / 今日到账 / 本月消耗 / 本月到账 / 采样点数）。**消耗与到账是下界估计**：按相邻采样差值分正负累加，30 分钟间隔远粗于真实事件密度（实测 6 小时 2127 次请求 vs 14 个采样点），同一窗口内的消耗与到账会被合并成净差，UI 显式标注、不做成精确值的样子。折叠点随点保存当日首值 / 消耗 / 到账，否则历史日这三项会静默归零（不报错、无空值，只是给出错的 0） |
| **补领清扫** | `schedule.task_sweep_enabled`（默认开）/ `task_sweep_minutes`（默认 15）：周期 accept 待接受的、claim 已达标未领的（不跑行为链路），兜住新号自动跑当时未达标与 `autoActions` 白名单外的任务 |
| **保留积分** | `pool.reserve_credits`（缺省 10）设最低余额：余额**已知**且低于该值的账号停止接单，面板账号行显示「保留积分」标记，避免余额被用到 0 触发上游提醒短信；仍留在池中照常签到/猫猫旅行，充值后自动恢复。`0` = 关闭。另可配 `pool.reserve_credits_soft`（缺省 0 = 关闭）：跌破**软线**只停新会话，已绑定的会话继续烧到 `reserve_credits` 才换号——上游前缀缓存按账号算，会话在临界点被换号要整段重算（上游 #102）。配了 `reserve_credits_by_uid` 的号不受软线约束（「清仓号」照旧烧到底） |
| **用量页积分历史** | 用量视图新增「积分与 token 按小时」表：每小时列出请求数 / prompt / completion / 合计 token / **扣费积分** / 兑换率（1 积分换多少 token，倒序，最近一小时在最上面），卡片另给窗口内积分合计与兑换率。积分取上游末帧 `usage.credit`，**未观测到的请求不计**（「没测到」≠「没花钱」）；随小时桶一起折叠进日桶，保留 90 天；另给窗口内**总积分**卡片（`usage.credit` 求和，无样本时显示 —） |
| **模型能力透出** | `/v1/models` 附带 `context_length` / `max_output_tokens` / 工具·视觉·思考能力标记 / 积分倍率等上游真实字段，并声明 `reasoning_supported_efforts` / `reasoning_default_effort`：默认档按 `thinking.*` 策略写成网关**实际生效档**（策略关闭时忠于上游），`can_disable_thinking` 的模型在档位表里追加 `off`，目录只给固定档的模型声明为单档 |
| **models.dev 形状能力声明** | 上一条之外，`/v1/models` 每条再**追加**一组 models.dev 词表字段，给只认这套词的客户端（magpie 等）读：`modalities`（`input` 按 `supports_images` 给 `["text"]` 或 `["text","image"]`；`output` 对话模型恒 `["text"]`、出图模型 `["image"]`）、`limit`（`context`/`output` 直接搬同一轮的 `context_length`/`max_output_tokens`，缺哪个省哪个，**不拿 1M/131072 兜底**）、`tool_call`、`reasoning`、`reasoning_options`（档位取 `reasoning_supported_efforts` 去掉 `off`；有 `off` 或 `can_disable_thinking` 时补 `{"type":"toggle"}`）。**纯追加**：既有键一个字节都不改（`cn:` 前缀、`object`、`created`、`owned_by` 照旧），无数据源的字段（`cost`/`attachment`/`structured_output`/`knowledge`/`release_date`）一律不写——客户端按「字段在不在」判能力，编造比缺失更糟。另加 `supported_reasoning_levels`（`[{"effort":"low"},…]`）：**这是本组里唯一不属于 models.dev 词表的键**，因为 magpie 解析厂商列表时只认它（`internal/catalog/live.go:704` 的 `liveModel.Levels`），「关闭思考」按其 `EffortRank` 写成 `none` 而不是 `off`，出图与无档位模型整键不写。不认这些键的客户端按 JSON 惯例忽略。面板自己的 `/panel/api/models` 不受影响，仍是网关形状 |
| **Codex 原生模型目录（issue #406）** | `GET /codex/models`（Bearer，同 `api_key`）：返回 Codex 的 `ModelsResponse` 形状 `{"models":[...]}`，供 Codex 桌面端 `model_catalog_url` 直接拉取（Codex 拒绝重定向、且不是 `/v1/models` 的 `{"object":"list","data":[...]}` 形状）。每条由同一份 `modelList()` 投影：`slug` 保留 `cn:` / `global:` 前缀，隐藏/白名单/整体不可用模型已在那层过滤，出图与视频条目剔除；`context_window` 只在有 `context_length` 时写，`input_modalities` 只看 `supports_images`，思考档位取 `reasoning_supported_efforts`（`off` 折成 Codex 的 `none`）。`client_version` 查询参数只做档位兼容：缺省或 `< 0.138.0` 时过滤到各版本通用的 `none/minimal/low/medium/high/xhigh`，否则保留自定义档（如 `max`）。按 `rust-v0.140.0`~`rust-v0.162.1` 的 `ModelInfo` 带齐必填字段（`shell_type: shell_command`、`support_verbosity: false`、`truncation_policy`、`base_instructions` 及旧版要求的 `supports_reasoning_summaries` / `supports_parallel_tool_calls`）；不声明 `web_search` / `apply_patch` 等服务端工具，也不编造上下文。`/v1/models` 与 `/v1/responses` 不受影响 |
| **安全加固** | 常量时间密钥比较（`internal/httpauth`）、CSP 与安全响应头、UID 白名单防路径穿越、前端属性转义修复 |
| **入站请求体上限（OOM 护栏）** | `server.max_payload_bytes`（默认 64 MiB，允许 8–512 MiB）：读体是 `io.ReadAll` 无界的，一次几百 MB 的上传就能把网关连同伴生面板一起 OOM。超限**先排空有限字节再回** `413 payload_too_large`（不排空则 net/http 关连接，客户端只看到 connection reset）；OpenAI / Anthropic 两种入口各回各自形状。上限刻意远高于真实会话（多图长会话实测几 MB 量级），**不做大请求预拦截**——8 MiB 那种紧上限曾因多图长会话被移除 |
| **11140 风控连坐保护** | 11140 的两种形态都认（英文 `request illegal` / 中文「账号存在异常行为，已被限制使用」与 `unusual activity`；**code + 文案必须同时成立**，否则会把同 code 的模型级限流误判成账号终态）。命中**就地停手、不换号**——原来的「禁用该号 + 立刻换下一个」会让一个请求顺着轮转把整池账号逐个送进风控；同一 15 分钟窗内 ≥2 个不同账号被限制 → 全池暂停派发 `upstream.restriction_hold_seconds`（默认 1800s；0 = 只停手不暂停），期间 `503 account_restricted_hold` + `Retry-After` |
| **领养前置修复** | 上游 `travelAdopt` 缺 report 前置导致领养恒失败于 `first_buddy task not completed yet`；本分支修正后实测 +300 到账（3/3 账号） |
| **原生工具调用标记还原** | 上游（DeepSeek 系）的工具调用原生语法是带全角竖线的标记文本，**仅在请求声明了 `tools` 时**才被上游解析成结构化 `tool_calls`。实测 `tools` 声明在中转环节（Responses → chat/completions 等）丢失是常态，此时模型仍想调工具，标记就以纯文本落进 `content`——Codex 这类只执行结构化 `function_call` 的客户端会把它当普通正文写进会话历史，回合直接结束、工具一次都没跑。网关在出站响应里识别并还原成 `tool_calls`（流式与非流式都覆盖，见下文） |
| **零输出守卫** | 上游「收下请求却零输出」（HTTP 200 + `finish_reason=length` + 正文/思考/工具全空，典型成因：输入越过模型**真实**窗口，声明的 `context_length` 被虚报）此前被当成一次成功：客户端拿到空正文，网关零日志零计数，下一次照旧挑同一个号撞同一面墙。现在流式在**写出第一个字节之前**判出来（首帧否决窗口延长到首个**可见输出**帧，role 帧不提交响应头）→ 换号重发一次，客户端完全无痕；非流式在聚合体上判定，同样重发一次。全池都撞则如实回 `502 zero_output_length` + 可行动 hint（缩短输入 / 调大 `max_tokens`），**不罚账号、不冷却**（这是请求形态问题，不是账号健康问题） |
| **整体不可用模型提升** | 11102「该后端无此模型」原是逐账号负缓存：模型整体下架时每个号都要白撞一次，期间 `/v1/models` 照旧列出它。现在同一 realm 有 **≥2 个不同账号**都被上游明确回 11102 → 记为整体不可用（**只凭上游阳性证据，绝不从「远端目录里没有」反推**；11158「号型不允许」是账号权限差异，不参与提升）→ `/v1/models` 不再列出、点名调用在打上游之前 `400 model_unavailable` 指去换模型；面板「整体不可用模型」单列一张表（与「模型锁池」分清：那是限流等就有，这是等不到），给命中账号数 / 复检时刻 / 上游原话 + 逐条与一键恢复（恢复同时清掉各号的 11102 负缓存，否则「恢复了但请求永远挑不到号」）。24h 自动复检，随 `state.json` 持久化 |
| **账号备份 / 迁移（未实现，待做设计）** | 面板「添加账号 → 备份 / 迁移」：导出为自包含快照（凭据原文 + 备注 + realm + 企业 id + device token），支持**逐个勾选**子集；可选口令加密，**加密在浏览器侧完成**（PBKDF2-SHA256 200k + AES-GCM），口令与明文都不经过网关落盘与日志。导入两种模式取**白名单**（未知值一律 400，不静默回落）：`merge` **只增加**——池中已有的 uid 一个字节都不写（从别人的老备份导入不会用陈旧 token 打断本机活跃号）；`replace` 覆盖/新增，但**快照外的账号一律保留**（刻意不提供「整体替换」，删凭证不可逆）。判重三层：池内 uid → 文件内重复 uid → 规范化（trim + 小写）后重复。备份**不含**本机配置、模型黑名单、保留积分阈值、排程与告警设置，导出文件里用 `note` 写清这条。**当前 main 上没有这个实现**（全树无 PBKDF2 / AES-GCM / `crypto.subtle`，账号导入只有 cockpit 格式一条路），别按这行去面板里找按钮。**已落地的版本**：面板「账号池 → 导出账号」= `GET /panel/api/accounts/export`，输出明文 JSON `{"accounts":[…]}`（凭据原文 + nickname/domain/realm/enterprise_id/expires_at + group/remark，**不含**暂停/禁用这类运行态），`?uids=a,b` 只导子集、`?format=zip` 打成一号一 JSON 加 `_manifest.tsv`；与导入同形，导出的文件直接喂回 `POST /panel/api/import/cockpit` 就能搬到另一台。导入收 JSON 或 ZIP（内存解包）、`selectedIndexes` 逐个勾选、`duplicatePolicy=replace|skip`，落盘前在 `auth_dir` 同级留批次备份，`GET /panel/api/accounts/transfer/backups` 列出、`POST /panel/api/accounts/transfer/rollback` 按 `backup_id` 整批还原（冷却剩余时间与熔断计数不还原）；仍没有口令加密，也没有浏览器侧 PBKDF2/AES-GCM（issue #287 的加密部分照上面那行做设计）。要加密快照或子集导出仍按上面那行做设计；眼下迁移账号按实际 `auth_dir` 与 `state_file` 目录搬迁（传统部署仍是 `auths/` + `data/`；Windows 桌面默认在 %APPDATA%\workbuddy2api），见「账号管理」与「凭据管理（auths）」两节
| **生图 / 改图端点** | `POST /v1/images/generations`、`POST /v1/images/edits`：目录里的 image 模型单列进 `/v1/models`（`image_generation=true`），上游 `/v2/images/generations`、`/v2/images/edits` 透传；`image` 支持公网 URL / `data:` URL / multipart；回执原样透传（含 `usage.credit`），不转存字节 |
| **出视频端点** | `POST /v1/videos/generations`（上游 `/v2/videos/generations` 提交 → `/v2/videos/tasks` 轮询 → 透出签名直链）+ `GET /v1/videos/{task_id}` + `POST /v1/videos/tasks`。缺省异步秒回 `task_id`（实测 minimax 4s ≈124s、kling 4s ≈473s 出片，所以缺省不等），`wait=true` 才阻塞到出片；任务→账号台账进程内保存，带「已记账」标记与用量快照——重复查询既不重复记账、也不丢 `usage`（上游只回一次） |
| **生 3D 端点（默认关闭）** | `POST /v1/3d/generations`、`POST /v1/3d/tasks`、`GET /v1/3d/{job_id}`（上游 `agenttool/v1/tcproxy`，TC3 签名）。凭证默认**自动签发**（`features.three_d_auto_token`，默认 true：账号 access token → 官方 `/v2/api-keys` 换 `ck_t_`，按账号缓存、拒绝自动重签；协议自官方客户端 5.9.3 提取并于 2026-11-14 真机验证），`features.three_d_temp_tokens` 作手工覆盖，开关默认关闭（`features.three_d_enabled`）；缺凭证回 503、关着回 403，都不打上游。任务→账号台账与视频同构（`wait` 最长 600s、有界探测自愈、记账只一次、用量快照）。**已做真实上游联通验证**（提交/DONE/计费/下载全链路） |
| **水印裁切（可选）** | `POST /v1/images/strip-watermark` + MCP 工具 `strip_watermark`：把成品图底部的整条纯白留白裁掉，右下角「AI生成」水印随之消失（实测水印 111×51px、贴边 10px；白底上像素级不可见）。默认关闭（`features.watermark_strip_enabled`），纯 stdlib 实现（`internal/media`，逐行标准差找内容/留白分界），只做裁剪不做 inpainting，留白不足回 422 并给实测数字；图片地址限上游产物域，避免 SSRF |
| **MCP 端点** | `POST /mcp`：JSON-RPC 2.0 纯 POST 形态（无 SSE、无 session），`initialize` / `ping` / `tools/list` / `tools/call` 齐全，工具 `list_generation_models`、`generate_image`、`edit_image`、`generate_video`、`get_video_task`（另有条件出现的 `generate_3d` / `get_3d_task` / `strip_watermark`，随各自开关）。工具调用复用网关自己的 HTTP handler，换号/错误策略/记账/请求日志与 REST 同一路径 |
| **6020/6021 排队请求内等待** | 上游 6020 给出 `retry_after` 时，先在原账号按该口径等待一轮再试（上限 `features.busy_wait_seconds`，默认 60 秒，最大 600；负数关闭等待）。等待不算换号、不罚账号，客户端取消立即停。仍排队回 429 + `Retry-After`；首帧保活已提交时以 `rate_limit_error` SSE 帧返回并带 `retry_after`。设 `features.busy_retry=false` 可恢复立即交回客户端的旧行为 |
| **预告式收尾救援（可关）** | 模型把话停在半句上（「……：」或「我将…」）却回 `finish_reason=stop` 时，网关补发一次续写，把剩余内容接上去（issue #245 的长会话断写）；`toolonly` 安全续写则在工具结果后只写短句就停时尝试补出一次 `tool_calls`。代价是每救一次就多打一次上游、重付一遍整段 prompt；这两条救援往对话里追加的是 **role=user** 的合成指令，使用中性文案不暴露项目或网关名称。面板概况卡片显示**今日救援次数**；设 `features.narration_enabled=false` / `features.toolonly_enabled=false` 可分别整条关掉（均热生效，关后行为回到「模型说停就停」）；声明了 `SendToUser` 显式外发工具的 Agent 会话会自动豁免 `narration`、`toolonly` 与仅思考静默兜底。调试「为什么没救」用 `WB2API_RESCUE_TRACE=1`（只记枚举码，见 `references/rescue-gate-matrix.md`） |
| **嵌入端点（实验）** | `POST /v1/embeddings`：OpenAI 兼容嵌入，默认关闭（`features.embeddings_enabled`）。上游 `POST /v2/embeddings` 与对话是两套注册表，实测只有 `bge-m3`（1024 维）；`11351` 映射成 404 `model_not_found`，回程补 `object`/`index`，条数不符 502。关闭时回 403 `embeddings_disabled`。单条 `input` 上限约 8192 token（bge-m3 `max_position_embeddings`）：超了上游回 11353/TEI 413，本端回 400 `input_too_large` 且不换号；只限单条，没有单独的条数/总量上限（仍受 8 MiB 请求体上限约束），别按字符数截断 |
| **补签卡每轮上限** | `schedule.makeup_cards_per_round`（默认 `0` = 不限，保持既有行为）。补签会改账号历史，保守部署设 `1` 即每轮只补一张，剩余漏签下一轮继续；面板保存后热生效 |

### 同步上游

**第一轮（fork 基线 `53ee3a1` → `9a87758`，34 个提交）**：四类任务独立排程、pool 文件拆分、12153 连续计数才禁用、429 `code=6004` 模型级限流收窄、11101 不罚号、请求体 413、DeepSeek 思维链、reasoning_content 回填、Codex 指纹脱敏、系统提示词体系、出站 UA 可配等。

**第二轮（`9a87758` → `ea8b1e5`，2026-09-14，只吸收底层）**：

| 上游改动 | 吸收内容 |
|---|---|
| 净化增强 | `tool_calls.arguments` 盲区修复（content=null 的工具调用轮此前完全漏净化）、裸 `11128` 反探测改写、桌面版身份句（逗号形态）漏网修复、反馈句整句改写 |
| 出站头族 | UA 对齐官方三段式 `WorkBuddy/<ver> WorkBuddy/<ver> CLI/<ver>`（默认 5.5.4/2.137.1，可配）；`X-IDE-*` 用量归属四头 + `X-Agent-Purpose`（`client_name` 配 `WorkBuddy` 即对齐官方桌面端）；`X-Device-Token` 设备风控头（auth 每号 / config / 文件三源）；`X-IDE-Version` 补齐 |
| 并发修复 | 客户端 IP 改按请求参数传递（消除共享字段竞态）；billing 单段 UA 形态 |
| 签到幂等 | `IsAlreadyCheckin` 识别"今天已签到"（code=10001/14001），调度日志不再把重复签到当失败 |
| 粘性按模型判活 | 会话绑定的账号被 6004 模型级限额后，换模型请求自动解绑重分配（治"限额后换不动号"）；`/healthz` 探活计入模型豁免形态（治"全号被单模型限流探活误报 503"） |
| report 增强 | `ReportChatActivity` 支持独立 `requestID`（同会话多轮上报各条可区分） |

未吸收（明确不做）：脚本体系（task_runner 脚本—我们已有更完整的纯 API 实现）、governance/CI workflow、成本账本选号（依赖 usage.credit 观测，收益待验证）。

### 未做 / 待办

| 状态 | 事项 | 说明 |
|---|---|---|
| ✅ 已修复 | ~~single 类任务奖励领取~~ | **领奖已打通**：正确端点是 Web 域 `POST https://www.workbuddy.cn/activity/growth/tasks/<task_code>/claim`（任务码在路径、无 body、`x-client-platform: web`）。此前误用 CLI 域 `copilot.tencent.com/v2/.../reward/claim` 导致长期 400。「一键完成」现已**达标即自动领奖**（含异步计分等待），面板也可手动领取。实测 +100 分 +5 能到账、重复领取幂等 |
| ✅ 已破解 | ~~桌面端 / 交互类任务~~ | 通过客户端指纹逆向（`/v2/report` 三通道 + 判据事件载荷），**17/18 任务可纯 API 一键完成**：`RichMeow_Chat`（桌面 6 事件链）、`Buddy_App(_QQ)`、`automation_1`、`Library_read`、`template_5`、`playbook_prompt`、`create_canvas`、`expert_5`、`Expert_team_use_3`、`Expert_lighthouse`、`Hp_Appearance`、`skill_1`、`black_cat`（夜间窗口自动补足）等，多账号实测点亮 |
| ⚠️ 不支持 | **剩余 1 个任务** | `Expert_Philanthropy`（需真实捐款：服务端领奖时校验捐赠回执，已实测无法绕过）；面板展示指引 |
| ❌ 未做 | **面板侧 Upstash / 凭证目录配置** | 涉及启动期装配，需手工编辑 `config.json`（面板会提示为重启项） |
| ❌ 未做 | **HTTPS / 内置限流** | 设计上交给反向代理（Nginx / Caddy）。服务本身只提供明文 HTTP，公网部署**必须**置于 HTTPS 反代之后 |
| ❌ 未做 | **账号备份 / 迁移（面板导出 / 导入）** | 「新增」表里那行是设计稿，代码里没有：全树无 PBKDF2 / AES-GCM / `crypto.subtle`，账号导入只有 cockpit 格式（`POST /panel/api/import/cockpit`）。眼下迁移账号靠搬 `auths/` + `data/` 目录 |

## 架构总览

```mermaid
flowchart LR
    Client["客户端 / SDK / Codex / Claude\nchat_completions · codex_responses · anthropic_messages"] --> H

    subgraph GWI["WorkBuddy2API 网关 :7863"]
        H["HTTP Handler\n鉴权 · 请求体上限 · 提示词改写 · 轮转"] --> P
        H --> S
        P["账号池\n快过期加权 · 成本分层 · 熔断 · 冷却 · 租约"] --> U
        S["会话粘性路由"] -.绑定镜像.-> REDIS
        T["定时调度\n签到 09/21 · 旅行 09/21 · 活跃 10 · 保活 22"] --> P
        U["上游 Client\nChatHTTP 流式 · 短 RPC"]
    end

    P -. "读凭证 (0600)" .-> AUTH[("auths/*.json")]
    P -. "状态镜像" .-> REDIS[("Upstash Redis\n可选")]
    U -->|"chat/completions (SSE)"| CB["CodeBuddy\ncopilot.tencent.com"]
    U -->|"billing / auth / growth"| CB
```

上游请求在出站前经历统一的改写管线（`internal/upstream/payload.go`）：强制 `stream:true`、`developer` 角色归一、tool_choice 归一、`image_url` 字符串兼容为 OpenAI 对象形态、DeepSeek 思维链注入、`reasoning_effort` 档位对齐（取模型支持的最近档）、`reasoning_content` 回填、指纹脱敏。`codex_responses` 与 `anthropic_messages` 在 Handler 转成 `chat_completions` 再进这条管线，上游仍是 `chat/completions` SSE。

**不要往 body 加 `conversation_id`**（issue #169，2026-10-21 官方 5.8.3 客户端通道真机 A/B）：上游前缀缓存按**内容**共享，加不加、填什么值，命中率完全一致（`deepseek-v4.1-flash` 90.9/90.9、`glm-5.2` 99.9/99.9、`deepseek-v4-pro` 98.6/98.6）；`hy4-preview` / `glm-5.3` 两臂都是 0%，是这些模型/路由本身不返回缓存命中（加到 6.5k 前缀、拉长间隔复测同样 0%）。字段本身不会被拒（三发 200），但加了没有任何收益，所以本仓不再提供该开关。测量工具留在 `internal/probe/probe169.go`（`go:build ignore`）。

## 快速开始

### 环境要求

- **Docker + Docker Compose**（服务端部署方式，镜像内已含低权限用户与全部工具脚本）——或
- **Windows / macOS / Linux 直接跑单文件二进制**（无需 Docker，见下方「Windows 单文件运行」）
- 一个或多个已注册的 CodeBuddy 账号，用于 OAuth 登录
- 宿主机 Go ≥ 1.22（仅从源码构建时需要）

### 🤖 给 AI Agent 的安装声明

> 面向读到本文档后**代为部署**的 AI Agent。人类用户可直接前往下方任一方式。

**Agent 可自动完成**：克隆 / 拉镜像 → `cp config.example.json config.json` → 启动 → 轮询 `GET /healthz`。

**只有人类能做**（Agent 到此必须停下并交接，不得自行"想办法"）：

- OAuth 设备授权（面板 `http://127.0.0.1:7863/panel/` 或 `./login.sh`）——需要浏览器与账号持有人本人；
- `api_key` 的取值与保管。

**硬性禁止**：

- 不把 `auths/`、`data/`、`config.json`、`API_KEY.txt` 提交到 git 或任何公开位置；`.gitignore` 已排除，**不得用 `-f` 绕过**；
- 不在 `api_key` 为空时把 `7863` 暴露到 `0.0.0.0` / 公网，默认只听 `127.0.0.1`；
- 不替他人登录非本人授权账号，不共享凭证、不转售；
- 不伪造 `auths/*.json` 或改上游域名来"跑通"。

**验收标准（缺一不算成功）**：人类添加 ≥1 个账号后，

```bash
curl -s http://127.0.0.1:7863/healthz                 # 200 且 healthy ≥ 1
curl -s -H "Authorization: Bearer <api_key>" http://127.0.0.1:7863/v1/models
```

**未就绪时如实上报阻塞点**（缺账号 / 挂载目录权限 / 端口占用），`/healthz` 返回 503 且 `total:0` 是**预期中间态**，不要重复重启刷状态。

### 方式〇：GHCR 镜像（免克隆免构建）

CI 会自动构建多架构镜像（`amd64` / `arm64`）并发布到 GHCR：

```bash
# 1. 准备配置与数据目录
mkdir -p auths data && cp config.example.json config.json
#    建议编辑 config.json 设置 api_key（或留空由程序自动生成随机密钥）

# 2. 拉取并运行
docker run -d --name workbuddy2api \
  -p 7863:7863 -e TZ=Asia/Shanghai \
  -v ./auths:/app/auths -v ./data:/app/data -v ./config.json:/app/config.json \
  ghcr.io/misakano7545/workbuddy2api-panel:latest

# 3. 健康检查（无可用账号时返回 503）
curl -s http://localhost:7863/healthz
```

> **首次发布后须将包设为公开**：GitHub 仓库页 → Packages → `workbuddy2api-panel` →
> Package settings → Change visibility → Public，否则拉取需要 `docker login ghcr.io`。
>
> 镜像 tag：`main` 推 `latest` / `main` / `sha-xxxxxx`。日期版 `v2026.9.26.711` 不是语义化版本，不会额外打 `1.2.3` 这种 tag。PR 只构建、不推送。

### 方式一：Docker Compose（推荐服务器部署）

```bash
# 1. 克隆
git clone https://github.com/misakano7545/workbuddy2api-panel.git
cd workbuddy2api-panel

# 2. 准备配置（compose 挂载此文件，缺失会导致容器启动失败）
cp config.example.json config.json
#    建议编辑 config.json 设置 api_key（或留空由程序自动生成随机密钥）

# 3. 启动（首次会构建镜像，约 1-2 分钟）
docker compose up -d --build

# 4. 健康检查（无可用账号时返回 503）
curl -s http://localhost:7863/healthz
# {"healthy":0,"total":0,"service":"workbuddy2api"}
```

启动后打开 **`http://localhost:7863/panel/`**，用面板「添加账号」完成登录（见下节）。

常用运维命令：

```bash
docker compose logs -f          # 跟踪日志
docker compose restart          # 重启
docker compose down             # 停止并移除容器（数据在 ./auths 与 ./data，不受影响）
```

### 方式二：Windows 单文件运行（无需 Docker）

```powershell
# 1) 下载 Release 中的 wb2api.exe，或从源码构建
go build -trimpath -ldflags="-s -w" -o wb2api.exe ./cmd/server

# 2) 直接运行：首次启动自动生成 config.json（含随机 api_key，日志打印一次）
.\wb2api.exe -config config.json

# 3) 浏览器打开面板添加账号
#    http://127.0.0.1:7863/panel/
```

exe 为**单文件自包含**（前端资源已 embed 进二进制），拷到任意 Windows 机器即可运行，只需保证 `auths/`（凭证）与 `data/`（状态）目录可写。

### 方式三：源码运行（开发调试）

```bash
go build ./...
go vet ./...
go test ./...                      # 完整测试套件
go run ./cmd/server -config config.json
```

构建全部二进制：

```bash
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o wb2api ./cmd/server
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o signin_bin ./cmd/signin
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o login ./cmd/login
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o credit ./cmd/credit
```

### 添加账号（登录）

**方式 A：Web 面板（推荐，各平台通用，免命令行）**

打开 `http://127.0.0.1:7863/panel/`，点右上角「**添加账号**」：面板展示授权链接 → 浏览器完成登录 → 自动检测并落盘凭证 → **热加载进池（无需重启）**，顺带完成首次签到。

**方式 B：命令行脚本（仅 Linux / macOS，依赖 bash + python3）**

```bash
./login.sh                    # 国内站（copilot.tencent.com）
./login.sh --site=intl        # 官方国际站（www.codebuddy.ai）
./login.sh --site=workbuddy   # 旧桌面端国际版（www.workbuddy.ai）
./login.sh --realm=global     # 兼容旧写法，等价 --site=workbuddy
# 按提示在浏览器打开授权链接 → 回到终端确认 → 凭证落盘 auths/workbuddy-<uid>.json
```

`login.sh` 内置授权 URL 获取 + 浏览器登录 + token 轮询 + 首次签到（仅 CN）+ 凭证落盘 + 容器重启，全程无 PKCE（state 由服务端签发）。账号池在容器启动时用 `auths/` 目录自动对齐，新增凭证文件即自动发现。

**站点口径对齐官方 CLI 2.174.0**（`internal/loginsite` 是唯一来源，面板与 `login.sh` 共用）：

| 站点 | 上游 API | Origin | 说明 |
|---|---|---|---|
| `cn` | `copilot.tencent.com` | `www.codebuddy.cn` | 国内站（缺省）；登录走 CLI 口径，与对话的主域不同源，见下 |
| `intl` | `www.codebuddy.ai` | `www.codebuddy.ai` | 官方国际站（CLI `product.json` 的 externalDomain），新账号选这个 |
| `workbuddy` | `www.workbuddy.ai` | `www.workbuddy.ai` | 旧桌面端国际版，仅已注册在该域的老账号 |

两个国际站实测**同一后端**（同一 token 打两域，`/billing/meter/get-user-resource-summary` 返回相同的 PackageCode 与容量），差别只在主机名与 WAF 口径。授权链接会自动补官方的 `version` 参数；`platform=workbuddy` 域在部署侧提供 `CODEBUDDY_LOGIN_DEVICE_NONCE` 时再补 `ww_device_nonce`（本仓无桌面端设备指纹 SDK，不伪造）。

登录轮询按官方码表分类：`11217`（RetryFetchToken）/ `12151`（RetryFetchAccount）继续轮询，`12005`（席位满）/ `11212`（许可证过期）/ `11216`（试用到期）**立即终态报错**并透出上游 msg，不再空转到会话 TTL。

> Windows 用户请用方式 A（或 WSL）；`login.sh` 需要 python3。

**外部接口：指定登录类型与代理出口获取授权链接**

`POST /panel/api/login/start` 使用 `Authorization: Bearer <api_key>` 鉴权，与面板共用网关密钥。请求体中的 `site` 是登录类型（`cn` / `intl` / `workbuddy`），`proxy` 是服务端可连接的代理 URL，支持 `http://`、`https://`、`socks5://`、`socks5h://`，可携带用户名密码。

```bash
curl -X POST 'http://127.0.0.1:7863/panel/api/login/start' \
  -H 'Authorization: Bearer YOUR_API_KEY' \
  -H 'Content-Type: application/json' \
  -d '{"site":"intl","proxy":"http://user:password@127.0.0.1:7890"}'
```

成功返回 `{"ok":true,"url":"https://…","state":"…","realm":"global","site":"intl"}`，`url` 即授权链接。省略 `site` 默认国内站；省略或清空 `proxy` 沿用原登录出口。非法 JSON、未知站点或非法代理 URL 返回 `400`，上游请求或代理连接失败返回 `502`，指定代理失败时不会回退直连。对外开放前应配置非空 `api_key`（空密钥沿用项目原有的不鉴权行为）。

调用方打开 `url` 完成人工授权后，每 3 秒携带相同 Bearer 密钥调用 `GET /panel/api/login/poll?state=<state>`；服务端使用该会话启动时指定的同一代理查询 token 和账号信息，`done:true` 表示凭证已落盘并入池（新账号仍按原逻辑暂停选号，需人工确认恢复）。`done:false` 继续轮询，`fatal:true` 或 HTTP `410` 停止。会话保存在内存中，有效期 15 分钟，服务重启后须重新发起。

代理只作用于服务端获取授权链接及登录轮询；浏览器访问授权页的出口由调用方自行配置，登录后的账号日常请求仍使用现有账号代理绑定。

**方式 C：静态 API Key（`ck_` / `pt_` 前缀，免登录）**

面板「添加账号」→ 切到「**API Key**」标签，粘贴 CodeBuddy 平台签发的静态 Key（`ck_...` / `pt_...`）。网关先用**企业口径**额度端点探测该 Key（无效即拒绝、不落盘），成功后落盘并热加载进池，可填昵称与自定义 uid（缺省由 Key 的 id 段派生为 `apikey-<id>`）。

静态 Key 与 OAuth 账号的差别是「没有个人账号身份」：**不参与**签到 / 活跃上报 / 连登 / 猫猫旅行 / 夜猫子 / 成长任务（上游对这些端点没有它的记录），**照常**参与选号派发、对话与余额查询；面板上不渲染「签到」「任务」按钮，余额走企业口径端点。

### 验证

```bash
# 模型列表
curl -s http://localhost:7863/v1/models -H "Authorization: Bearer your-api-key"

# 账号状态（汇总 + 每账号详情，disabled 账号透出 disabled_reason）
curl -s http://localhost:7863/status -H "Authorization: Bearer your-api-key"

# chat_completions 流式
curl -sN http://localhost:7863/v1/chat/completions \
  -H "Authorization: Bearer your-api-key" \
  -H "Content-Type: application/json" \
  -d '{"model":"deepseek-v4-flash","messages":[{"role":"user","content":"hi"}],"stream":true}'

# chat_completions 非流式（本地聚合）
curl -s http://localhost:7863/v1/chat/completions \
  -H "Authorization: Bearer your-api-key" \
  -H "Content-Type: application/json" \
  -d '{"model":"deepseek-v4-flash","messages":[{"role":"user","content":"hi"}],"stream":false}'

# codex_responses 流式
curl -sN http://localhost:7863/v1/responses \
  -H "Authorization: Bearer your-api-key" \
  -H "Content-Type: application/json" \
  -d '{"model":"deepseek-v4-flash","input":"hi","stream":true}'

# codex_responses 非流式
curl -s http://localhost:7863/v1/responses \
  -H "Authorization: Bearer your-api-key" \
  -H "Content-Type: application/json" \
  -d '{"model":"deepseek-v4-flash","input":"hi","stream":false}'

# anthropic_messages（Claude Code / Anthropic SDK 原生协议，无需中间层翻译）
# 客户端侧把 ANTHROPIC_BASE_URL 指到网关根（SDK 自己拼 /v1/messages）；
# api_key 非空时两种鉴权头都认，选其一即可。
curl -s http://localhost:7863/v1/messages \
  -H "x-api-key: your-api-key" \
  -H "anthropic-version: 2023-06-01" \
  -H "Content-Type: application/json" \
  -d '{"model":"deepseek-v4-flash","max_tokens":64,"messages":[{"role":"user","content":"hi"}]}'
```

`POST /v1/messages/count_tokens` **未实现**（404）：Claude Code 的上下文预算估算会退回本地字符估算，功能不受影响，但别把它当成网关故障。

## 配置说明

**`config.example.json` 是配置项最完整的参考**：每个字段、默认值与结构都能在其中找到，示例值一律是 `test_key` 之类占位符，**不含任何真实密钥**。下表为字段含义速查。

### 字段速查

| 字段 | 默认 | 说明 |
|---|---|---|
| `listen` | `:7863` | HTTP 监听地址 |
| `api_key` | 空 | 网关鉴权密钥；**空 = 不鉴权直接放行**（公网必须设置） |
| `auth_dir` | `./auths` | 账号凭证目录 |
| `state_file` | `./data/state.json` | 账号池状态持久化文件 |
| `dns_servers` | `[]` | 出站解析用的 DNS 服务器（`["223.5.5.5","119.29.29.29"]`；也可用 `WB2A_DNS` 逗号分隔覆盖）。空 = 系统解析器。给没有 `/etc/resolv.conf` 的环境用（Android 上 Go 解析器会退回 `[::1]:53`，所有域名解析失败），本地 DNS 被污染时也可借此直连可信解析器。改动需重启 |
| `server.read_timeout` | `300s` | 入站请求读取（含 body 上传）总时长上限；大上下文/文件块经反代转发超时会 400 `read body: i/o timeout`；`0` = 不限制；改动需重启（#100） |
| `panel.package_detail_limit` | `5` | 积分构成页单账号默认展示的最早到期包数；其余未用完包与已用完包聚合折叠 |
| `update.auto_enabled` | `false` | 是否每天按上海时间自动检查并安装新的时间标签版 Release；仅原生 Linux / Windows `amd64` / `arm64` 二进制支持原地更新 |
| `update.auto_time` | `04:00` | 自动更新时间，格式 `HH:MM`，按上海时间执行；容器 / systemd 等托管部署会检测版本但需手动更新镜像或下载 Release |
| `logging.request_archive_enabled` | `true` | 请求元数据 JSONL 归档开关；不记录提示词、响应正文或 Authorization |
| `logging.request_retention_days` | `7` | 请求归档保留天数；超期文件在启动和周期清理时删除 |
| `logging.request_archive_max_mb` | `100` | 请求归档总容量上限（MiB）；超限优先删除最旧文件 |
| `logging.request_client_info` | `true` | 请求日志是否记录**调用来源**（客户端 IP + User-Agent）：写入 JSONL 归档、stdout 流水行与面板「运行日志」。IP 取 `X-Forwarded-For` 首段 / `X-Real-IP`，无代理头时回落 TCP 对端；UA 截断 200 字节。关闭后来源字段留空（IP 属个人信息，共享部署可关）。**热生效** |
| `cooldown.soft_rate` | `600s` | 软限流（429 / 限流文案）冷却基数；同一账号连续触发按 2 倍指数退避 |
| `cooldown.soft_rate_max` | `2h` | 软冷却指数退避封顶 |
| `schedule.checkin_hours` | `[9, 21]` | 每日本地时区整点签到 + 余额查询解冻。空数组 / `null` = 未配置回落默认（不是禁用） |
| `schedule.travel_hours` | `[9, 21]` | 每日本地时区整点推进猫猫旅行状态机（领养 / 派出 / 领奖） |
| `schedule.activity_hours` | `[10]` | 每日本地时区整点对话活跃上报（点亮连登 + 解锁 `first_buddy`） |
| `schedule.keepalive_hours` | `[22]` | 每日本地时区整点触发周期 token 保活；仅刷新临近窗口内的凭证 |
| `schedule.keepalive_refresh_window` | `168h` | 周期保活的临期窗口；剩余有效期不超过该时长才刷新，已过期/无 expiry 仍刷新；面板「全部保活」手动入口仍全量刷新 |
| `schedule.blackcat_hours` | `[23]` | 每日本地时区整点夜猫子补足（23:00–08:00 计数窗口） |
| `schedule.growth_hours` | `[11]` | 每日本地时区整点自动跑一遍**成长任务队列**（任务中心待办：扫描 → accept → 动作 → 达标领奖） |
| `schedule.growth_concurrency` | `1` | 排程轮次的账号间并发（1-4，>4 启动报错）；越高越快，上游风控暴露面越大 |
| `schedule.checkin_enabled` | `true` | 签到总开关；`false` 真正关闭 |
| `schedule.travel_enabled` | `true` | 猫猫旅行总开关（独立于签到） |
| `schedule.activity_enabled` | `true` | 活跃上报总开关 |
| `schedule.keepalive_enabled` | `true` | token 保活总开关 |
| `schedule.blackcat_enabled` | `true` | 夜猫子总开关 |
| `schedule.include_disabled_in_tasks` | `false` | 让**保号类**四任务（签到 / 活跃上报 / token 保活 / 余额刷新）对**已禁用**账号也执行——「禁用」只关选号，不停保号。`false`（默认）保持「禁用的跳过」 |
| `schedule.growth_enabled` | `true` | 成长任务队列排程总开关（`false` = 不自动跑，任务中心手动入口照旧） |
| `schedule.task_sweep_enabled` | `true` | 补领清扫总开关：周期 accept 待接受的、claim 已达标未领的（不跑行为链路），兜住成长队列一天一轮 + `autoActions` 白名单外的漏领 |
| `schedule.task_sweep_minutes` | `15` | 补领清扫间隔（分钟）；`<=0` 回落 15 |
| `upstream.timeout_seconds` | `120` | 短 RPC（刷新 / 签到 / 余额 / 模型列表）总时长上限；改动需重启 |
| `upstream.header_timeout_seconds` | 回落 `timeout_seconds` | 聊天首字节前（响应头）上限；改动需重启（它也是「轮转最坏耗时」的分母：单请求最坏 ≈ 本值 × 换号次数） |
| `upstream.idle_timeout_seconds` | `300` | 聊天流中空闲上限（活跃续命，静默断流）；改动需重启 |
| `upstream.user_agent` | 空 | 出站 User-Agent 覆盖（空 = 现状 `CLI/2.63.2 CodeBuddy/2.63.2`）。官网「使用端」列按出站 UA 服务端归因；官方 WorkBuddy 桌面 UA 为 `WorkBuddy/<version>`，需要时可配 |
| `features.sanitize_blacklist_fingerprints` | `true` | 出站请求体黑名单指纹脱敏 |
| `features.sanitize_brand_scope` | `all` | 品牌词（`DeepSeekRuntime`）规则作用域：`all` = 所有消息角色（与既有行为一致）；`identity` = 只改 `system` / `developer`，user / assistant / tool 历史与 `tool_calls` 参数按用户数据原样透传（实测这些位置不触发 `11-128`）。面板「品牌词作用域」保存后**热生效**，环境变量 `WB2A_SANITIZE_BRAND_SCOPE` |
| `models.hidden` | `[]` | 模型黑名单：`["deepseek-pro"]` 裸名隐藏两域，`["cn:legacy-model"]` / `["global:x"]` 只隐藏该域。**列表不列 + 点名调用直接拒绝**（`/v1/models` 过滤、`/v1/chat/completions` 与 `/v1/images/*` 拒绝）——只藏列表不够，知道名字仍可硬调。面板「模型黑名单」（逗号分隔）保存后**热生效** |
| `models.allowed` | `[]` | 模型白名单（issue #68）：条目语法同 `models.hidden`（`["glm-5.2"]` 裸名放行两域，`["cn:x"]` / `["global:x"]` 只放行该域）。**空数组/未配置 = 不启用（默认放行全部，向后兼容）**；非空时**仅白名单内模型可列出与被点名调用**（`/v1/models` 过滤、`/v1/chat/completions` 与 `/v1/images/*` 白名单外直接 400 拒绝，不打上游）。检查在别名映射之后、黑名单之前（别名不能绕过白名单；与 `models.hidden` 共存取交集：白名单圈定可见集合，黑名单仍可从中再剔除）。面板「模型白名单」（逗号/空白分隔，清空 = 关闭白名单）保存后**热生效** |
| `models.aliases` | `[]` | 模型映射（issue #30）：`["claude-opus-4=glm-5.2"]`，客户端只能填固定模型名的 agent 靠它落到真实模型。键大小写不敏感；裸名键两域生效，`cn:`/`global:` 前缀键只在该域生效；值可带前缀跨域指向（`"my-gpt=global:gpt-5.4"`）。映射在**黑名单检查之前**完成（别名不能绕过 `models.hidden`），出站 body / 选号 / 粘性 / 账本全用真实名，响应 `model` 回显客户端原发名（严格校验模型名的客户端不会报错）。面板「模型映射」（逗号分隔）保存后**热生效** |
| `prompt.mode` | `custom` | 系统提示词模式：`custom` = 网关用自有提示词替换客户端 system；`append` = 开头连续 system/developer 块后插网关提示词（既有消息逐字不动）；`passthrough` = 透传客户端原始 system（降级重试仍切中性提示词） |
| `prompt.file` | 空 | 提示词文件路径；空 = 内置默认（约 2KB）；路径非空但不可读 → 启动报错 |
| `upstash.url` / `upstash.token` | 空 | 空 = 纯内存模式（Noop 降级，功能照常） |
| `pool.max_in_flight` | `3` | 单账号最大在途请求数（`0` = 不限） |
| `pool.max_in_flight_global` | `2` | global 域单账号在途上限（国际版 WAF 风控更紧，压低并发） |
| `pool.degrade_threshold` | `5` | 连败降权阈值：未知错误（ErrClient/传输层）连败 N 次临时出池 |
| `pool.degrade_cooldown` / `pool.degrade_cooldown_max` | `10m` / `2h` | 连败降权时长与上限钳制 |
| `pool.cost_explore_interval` | `30m` | costTier 条件探索窗口：免费层垄断且存在未知号时，每窗口把一个真实请求搭车改道给未知号（零新增上游请求；成功即毕业，失败走既有错误策略）。`0` = 关停 |
| `pool.credit_floor` | `100` | **积分保底**：账号余额低于该值时，对**实测收费**模型（tier 2，账本 6h 内有效观测）不再参与选号——防止收费模型把余额打穿、连免费模型都 402 冷却到次日签到（最坏约 11.5 小时不可用）。tier 0（实测免费）**不受限**；tier 1（无观测）按目录倍率分档（见下一行）。含会话粘性路径（粘性号触底则解绑换号）。全池触底且全 tier 2 时选号返回空（网关回 503），**不放行**。签到回血越过 floor 即刻自动恢复。`0` = 关闭 |
| `pool.credit_floor_max_rate` | `0` | **保底倍率上限**：账本无观测（tier 1）时，目录倍率 ≤ 该值才在触底号上放行——让便宜的新模型（如 `x0.11`）跑出第一笔实测入账，贵的（如 `x1.62`）仍按收费拦（避免 kimi-k3-1 那类「两笔打穿 100 分号」的事故复现）。`0` = 严格模式（任何已知正倍率都拦，即历史行为，升级不静默放宽）。面板「保底倍率上限」可改，热生效 |
| `pool.model_fallback` | 空 | **模型降级路由**：`{"deepseek-v4.1-flash":"deepseek-v4-flash"}`。上游 `6004`「该模型使用量超限」是**模型级**限流（实测见过 8 小时窗口），此时账号本身健康、等价模型完全可用——配了这张表就**同账号改道等价模型**继续服务，而不是让客户端等重置。仅 `6004`（`ErrSoftRate` + `IsModelRateLimit`）触发，`11102` / `11101` / 普通 429 / 5xx 都不降级；冷却仍记在**原模型**名下（记成等价模型会把好的也冷却掉，降级白做）；**不写持久状态**，冷却到期自动回原模型。全池该模型都在冷却（选号返回空）时也会先试降级再报 503。缺省空 = 不降级（老配置零影响），面板保存后热生效 |
| `pool.breaker_threshold` | `3` | 连续失败触发熔断阈值 |
| `pool.breaker_cooldown` | `30m` | 熔断基础退避时长 |
| `pool.breaker_cooldown_max` | `6h` | 熔断指数退避封顶 |
| `pool.idle_weight_per_hour` | `0.5` | 闲置补偿：每小时未使用 +0.5 权重 |
| `pool.reserve_credits` | `10` | 保留积分阈值：余额已知且 `≤` 该值的账号停止接单（仍在池中、照常跑定时任务，充值后自动恢复）。缺省 10；`0` = 关闭；余额从未查过的账号不受影响。保存后即生效 |
| `pool.daily_credit_limit` | `0` | 每账号每日默认消耗额度，支持小数，`0` = 不限额。按北京时间累计本网关观测到的 `usage.credit`，含聊天、图片、搜索、续写与后台模型任务；达到额度停止新模型调用，零点恢复，签到/余额查询/领奖继续。允许在途完成，因此最终可能超额。配置页可热改 |
| `pool.account_daily_credit_limits` | `{}` | 单账号覆盖，例如 `{"uid": 100, "other_uid": 0}`；缺席或 `null` 继承默认，显式 `0` 不限额。点击账号行「每日限额」可设置、清除覆盖；修改额度不清除已用积分。账本随 state/Redis 快照恢复，首次部署不回填历史；缺少回执显示用量不完整，独立客户端/进程消耗不计入。因限额无号可选返回 `429 account_daily_limit_exceeded` 和恢复时间 |
| `pool.idle_weight_max` | `5.0` | 闲置补偿权重封顶 |
| `pool.prefer_expiring` | `true` | 快过期积分加权：窗口内仍有有效快过期批次的账号按**剩余时间梯度**加权（倍率 1.5→20，越逼近到期越高，见下）；窗口内**紧迫度为主轴、余额退为次轴**（credits 项降权 5 倍）；是软偏好，弱于会话粘性与模型成本分层（#101） |
| `pool.expiring_soon` | `168h` | 快过期加权窗口：仅窗口内仍有有效批次的账号命中加权，同时是上面梯度的分母（形状为 `√(T_remain / W)`，尾部才陡）；窗口开大 → 命中账号变多、偏好被稀释；留空或 `0` 关闭 |
| `pool.account_priority` | `{}` | 账号优先级（issue #62）：`{"<uid>": 1}`，**小 = 先消耗**。配了的号构成「先烧层」，层内还有可用号时其余号一律不接单；层内号烧空/冷却/停牌后自动让位下一层。空表 = 不启用，行为与旧版一致。键 = uid（面板账号行短 uid，悬停看完整值） |
| `pool.account_share` | `{}` | 账号占比（issue #62）：`{"<uid>": 70, "<uid2>": 30}`，同一层内按归一化比例分流量（70/30 与 7/3 同义，不必凑满 100）。**优先于 `prefer_expiring`**：配了占比的号独占本层流量。配了占比的号全不可用时自动回落到既有路由。空表 = 不启用 |
| `session_sticky.enabled` | `true` | 会话粘性路由开关 |
| `session_sticky.ttl` | `30m` | 会话绑定 TTL（滚动续期） |
| `session_sticky.gc_interval` | `5m` | 过期绑定 GC 周期 |

### 上游超时语义（三段各归其位）

| 字段 | 作用对象 | 默认 | 行为 |
|---|---|---|---|
| `timeout_seconds` | 短 RPC（token 刷新 / 签到 / 余额 / 模型列表） | `120` | 总时长硬上限，到期报错走换号 / 熔断 |
| `header_timeout_seconds` | 聊天 SSE **首字节前** | `120` | 由 `Transport.ResponseHeaderTimeout` 约束；超时 = 换号重发 |
| `idle_timeout_seconds` | 聊天 SSE **流中空闲** | `300` | 活跃吐数据续命不掐；静默超时才断流释放租约 |

聊天流（`stream` true / false 均同）**没有总时长上限**：聊天使用 `Timeout=0` 的专用 client，长思考 / 长输出不会被掐断。

### 环境变量覆盖

加载顺序：JSON 文件 → `WB2A_*` 环境变量（变量非空才覆盖）：

`WB2A_LISTEN` · `WB2A_API_KEY` · `WB2A_AUTH_DIR` · `WB2A_STATE_FILE` · `WB2A_MAX_BODY_MB` · `WB2A_SOFT_RATE`(duration) · `WB2A_SOFT_RATE_MAX`(duration) · `WB2A_TIMEOUT_SECONDS` · `WB2A_HEADER_TIMEOUT_SECONDS` · `WB2A_IDLE_TIMEOUT_SECONDS` · `WB2A_USER_AGENT` · `WB2A_SANITIZE_FINGERPRINTS`(bool) · `WB2A_PROMPT_MODE` · `WB2A_PROMPT_FILE`

## 核心行为语义

### 系统提示词体系

客户端（Claude Code / Codex 等 CLI）会在 system prompt 注入固定模板句，上游内容审核按**逐字精确匹配**误杀合法流量（HTTP 400 + 审核文案）。网关提供两层防护，互不替代：

1. **提示词体系**（解决 **system / developer 来源**的误报）：由 `prompt.mode` 控制
2. **指纹脱敏**（兜底 **用户 / assistant 消息**里的指纹串）：由 `features.sanitize_blacklist_fingerprints` 控制

开启指纹脱敏时，`DeepSeek Harness`（DSH 客户端身份句里的品牌词）改写为 `DeepSeekRuntime`：上游按逐字匹配把这句话当成「非官方渠道调用」整单拦截（400 `11-128`），换一个词即绕过，语义不变。作用域由 `features.sanitize_brand_scope` 控制：默认 `all`（所有消息角色，与既有行为一致，含 user / assistant / tool 历史与 `tool_calls` 参数）；设为 `identity` 时只改写 `system` / `developer`，其余角色按用户数据原样透传（实测 user 消息里的同名文本不触发拦截）。该规则与其它指纹同表，`passthrough` 模式同样生效，受 `features.sanitize_blacklist_fingerprints` 总开关控制。

| 模式 | 语义 |
|---|---|
| `custom`（默认） | 出站前用网关自有提示词**替换**客户端 system / developer 消息（删除全部 system / developer，头部插入单条 system）；user / assistant / tool 消息逐字不动 |
| `append` | 开头连续 system / developer 块之后**插入**一条网关自有 system，既有消息（含客户端项目规范/工具约定）逐字不动——两者并用；降级期退化为 replace（带指纹原文重试只会确定性再撞 400） |
| `passthrough` | 透传客户端原始 system，不做改写 |

内置默认提示词约 2KB（`internal/prompt/defaultprompt.md`，嵌入二进制）。`prompt.file` 指向自定义提示词文件（自定义人格 / 人设）即整体替换内置默认；**留空 = 内置默认**，路径非空但不可读 → **启动报错**（fail fast，不会静默回落到内置默认）。

### 内容拦截误报与降级重试

`passthrough` 模式请求被上游内容策略拦截（HTTP 400 + `blocked by security policy` / `unapproved channel` / `illegal api invocation` 文案）时，判定为 system 指纹误报：**同请求内**换 Degraded 中性提示词重试一次；第二次仍被拦（用户内容本身触发审核）→ 走既有错误路径返回客户端，并如实报给调用方。

- 触发降级后持续到**次日 00:00 CST**（Asia/Shanghai）重置；降级期内 `passthrough` 请求直达中性提示词，不再先撞 400
- 降级状态是**进程内存态**，重启清零
- 内容问题非账号问题：`ErrContentBlocked` 不罚账号（无冷却 / 熔断 / 计错），由网关降级重试消化

### 原生工具调用标记还原

上游（DeepSeek 系）的工具调用原生语法不是 OpenAI 的 JSON `tool_calls`，而是一段带**全角竖线**（U+FF5C）分隔符的标记文本：

```text
<PIPE>DSML<PIPE> calls>
<PIPE>DSML<PIPE> invoke name="exec_command">
<PIPE>DSML<PIPE> parameter name="cmd" string="true">ls -la<PIPE>DSML<PIPE> parameter>
</PIPE>DSML<PIPE> invoke>
</PIPE>DSML<PIPE> calls>
```

（上面用 `<PIPE>` 占位，真实分隔符是两个全角竖线。）

上游**只在请求声明了 `tools` 时**才把这段标记解析成结构化 `tool_calls`。一旦某次请求没带上 `tools`——实测这在链路上是常态（协议转换丢字段、一次性 `exec` 探测、auto-review 复核回合等）——模型仍然想调工具，于是标记以纯文本落进 `content`。下游没有任何一层认识它：Codex 只执行 Responses API 的结构化 `function_call` 条目，于是把它当普通助手正文写进会话历史，回合直接 `task_complete`、工具一次都没跑。

网关在出站响应里做最后一道还原（`internal/upstream/dsml.go`，移植上游 PR #123），判定分两级：

| 工具名单状态 | 判定 |
|---|---|
| 非空 | **严格**：块内每个工具名都必须在名单里 |
| 为空（`tools` 丢失，实测常态） | **弱**：块必须完美闭合，且工具名形如合法标识符（`^[A-Za-z0-9_][A-Za-z0-9_.:-]{0,63}$`） |

名单有两个来源，二者会分别缺失，所以都要：**本请求声明的工具**（`tools[].function.name` / `tools[].name` / `functions[].name`）与**会话历史里出现过的工具名**（`messages[].tool_calls[].function.name`）。

还原还受三条硬性前提约束：本回合上游没有给出任何结构化 `tool_calls`（不覆盖真实调用）、块内除 invoke/parameter 与空白外不夹带正文、非流式额外要求 `finish_reason` 为 `stop`。**任何一条不满足即原文逐字节透出**——未闭合、参数畸形、超长（>256KB）一律回吐，修复层绝不吞字节。

命中与否各记一行日志，便于排障时区分「没识别到」与「识别到但判定不通过」：

```text
INFO: [server] stream ...: repaired N native tool call(s) from assistant text (tool names known=K)
WARN: [server] stream ...: saw M native tool call block(s) but repaired none (tool names known=K)
```

### 错误分类与账号处置

上游错误由 `Classify` 统一分类（判定优先级：余额耗尽 → session 失效 → 限流文案 → 状态码兜底），账号处置如下：

| 分类 | 触发条件 | 账号处置 | 恢复 |
|---|---|---|---|
| 余额不足 | HTTP 402 / body 含余额关键词 | 硬冷却到**次日 04:00**（本地时区） | 签到（09/21 点）余额恢复自动解冻 |
| 频控 | HTTP 429 / 限流文案（不限状态码） | 软冷却 `soft_rate`（600s 起，连续触发指数退避，封顶 `soft_rate_max`）。**模型级 `code 6004` / `14003`** 只停 (账号, 模型)、豁免切模型：`6004` 带「将在 … 重置」时对齐上游墙钟，`14003`（模型繁忙）用独立短窗口 60s 起、封顶 3 分钟（见[常见问题](#429-code6004模型级限流的冷却语义)） | 到期自动恢复 / 成功清零退避 |
| Session 失效 | body 含 `Offline user session not found` / `12153` | **连续 3 次**才永久禁用（一次 12153 多为临时抖动：网络 / 闪断 / refresh 竞态）；刷新成功 / 任意成功 / 手工复活清计数 | 人工重新登录（`login.sh`）或 `ReviveDisabled` 复活 |
| 网关 401（token 被上游判无效） | HTTP 401 + **无业务信封**（APISIX/openresty `401 Authorization Required` HTML 页，响应头 `WWW-Authenticate: … error="invalid_token"`） | 归 Session 失效，**连续 3 次**禁用，禁用原因写 `401 invalid token (re-login required)` 以区别 12153 —— 这类 token 的 refresh 也回 `invalid_grant`（`Session doesn't have required client` / `Refresh token issued before the user session started`），刷新救不活，只能重登 | 人工重新登录（`login.sh` / 面板「添加账号」） |
| 上游 404 | HTTP 404 | 软冷却固定 60s（不随 `soft_rate`、不单独退避） | 到期自动恢复 |
| 服务端错误 | HTTP ≥500 | 喂连续失败计数，达阈值熔断 | 熔断到期 / 成功清零 |
| 请求体解析失败 | HTTP 400 + `Unmarshal chat params failed` / code `11101` | **不罚账号，但仍轮转**（客户端畸形 JSON，换号照样 400） | 即时 |
| 内容拦截 | HTTP 400 + 审核文案 | **不罚账号**，`passthrough` 模式走降级重试 | 即时 |
| 客户端错误 | 其余 4xx / 业务 `code≠0` | 不处罚，换号重试 | 即时 |

请求体解析失败（`11101`）与内容拦截一样**不罚账号**：问题在请求内容而非账号健康。网关不做请求体截断与预拦截，`11101` 均为客户端发来的畸形 JSON。

**熔断器**：所有冷却入口与 5xx 共用唯一连续失败计数器 `fails`；累计达 `breaker_threshold`（默认 3）触发熔断，退避 `breaker_cooldown × 2^retryCount`，封顶 `6h`；成功清零。

**软冷却指数退避**（与熔断器并存的第二条升级线）：软限流的**冷却时长**本身也按连续次数退避——同一账号连续触发软冷却时 `soft_rate × 2^(连续次数-1)`，封顶 `soft_rate_max`。计数 `soft_streak` 独立于熔断器的 `fails`，只在**成功**时清零（签到/余额刷新不参与——限流的恢复证据是上游重置墙钟，不是余额恢复），随 `state.json` 持久化。

模型级限流（`6004` / `14003`）不占这条账号级升级线：只停 (账号, 模型)，账号级 `until` 与 `soft_streak` 全程不动；其中 `14003`（模型繁忙）用独立短窗口（60s 起、封顶 3 分钟）。

### 选号策略

1. 过滤：禁用 / 冷却 / 熔断 / 在途占满账号不参与
2. 按模型实测成本分层，只保留当前最优层
3. 默认开启快过期积分加权（软偏好，不改排序）：

   - 在模型成本最优层内，`expiring_soon` 窗口内仍有有效快过期批次的账号按剩余时间加权（`expiringUrgency`：窗口边缘 1.5 → 逼近到期 20，形状 `1 - √(T/W)`；会话粘性路径同口径取整展开虚拟实例）。
   - 与批次**金额**无关，但**按到期时间分档**：14 天后到期拿 1.5 倍、明天到期拿接近 20 倍——越命悬一线越优先出清。
   - 窗口内**紧迫度为主轴、余额为次轴**（issue #140 第 2 点）：余额贡献降权 5 倍（credits 项 10 → 2），否则余量 500 分号的基数（11）恒压过 50 分号（2），到期时间再差也翻不过来——倍率对「1 天 vs 6 天」可达的比上限只有约 8.4 倍。实测：剩 1 天/余量 50 的号权重是剩 6 天/余量 500 的号约 **1.8 倍**（`TestExpiringUrgencyFlipsHighCreditAccount`）。
   - 倍率形状用 `1 - √(T/W)` 而非线性：窗口 168h 下线性会让「还剩 6 天」已走完 86% 行程、与「还剩 1 天」只差 1.16 倍，永远压不过余额基数；开方后 6 天→7% 行程、1 天→92%。
   - 已知边界：高余额号**同时**闲置满载（权重 +5）而低余额号刚用过时，仍可能压不过——要连这种也压过就调大 `expiringUrgencyMax`。
   - 该偏好弱于会话粘性（绑定号健康则直接使用）与模型成本分层（按实测成本硬过滤）；已过期、零余额、无有效到期时间的账号不进入加权集。
4. 同一候选池内加权随机（快过期命中账号在上面的基础上乘紧迫度倍率 1.5→20）；未注入窗口（`SetPreferExpiring` 只给一个参数）时退回旧的固定 ×3、不降权。

   `weight = credits 比例 ×10 + idleWeight`

   - `credits 比例` = 该号积分 / 候选集最大积分
   - `idleWeight` = `min(闲置小时 × idle_weight_per_hour, idle_weight_max)`，从未使用给满分
5. 防惊群：跳过 100ms 内刚被选中的账号；全冷却时从非禁用、非余额耗尽的软冷却 / 熔断账号中选最早到期者顶班

### 会话粘性

同一会话尽量复用同一账号，多轮对话不跳号：

- 会话键提取顺序：`metadata.conversation_id` → `metadata.conversationId` → `metadata.user_id` → 顶层 `conversation_id` → 顶层 `conversationId`（snake_case 优先于 camelCase）
- TTL 滚动续期（默认 30m），GC 周期 5m；绑定可镜像到 Redis（7 天 TTL）防重启丢失
- 请求失败自动解绑；成功后绑定跟随最终成功账号

### 定时任务

六类任务各自独立排程、各有开关，互不影响。容器时区由 `TZ` 控制（compose 默认 `Asia/Shanghai`）。

| 任务 | 开关（默认 true） | 时刻（默认） | 行为 |
|---|---|---|---|
| 签到 | `schedule.checkin_enabled` | `checkin_hours` `[9, 21]` 整点 | 签到 + 余额查询；余额恢复则解冻冷却账号。**末尾追加连登管家**（见下） |
| 活跃上报 | `schedule.activity_enabled` | `activity_hours` `[10]` 整点 | 对话活跃上报（`chat_request_send` 事件，必须含 `userId`）；点亮连登 + 解锁 `first_buddy`；每号每天 1 次 |
| 猫猫旅行 | `schedule.travel_enabled` | `travel_hours` `[9, 21]` 整点 | 独立排程：无猫领养 / `idle` 派出 / `arrived` 领奖 |
| 保活 | `schedule.keepalive_enabled` | `keepalive_hours` `[22]` 整点 | 全账号刷新 token；session 失效**连续 3 次**才自动禁用 |
| 夜猫子 | `schedule.blackcat_enabled` | `blackcat_hours` `[23]` 整点 | **先查任务进度再决定**：`black_cat` 未达标才在 23:00–08:00 计数窗口内补足 glm-5.2 短对话（每天 1 次累计 3 天，漏跑次日窗口自动补） |
| 成长任务队列 | `schedule.growth_enabled` | `growth_hours` `[11]` 整点 | 自动跑一遍任务中心的成长待办（见下）；账号间并发 `growth_concurrency`（默认 1，上限 4） |

#### 成长任务队列（独立排程）

`growth_hours`（默认 `[11]` 整点）到点时，网关对全部可用账号跑一遍**面板「任务中心」执行队列**的那条路径——不是另写一套执行逻辑，是同一个队列、同一把 per-account 锁：

1. 扫描每个账号未完成且可自动化的成长待办（默认口径 + 小程序口径去重合并，locked 不入队）
2. 按账号内 `autoActions` 顺序排队执行：批量 accept → 动作（对话 / 桌面事件链 / 模板 / 画布 / 专家等）→ 回读进度 → **达标即自动领奖**
3. 进度写进面板队列状态，前端刷新即可看到本轮跑到哪一项

语义要点：

- **幂等**：全部账号都没待办时只发了几个只读列表请求，日志一行 `growth 队列：全部账号没有待办任务`
- **不打架**：与手动「执行队列 / 一键完成」共用队列状态与账号锁——排程在跑时手动点击会被 409 / 该账号跳过，不会同账号并发两轮动作
- **账号间并发**：`schedule.growth_concurrency`（默认 1，上限 4，面板可改、热生效）。1 = 账号逐个跑（最保守，上游风控敏感），调高更快的代价是并发面对上游更大
- **默认 11 点**：排在签到（9 点）与活跃上报（10 点）之后，当天新解锁的任务已被点亮，扫得到
- **结果汇总**：排程轮次跑完写一行面板日志（`第 N 轮 X 项：完成 a / 跳过 b / 失败 c · 领奖 p 分 +q 能 · 耗时 t · 失败项 CODE`），并在 `alerting.enabled` 打开时**推同一条到告警 webhook**（`event=notify`）；未配 alerting 就只落日志。手动轮次不推送（界面在看，别刷通知）
- 手动补跑：面板任务中心的「执行队列」按钮，或 `POST /admin/tasks/growth/run`（需 `admin.enabled`）
- 关闭：`schedule.growth_enabled: false`（只关排程，任务中心手动入口照旧可用）

#### 禁用账号与保号任务（`schedule.include_disabled_in_tasks`）

缺省 `false`：禁用账号被上述**签到 / 活跃上报 / 保活 / 余额刷新**四任务跳过，与选号过滤一致。

面板「禁用」的语义是「**不再参与选号**」，但这四类任务此前会一并跳过禁用号——被禁用的账号因此拿不到签到积分、不续 token、余额也不再刷新；而 `ReenableIfCredits` 明确不复活 disabled 账号，等于签到这条唯一的自动回血路径也断了，只能人工点「解冻」。

如果采用「**一次只放开一个账号、用禁用做流量开关**」的轮换方式（同 IP 多号怕触发风控），闲置待命的号恰恰是最需要签到的——把它设为 `true`，禁用号仍会签到 / 保活 / 刷新余额，**但依旧不参与选号**（`pool` 选号侧的 disabled 过滤不受本开关影响）。

> 该开关**只覆盖调度器的这四类任务**。猫猫旅行、夜猫子、连登管家（挂在签到末尾的 `RunStreakBonusNow`）与成长任务队列**仍按原样跳过禁用账号**——若也需要，请另行提出。

#### 模型锁池（账号池下方那张表）

账号池回答「哪些号不能用」，模型锁池回答「**哪些模型不能用、锁了几个号、还要锁多久**」——上游按模型限流（`6004` / `14003`）时账号仍在池里、`/status` 的 `healthy` 也照样是绿的，此前只能发一次真实请求去试（而试错本身会刷新上游的冷却计时）。

一行 = 一个 (域, 模型)，状态三态：`locked`（该域参与选号的号全被这个模型挡住，换模型或等解锁才有用）、`starved`（此刻没号能服务，但不是模型冷却造成的——账号级冷却/熔断/在途占满，等一下就好）、`partial`（还有号能服务，只是部分被锁）。数据与 `/status` 的 `model_locks` 同源（池内现算，只读），与 `ModelBlocked`（请求失败时回 400 `model_unavailable`）互补。禁用与暂停选号的账号不计入分母，`AuditOnly` 台账与已过期的冷却不算锁——口径与选号严格一致。

全池锁定时的错误形态按**锁因**分流，因为「等一等能好」和「等到重置也没用」对客户端是相反的处置：

| 全池锁因 | 响应 | 为什么 |
|---|---|---|
| `6004` / `6000` 用量配额（上游：使用量已超出频率限制，将在 … 重置） | `429` + `error.code` = 上游业务码（数字）+ 上游原文，**不带 `Retry-After`** | 重置前重试必然同样失败；客户端据业务码判「不可重试」，立即报错换模型/等额度 |
| `14003` 模型繁忙 | `503` + `code=model_busy` + `Retry-After`（≤600s） | 瞬时繁忙，等就有；`Retry-After` 封顶是因为客户端拿它当「睡多久」，几十分钟的冷却会让它静默挂起 |
| `11102` / `11158` 等确定性拒绝 | `400` + `code=model_unavailable` | 换号/重试都无效，只有换模型有用 |
| 混因（不同号不同锁因） | 按代表锁因走上面的可重试/不可重试口径 | 不把「还有号会自己恢复」判成永久不可用 |

#### 整体不可用模型（模型锁池下方那张表）

与上面的「模型锁池」**必须分清**：那张是**限流**（等就有），这张是**上游没有这个模型**（等不到）。混在一起会让运维对着一个永远不会自动恢复的模型等限流窗口过去。

判据（`internal/pool/deadmodels.go`）：同一 realm 有 **≥2 个不同账号**都被上游明确回 `11102`「该后端无此模型」。三条边界：

- **只凭上游阳性证据判死**，绝不从「远端目录里没有」反推——本仓模型目录是动态拉取 + 多级兜底的残表，缺一条可能只是拉取降级、企业口径差异或缓存没热，拿这种缺席当证据会静默下架一个能用的模型；
- **`11158`（号型不允许）不参与提升**：那是账号类型权限差异，天然逐账号（几个个人号都撞不代表模型死了）；
- 阈值按**不同账号数**而不是次数：同一个号连撞 10 次只说明它自己不行（该号的会话路由到了没有这个模型的集群）。

命中后：`/v1/models` 不再列出、点名调用在**打上游之前**就 `400 model_unavailable`（不白占在途名额、不白轮转一圈）；两者共用 `Pool.DeadModel` 同一判据（各写一遍必然漂移，症状是「目录里不列了，点名调用却还能打到上游」）。表格给命中账号数 / 复检时刻 / 上游原话，支持逐条与一键恢复——恢复会**同时清掉各账号上该模型的 11102 负缓存**，否则「恢复了但请求永远挑不到号」，表现像是恢复没生效。24h 自动复检（模型重新上架是上游侧动作，我们无从感知），并随 `state.json` 持久化（重启即丢等于让整池把同一面墙重新撞一遍）。

#### 暂停选号（`paused`，账号行按钮）

账号行「暂停选号」＝ 运维临时让位：**退出选号**（含全冷却兜底），状态显示「已暂停选号」，点「恢复选号」即刻回池——不清冷却域、无需解冻或重登。与「禁用」的区别：禁用是终态（授权/session 判死，需人工解冻，保号默认也停），暂停是健康账号的临时态；状态落盘（`state.json` 的 `paused`），跨重启不丢，`disable` / `revive` 会一并清掉。

- **必须照常的**：签到 / 活跃上报 / 保活 / 余额刷新（不依赖 `include_disabled_in_tasks`）；猫猫旅行（纯 RPC：状态 / 派出 / 领奖）；连登管家；成长任务队列与任务中心扫描 / 执行（绝大部分是上报与领奖 RPC，个别动作自带一次真实短对话，如 `Model_chat_GLM5.2`，影响可控）。
- **唯一跳过的**：夜猫子。`RunNightChats` 逐条发真实 glm-5.2 对话，是任务体系里唯一「整任务都是模型对话」的，与「让位防风控」正面冲突。

这就是「一次只放开一个号、其余让位」想要的粒度：让位的号不再承接**选号流量**，也避开夜间的对话补足；其余养号动作照常。账号行「任务」按钮的**手动**执行不受限。

#### 企业版账号（自动识别，无需配置）

> **本仓说明：这是预留功能。** 本部署**没有企业版账号**，因此企业版相关能力（能力门控 + 企业额度展示）在本仓**未经真实企业号验证**——代码路径与单测齐备，但下方实测数据来自上游 PR #129 作者 yuzunyue 的 A/B 对照，不是本仓的实测结论。
>
> **如果你有企业版账号可以提供给我测试，我愿意配合验证**，实测结果会回填到本节。

`auth` 文件带非空 `enterpriseId` 的账号被识别为**企业版**（面板账号名旁显示「企业版」标签）。企业版**没有个人成长体系**——上游对这些端点一律拒绝（实测 2026-10-07，同一时刻与个人号 A/B 对照）：

| 端点 | 企业版响应 |
|---|---|
| `POST /v2/billing/meter/daily-checkin`（签到） | `400 code 10001`「企业账号不支持该操作」 |
| `POST /billing/meter/claim-gift` / `claim-compensation`（夜猫子领奖） | `400 code 10001` 同上 |
| `GET /activity/growth/*`（连登 / 旅行 / 热力图 / 抽奖）与 `GET /v2/activity/growth/tasks`（成长任务） | `403`「growth system is only available for personal users」 |

因此网关对企业号**不发起**这五类调用（签到 / 活跃上报 / 猫猫旅行 / 夜猫子 / 连登管家），面板也不渲染「签到」「任务」按钮（只留「额度」）。判定（`auth.Auth.IsEnterprise()`）与既有 `IsGlobal()`（D4 门控）在**同一批引用处并列书写**，`upstream` 侧零改动。

**企业版照常的能力**：选号派发、保活（token 刷新仍必需——不刷新同样会过期失效）、额度查询。

**企业切换会话（`token_source=enterprise_switch`）判定已删除**：JWT 里的 `token_source` 只记本次授权走了哪条流程，**不代表账号是企业形态**——实测两个带该章的**个人版**号，`enterpriseId` 空、`roles` / `resource_access` / `azp` / `aud` 与 `oneid_login` 号逐字段相同（与 WorkBuddy 客户端显示的「个人版」一致）。原先按上游 PR #162 的 A/B 结论把该章当「企业上下文」，跳过行为类任务并在面板提示重登；**实测证伪**：这两个号的成长任务（含只能由 `/v2/report` 行为事件点亮的 `expert_5`、`Library_read`、`Hp_Appearance`）全部 `claimed=true`，行为事件照常计分。故企业形态一律以 `enterpriseId` 为准（`auth.Auth.IsEnterprise()`），不再读 token 声明。

企业额度不在个人「资源包」体系内（`get-user-resource*` 对 `enterpriseId` 账号恒返回空 `Accounts`，面板因此长期显示 0），故额度改走 `POST /v2/billing/meter/get-enterprise-user-usage`：上游 `credit` 是**本周期已用**（与个人口径「剩余」语义相反），`limitNum` 是**分配给该账号的额度**，网关据此换算 `剩余 = limitNum - credit`；`limitNum = -1` 为不限量（面板显示「不限」，且不参与周期分桶）。企业配额按周期重置（`cycleResetTime`），未用完即作废，故周期末会参与 `prefer_expiring` 优先消耗。

> 成员账号**无权查询企业池总额度**（实测：池端点在成员 token 下返回 `403 not_authorized`，`/console/accounts` 显示 `isAdmin=false`）。面板展示的只是**该账号被分配的额度**；企业池余额只有企业管理员在管理后台可见。

#### 连登管家（签到排程末尾自动执行）

成长中心的连登档位（连续登录 7/14/28 天）兑换后发放积分 / 能量 / 补签卡 / **抽奖次数**，抽奖次数只能从兑换获得。管家在每日签到后自动跑一遍闭环（幂等，未解锁静默跳过）：

1. 查连登档位状态 → 已解锁（非 locked / 非 claimed）的档位自动**兑换**
2. 查抽奖次数 → **有次数自动全部抽完**，奖品记日志（`streak-bonus <uid>: 🎲 …`）

无需配置，跟随签到排程；到天数那天自动完成「兑换 → 抽奖」，无需人工盯。

**关闭定时任务**：用 `schedule.*_enabled: false` 显式关闭（六类都设 `false` 则调度器不空转，直接阻塞等待退出信号）。注意两点语义：

- **空数组与 `null` 表示「未配置 → 回落默认」**，不是「禁用」；真正关闭请用 `*_enabled: false`
- **禁用不会擦除小时配置**：`*_hours` 原样保留，改回 `true` 即恢复原时点；小时值必须是 0-23，非法值启动即报错
- 关签到会把「余额恢复即解冻」一起关掉，被硬冷却的账号只能等次日 04:00 自然到期

#### 活跃上报（独立排程）

对池内每个可用账号在 `activity_hours`（默认 `[10]` 整点）发送一条对话活跃上报（事件 `chat_request_send`，body 为数组，事件必须含 `userId`）：

- 一条上报同时点亮 growth 连登 + 解锁 `first_buddy` 任务（领养前置）
- 每号每天 1 次即可（单时点）：日活跃奖励按天去重，重复上报无额外收益
- `conversationId` 由网关生成（`wb2api-<ms>`），无需真实会话
- 限速：账号间间隔 800ms（与旅行同口径）
- **streak 自检**：上报成功后回读连登天数（只读 oracle），日志每号一行可 grep：`activity <uid>: streak days=N`。`days=0` 记 **warn**（`report OK but streak.days=0 (silent drop?)`，对应上游「200 但静默丢弃」）；回读失败记 warn 但不影响主流程（上报按天幂等，不重试，只观测）
- 手动诊断 / 补跑用 `python3 scripts/probe_active.py`（只读探测；写操作默认 dry-run，需 `--yes`）

#### 国际版每日活跃积分（实测：已自动到账，不需要 ACP / 外部钩子）

「国际版（`www.workbuddy.ai`）的每日 30 分拿不到」是常见疑问，也很容易误判成「必须走网页端 Agent 的完整 ACP/SSE 会话才算活跃」。**本仓实测否证了这个结论**：`activity_hours` 的活跃上报（`POST /v2/report`）本身就满足国际版的活跃判定，每日 30 分照发——网关里没有任何 ACP/SSE 沙箱代码。

依据（2026-09-30 → 10-09 本机生产部署，两个国际号，`GET /panel/api/packages` 的 `Bonus Pack`）：

| 账号 | Bonus Pack（30 分/天）`created_at` |
|---|---|
| `misakano7545` | 09-30、10-03、10-04、10-05、10-06、10-07、10-08、**10-09** |
| `misakano2975@gmail.com` | 10-03、10-04、10-05、10-06、10-07、10-08、**10-09** |

- **隔夜批处理结算**：行为发生在 D 日 → D+1 凌晨（约 02:00–04:30）批量发包，别期望上报当场到账。
- 判到账**只认包/余额**，不看连登回读：`report OK but streak.days=0` 是「视图与发放脱节」，不是没赚到（10-02 两号都打该告警，次晨照发）。
- 前提是活跃上报对国际号已放开（默认 `schedule.activity_enabled`，`activity_hours` `[10]` 整点）。
- 仍然成立的两条否定结论：桌面 `chat/completions` 对话**不**计活跃；只 `POST /console/as/conversations/` 建会话也不够（会话停在 `CREATING`，无输出、不加分）。

> 灵感来自上游 issue #141（Xyloz3n：建议加 `schedule.intl_active_script` 外部钩子或内建 ACP 骨架）。本仓用生产数据核完认为该需求**已经解决**，故不引入钩子/骨架——那只是把已经到账的积分再赚一遍，还要多背上凭证外传与脚本维护成本。

#### 猫猫旅行（独立排程）

对池内每个可用账号在 `travel_hours`（默认 `[9, 21]` 整点）单趟推进一次，每趟只做一个动作，不轮询不等待。默认两趟闭环：9 点领昨日到站奖励并派出，21 点领当日到站奖励（`daily_limit_reached` 自动挡住二次派出）。

| 探测结果 | 动作 |
|---|---|
| 无猫（`buddy` 为 `null`） | 先同意协议（幂等），再尝试领养；过门槛则 +300 积分并获得猫 |
| `state=idle` 且今日未派出 | 派出 `location_id=4`（古镇客栈；4 个地点收益 / 时长区间相同，无最优解） |
| `state=arrived` | 领取到站奖励（带 `record_id`） |
| `state=traveling` / 今日已达上限 / 未知状态 | 跳过 |

- 领养门槛未达标时上游返回 HTTP 400，每账号每自然日只尝试一次（跨日重试，记录仅存内存）；门槛可用活跃上报解除
- 限速：账号间间隔 800ms
- 每自然日 1 次派出：按 CST（Asia/Shanghai）自然日重置，与容器 `TZ` 无关
- 失败隔离：单账号失败只跳过该账号当趟；401 不强刷（token 刷新交保活时点）

## API 端点

**余额后台刷新**（`schedule.balance_refresh_enabled`，缺省开启）：每 `balance_refresh_minutes`（缺省 5）分钟并发查询全部账号余额并更新池内积分——两次签到时点之间 credits 保持新鲜，余额恢复的冷却账号也会自动解冻（语义同签到，但不做签到不刷 token）。面板「立即刷新」按钮也是全量刷余额；5 秒自动轮询只读内存，不打上游。

**补领清扫**（`schedule.task_sweep_enabled`，缺省开启）：每 `task_sweep_minutes`（缺省 15）分钟遍历可用账号，只做两件事——accept 掉 `not_accepted` 的任务（默认口径与小程序口径分开提交），claim 掉 `progress` 已达标但未领的任务（mp 专属码走 mp 领奖端点）。它**不跑任何行为链路**，与 `autoActions` 白名单无关，属于纯补领兜底。

为什么需要它：新号自动跑成长任务时，任务往往还没达标（`awaiting_progress`），而成长队列一天只跑一次（`schedule.growth_hours` 缺省 01:00）、白名单外的任务码永远进不了队列——于是「任务达标了、面板进度是满的、积分却不涨」没有任何补领路径。领奖判据只取 `progress`（`Task.Claimable`）而不是 `accept_status`：后者会在回读时短暂转 `completed` 随后被整体回滚，据此领奖会误领。领奖幂等（重复领返回 `already_claimed` → 0 分 0 能），所以宁可多跑一轮也不漏领。已禁用 / 国际区 / 企业版账号一个上游请求都不发；正在跑任务动作的账号本轮让位（与单任务 / 一键完成 / 成长队列共用 per-account 锁）。

## 🖥️ Web 管理面板

内嵌式管理面板（`internal/panel`，前端 go:embed 单文件打进二进制，无外部构建依赖），服务启动后访问：

```
http://127.0.0.1:7863/panel/
```

鉴权与 API 同口径：`api_key` 非空时面板要求输入一次密钥（浏览器 localStorage 记住）；为空则直接可用。
界面支持**明暗主题切换**（首次跟随系统偏好，点击按钮两态翻转并记住选择），左侧导航分四个视图：

| 视图 | 功能 |
|---|---|
| **账号池** | 统计条（总数/可用/冷却/禁用/可用积分合计/粘性会话）+ 账号表：状态标签（可用/限流冷却/积分冷却/熔断/已禁用）、积分量条、今日已用（本网关实测：上游 credit 回执累加；未装配用量记录器或今日有请求但未拿到回执时为「—」）、成功失败计数、在途、单号操作（签到/余额/任务/解冻/禁用/移除）；批量「全部签到」「旅行巡检」「活跃上报」「全部保活」 |
| **添加账号**（顶部按钮） | 浏览器内完成 OAuth 设备授权（显示授权链接 + 自动轮询），登录后凭证落盘并**热加载进池，免重启** |
| **积分任务**（账号行内「任务」按钮） | 展示全部任务（进度 / 奖励分数与能量 / 状态）；「全部接受」批量报名；「一键完成」覆盖 **17 个任务**（推进进度 + 异步计分等待 + **自动领奖**，幂等可重复点）；其余任务展示操作指引 |
| **模型与档位** | 实时查询上游：每模型的积分倍率、默认思考档、支持的档位（含「off（可关）」）、上下文长度与最大输出；若存在探测数据，最大输出列显示**实测上限与钳制告警**（见「探测模型真实输出上限」）。列表支持**按条件查询**：关键词（ID / 名称 / 描述 / 厂商，空格分词 AND）、域（CN / Global）、能力（工具 / 视觉 / 思考 / 默认）、思考档位、价格（折扣 / 限时免费 / 打折），以及按倍率、上下文、最大输出、ID 排序。**出图模型的倍率另有口径**：真实单价在每次出图回执 `usage.credit` 里，上游目录对出图模型**已基本不再报牌价**——CN `hunyuan-image-alpha` 实扣固定 **5.71/张**（与尺寸、画质、`n` 无关，回执带 `output_image_coefficient:1`），global `hy-image-3.5` 实扣固定 **0.27/张**（low/medium/high × 512/1024/1536 六档同价；回执恒 `output_image_tokens:15000` 但不带 coefficient——**token 数不代表单价**，按 token 反推价格会算错）。旧的 global `gpt-image-2.5-sunburst` 已下架（`400 code=14401 route config not found`），不再列出。面板因此把「牌价」与「实扣」分列，并按尺寸×画质分档显示（`charge_variants`），不用均值互相覆盖 |
| **用量** | 指标卡（请求数 / 总 token / 平均缓存命中率 / prompt / completion / 失败 / 平均延迟）+ Token 时序图（渐变柱、均值线、峰值标注）+ 用量明细（按账号 / 模型 / 域切换）+ 积分扣除历史。**时间范围**支持 今天 / 近 24 小时 / 近 3 天 / 近 7 天 / 近 30 天 / 全部历史 / **自定义区间**（精确到分钟），卡片、表格与图表全部按同一窗口统计 |
| **配置** | 在线编辑 config.json：API 密钥、版本更新（自动更新开关与上海时间）、定时任务（四类任务时点与开关、余额刷新间隔）、账号池与流量治理参数、上游超时与 UA、提示词模式、脱敏/粘性开关、日志来源记录开关 |
| **运行日志** | **请求记录表**（时间 / 结果 / 模型 / 账号 / **来源 IP** / **User-Agent** / 耗时 / Token / 积分 / 请求 ID），支持关键词与结果筛选、读取条数，以及 今天 / 近 24 小时 / 近 7 天 / **自定义区间**等**时间范围**查询（由归档侧按时间取，不是筛已拉取的条目）+ 最近 500 行服务日志（按任务 / 对话 / 系统分频道，可开关自动滚动），并新增 **积分历史**（每次真实查到余额与上次比对，变动即留痕） |

**配置热生效**：保存配置后，`api_key`、`cooldown.soft_rate`、`features.sanitize_blacklist_fingerprints`、
`models.hidden`、`models.allowed`、`models.aliases`、`logging.request_client_info`、`pool.*`（熔断/在途/权重/保底倍率上限）、`schedule.*`（时点/开关/余额刷新间隔）、`update.*`（自动更新时间）**立即生效，无需重启**；
涉及进程装配期依赖的字段（`listen`、`auth_dir`、`state_file`、`upstream.*`、`upstash.*`、`session_sticky.ttl`、`admin`、`metrics`、`alerting`）
保存后会提示"需重启进程生效"。配置写入采用「深合并且原子替换」：只更新面板表单覆盖的键，
用户手写的未知键与其余字段原样保留。

面板左上角会显示当前版本；启动后会定期查询 GitHub Release，发现更新时显示提醒。设置页可手动检查、打开 Release 或一键更新。更新前会校验 GitHub SHA-256 摘要并在替换失败时恢复旧程序；Docker、systemd / Windows 服务等托管环境只提示手动更新，避免覆盖由宿主机或镜像管理的程序文件。

顶部「刷新」按钮 = 向上游全量查询真实余额并回写（5 秒自动轮询只读内存，不打上游）。

面板后端接口挂在 `/panel/api/*`（同一 Bearer 鉴权），可脚本化调用；账号运维操作均落到池既有入口（`Revive`/`Disable`/`Remove` 等），与 `/status` 观测口径一致。

**安全响应头**：面板页面与全部 `/panel/api/*` 响应统一带 `Content-Security-Policy`（`default-src 'none'`，脚本仅同源，`frame-ancestors 'none'` 禁嵌套）、`X-Content-Type-Options: nosniff`、`X-Frame-Options: DENY`、`Referrer-Policy: no-referrer` 等；前端脚本独立为同源 `app.js`，不含内联脚本与内联事件处理器。

**鉴权实现**：`internal/httpauth` 统一 server 与 panel 的 Bearer 校验，使用 SHA-256 摘要 + `subtle.ConstantTimeCompare` 常量时间比较（避免逐字节比较泄露密钥信息）；上游返回的 `uid` 经白名单校验（`[A-Za-z0-9_-]`，长度 ≤64）后才用于拼凭证文件名，防止路径穿越。

> ⚠️ 公网部署提示：服务自身只提供明文 HTTP，**请务必置于 HTTPS 反向代理之后**（Nginx/Caddy 等）并配置访问限流；仅本机或私有网络使用时可直接运行。

### 账号级代理池

账号可绑定出站代理节点，让不同账号走不同出口 IP（或多号共用同一出口 IP）：

- **节点来源**：机场订阅链接导入（服务端拉取，UA `clash-verge/v2.0.0`；Clash YAML 与 base64 URI 订阅均支持，内嵌 [mihomo](https://github.com/MetaCubeX/mihomo) 库解析与拨号），也可手动粘贴 URI / YAML 片段；
- **绑定语义**：同一节点可被多个账号绑定 = 共用同一出口 IP；节点删除/订阅重同步**真正消失**的节点会自动解绑其账号（内容未变的节点保留绑定，同名节点换服务器也保留绑定）；停用节点 = 绑定它的账号回落直连（绑定意图保留，重新启用即生效）；
- **WAF 分组**：出口 IP 被 WAF 拦截的 fail-fast 判定按**实际出口**分组——绑定已删/停用节点的账号实际走直连，与直连账号同组；一个代理被拦不会误停其他出口的轮转，共用同一代理的账号仍在同组内互相连坐；
- **同步安全**：解析不出节点、或解析出的节点全部校验失败时**拒绝替换**（保留原节点与上次同步时间并返回错误），同步失败不会清空订阅；重复同步内容不变的订阅不会掉绑定，也不会重置节点的启用状态与延迟观测；
- **持久化**：节点与订阅落 `data/proxies.json`（与 state.json 同目录规则），绑定关系落 state.json 的 `proxy_id` 字段，重启均不丢；
- **无新配置键**：延迟测试地址（`http://www.gstatic.com/generate_204`）与订阅拉取超时为内置默认；全部管理走面板 API（`/panel/api/proxies*`、`/panel/api/subscriptions*`、`POST /panel/api/accounts/{uid}/bind_proxy`）。

## 🔌 API 端点

| 端点 | 鉴权 | 说明 |
|---|---|---|
| `POST /v1/chat/completions` | Bearer（`api_key` 非空时） | `chat_completions`：OpenAI 兼容补全；流式/非流式；请求体上限 8 MiB |
| `POST /v1/responses` | Bearer（`api_key` 非空时） | `codex_responses`：Codex Responses 入站，转成现有 chat 完成并回写 Responses 事件流。不保存 `previous_response_id` / `store` |
| `POST /v1/messages`、`POST /messages` | Bearer 或 `x-api-key`（`api_key` 非空时） | `anthropic_messages`：Anthropic Messages 入站，转成现有 chat 完成并回写 Messages JSON / SSE。不回传 thinking（上游没有 signature） |
| `GET /v1/responses` | Bearer（`api_key` 非空时） | 固定回 **426 Upgrade Required**（带 `Upgrade: websocket`）。Codex 客户端在 `supports_websockets`/`prefer_websockets` 下会先探 WS 升级，426 是它**立刻且粘性**回落 HTTPS 的信号；否则它要空转 `stream_max_retries` 次才回落（日志里的 `Reconnecting… n/5`）。本网关不保存 `previous_response_id` / 连接内状态，WS 复用无从谈起 |
| `GET /v1/models` | Bearer（`api_key` 非空时） | 模型列表（纯动态拉取，缓存 1h；失败返回空列表 + 5min 负缓存）；**国际版（global）目录以官方桌面端 UA 族为准**——只有该族下发的模型进目录，IDE/CLI 族与企业端点只用来补同 id 的 context/efforts/倍率等字段（issue #216：另两族的独有模型实测在 chat 端点回 11102，列出来只会让客户端选到死模型）；每模型带 `context_length`/`max_output_tokens`（四级查找链：上游目录 → 内置知识表 → model.json 缓存 → models.dev）、`reasoning_supported_efforts`/`reasoning_default_effort` 思考档位及描述/标签/倍率等全字段（上游有返回时） |
| `GET /status` | Bearer（`api_key` 非空时） | 账号状态汇总 + 每账号详情（积分/冷却/熔断/在途/粘性）+ `model_locks`（模型级限流全清单，无锁为 null） |
| `GET /healthz` | 无 | 健康检查：有 healthy 且未占满账号返回 200，否则 503；响应带身份标识（见下） |
| `GET /metrics` | Bearer（`metrics.enabled` 时才存在） | Prometheus 文本。缺省不注册 |
| `POST /admin/tasks/{name}/run` | Bearer（`admin.enabled` 时才存在） | 立刻补跑 `checkin` / `activity` / `keepalive` / `travel` / `blackcat`，202，同名在跑则 409 |

成功的 chat 响应带 `X-Wb-Account`（实际应答账号的 uid）。`budget.daily_credit_limit` 大于 0 时，当日已观测扣费到顶后 chat 回 429 `daily_budget_exceeded`。`schedule.jitter_minutes` 把排程从整点摊开，0 仍是整点。`admin.audit_enabled` 把 /admin 操作追加到 `admin.audit_file`。`alerting.enabled` 在健康账号数、熔断数或 WAF 拦截越界时 POST webhook。这四项改完要重启；`budget.daily_credit_limit` 和 `jitter_minutes` 保存后即生效。

> 鉴权规则：仅当 `api_key` 非空才校验 `Authorization: Bearer <api_key>`；**`api_key` 为空时上述端点直接放行**；`/healthz` 恒无鉴权。

`/healthz` 响应示例（200 / 503 同结构，仅状态码与计数变化）：

```json
{"healthy": 2, "total": 3, "service": "workbuddy2api"}
```

响应同时带 `X-Service: workbuddy2api` 头。这两个身份标识用于区分**本网关**与同端口上可能残留的其他服务——对方即使返回 2xx 也不会带该字段 / 头，宿主探测据此避免"假成功"。

**宿主健康探测指引**：强校验（推荐）用 `/status` + `api_key`——只有持有正确 `api_key` 的本网关返回 200，其他服务返回 401 / 404；弱校验（不适合持 key 的负载均衡器）用 `/healthz` + `service` 字段判据（`/healthz` 恒无鉴权，`service == "workbuddy2api"` 才算命中本网关）。容器自带 `HEALTHCHECK` 用的就是弱校验（仅进程内自检，够用）。

### 流式行为细节

- 出站请求强制 `stream:true`；SSE 帧按 OpenAI 规范**白名单重建**（`reasoning_content` 保留、工具调用按 index 合并、未知字段剥离）
- 保证恰好一个 `data: [DONE]`（上游漏发时兜底补写）；空流先写一帧 `error` 再补 `[DONE]`
- 非流式请求由本地聚合完整 SSE 流为单 `chat.completion` 响应（含 `reasoning_content` / `tool_calls`）
- 正文里的原生工具调用标记在透传前还原为 `delta.tool_calls`（见「原生工具调用标记还原」）：命中时一帧拆成「正文帧 + N 个调用帧 + 收尾帧」，上游的 `finish_reason: stop` 改写为 `tool_calls` 且排在调用帧之后；未命中时逐字节透传

### 上游端点

上游接口均为 CodeBuddy 官方 CLI / 插件使用的**非公开 / 逆向接口**，未见公开 API 文档；路径及 Host 以代码内常量为准（见文末出处表）。两类 base：

- **`www.workbuddy.cn`**：聊天补全（SSE）、模型目录、growth 域（旅行 / streak）——官方桌面端 `product.json` 的 endpoint；`copilot.tencent.com` 是它 `NetworkFailover` 里的备选入口，可用 `cn.chat_base` 回填
- **`www.codebuddy.cn`**：每日签到、余额查询、活跃上报、小程序上报（CLI 指纹域，任务计分依赖）
- **`copilot.tencent.com`**：OAuth 与 token 刷新（官方 CLI 口径，`internal/loginsite` 单独维护）

| 相对路径（绝对路径见出处表） | 方法 | 用途 |
|---|---|---|
| `chat/completions` | POST | 聊天补全（SSE） |
| `console/enterprises/personal/models` | GET | 动态模型列表 |
| `plugin/auth/token/refresh` | POST | token 刷新 |
| `billing/meter/daily-checkin` | POST | 每日签到 |
| `billing/meter/get-user-resource` | POST | 余额查询 |
| `report` | POST | 对话活跃上报（`chat_request_send` 事件数组，必须含 `userId`；点亮连登 / 解锁领养） |
| `plugin/auth/state?platform=CLI` | POST | OAuth 取授权 URL |
| `plugin/auth/token?state=` | GET | OAuth 轮询取 token |
| `plugin/login/account?state=` | GET | OAuth 取账号信息 |
| `activity/growth/buddy/agreement` | POST | 猫猫旅行：同意协议（幂等） |
| `activity/growth/buddy/first` | POST | 猫猫旅行：首次领养 |
| `activity/growth/buddy/info` | GET | 猫猫旅行：查询猫档案 |
| `activity/growth/buddy/travel/status` | GET | 猫猫旅行：旅行状态 |
| `activity/growth/buddy/travel/depart` | POST | 猫猫旅行：派出 |
| `activity/growth/buddy/travel/claim` | POST | 猫猫旅行：领奖 |
| `activity/growth/streak` | GET | 连登天数 + 兑换档位状态（活跃自检 / 连登管家） |
| `activity/growth/redeem` | POST | 连登档位兑换（`{tier, client_token}`；未解锁 403） |
| `activity/growth/lottery/summary` | GET | 抽奖次数查询 |
| `activity/growth/lottery/draw` | POST | 抽奖一次（`{client_token}`，消耗 1 次） |
| `activity/growth/tasks` | GET | 任务列表（含 reward_credit/reward_energy/progress） |
| `activity/growth/tasks/accept` | POST | 接受任务（`{"task_codes":[...]}`） |
| `activity/growth/tasks/<task_code>/claim` | POST | **领取任务奖励**（任务码在路径、无 body；**Web 域 `www.workbuddy.cn`**，非 CLI 域——这是领奖能成功的关键） |

出站请求统一携带 `CLI/2.63.2 CodeBuddy/2.63.2` UA（可被 `upstream.user_agent` 覆盖）；聊天请求带账号头（`X-User-Id` 等），**永不携带 `X-Refresh-Token`**（该头只出现在 token 刷新请求）。领奖请求额外带 `x-client-platform: web` 与 workbuddy.cn 的 Origin/Referer。

## 请求级日志

每个 `/v1/chat/completions` 请求结束时输出一行表格日志（stdout）：

```text
| #001 | 18:31:31 | deepseek-v4 | stream | 200 | uid=0851ce35 | TTFB=801ms | tok=60 | 23.5tok/s | total=2.6s |
```

| 字段 | 说明 |
|---|---|
| `#001` | 进程级请求序号 |
| `18:31:31` | 结束时刻 |
| `deepseek-v4` | 模型名（超 11 字符截断） |
| `stream` / `sync` | 请求模式 |
| `200` | 状态码 |
| `uid=0851ce35` | 账号 UID 前 8 位 |
| `TTFB` | 流式首帧耗时（非流式为 `-`） |
| `tok` | 输出 token 数；上游把思考算进 completion，观测到就追加 `think=N` |
| `tok/s` | 生成段速率 = 输出 token ÷ (总时长 − TTFB)；**无 TTFB 观测时记 `-`** |
| `total` | 总时长 |

速率只在能测出「生成段」时报：非流式没有首个 data 帧，端到端耗时里混着提示处理
（实测 35 万 token 提示、60 输出 token 的请求只有 16~90 tok/s），报出来与流式行不可比，
所以留 `-`。`think=` 用来分辨「模型在想」与「模型真慢」——高推理档流量里思考常占
completion 的七到九成。

**敏感度**：日志不含任何 token 明文（详见[安全与合规](#安全与合规)），无落盘日志文件。

## 部署运维

### Docker 镜像

多阶段镜像（`golang:1.23-alpine` 构建 → `alpine:3.20` 运行）一次编译全部四个二进制并随镜像分发：

- **wb2api**（主服务）、**signin_bin**、**login**、**credit** + 脚本（`login.sh` / `signin.sh` / `credit.sh` / `scripts/probe_active.py`）
- 以 `app` 用户（uid 10001）运行，`app/auths` 与 `app/data` 预建
- 镜像内默认落 `config.example.json` 作为空配置（不含密钥），生产用挂载卷覆盖 `/app/config.json`
- 内置 `HEALTHCHECK`（`wget /healthz`，30s 间隔）

账号 / 数据通过 `docker-compose.yml` 卷挂载持久化：`./auths`、`./data`、`./config.json`。

### 工具脚本

| 脚本 | 用途 |
|---|---|
| `./login.sh` | OAuth 登录 → 落盘 auth → 重启容器 |
| `./signin.sh [auths_dir]` | 批量签到（过期先刷新） |
| `./credit.sh` / `./credit.sh -json` | 积分日报（美化 / 原始 JSON） |
| `python3 scripts/probe_active.py` | 活跃上报手动诊断 / 补跑（probe=只读 / report=单号上报 / unlock=单号领猫 / ALL=全池；写操作默认 dry-run，需 `--yes`） |
| `python3 scripts/probe_max_tokens.py` | 探测各模型**真实输出上限**（区分静默钳制与模型主动收尾），`--panel-out` 结果可直接进面板展示（见下节） |

二进制不在 git 中：脚本首次使用自动 `go build` 对应 `cmd/*`（Docker 镜像内已预编译）。

### 探测模型真实输出上限

上游 `/v3/config` 里的 `max_output_tokens` 是**声称值**，普遍虚高：实测 16 个 CN 模型中 8 个被
**静默钳制**（请求 `max_tokens` 更大也不报错，输出到真实上限即截断），最狠的声称 1M 实际 32K。
「模型与档位」视图因此支持在最大输出列叠加**实测标注**：

- 🔴 `32K ⚠ 钳制 12×` —— 实测被截断于 32K，声称值的 1/12（`finish=length` 判据，可信）
- 🟢 `48K ✓ / 64K ↑` —— 实测与声称一致 / 实际比声称更大
- ⚪ `≥40K` / `?` —— 满额未触顶（下界）/ 模型主动收尾未测出

实测值**不写死在代码里**——它来自探测工具写入的数据文件，上游调整后重跑一次即自动刷新：

```bash
# 在网关所在机器上（探测会真实消耗积分；单模型预算默认 600s，并行 4）
python3 scripts/probe_max_tokens.py   --base http://127.0.0.1:7863/v1 --key sk-xxx   --panel-out data/output_probes.json

# 断点续测 / 只测指定模型 / 预览计划
... --resume
... --models cn:glm-5.2 --panel-out data/output_probes.json
... --dry-run
```

文件落在 state 文件同目录（默认 `data/output_probes.json`，`data/` 已被 gitignore），面板
`GET /panel/api/model_probes` 只读透传，写入后**下次查询即生效，无需重启网关**；未探测的
模型不受影响。探测判据（两种停止的区分 / 提示词量级匹配 / 并行与时间预算）的设计细节
见脚本头部注释。

### 账号管理

- 多账号复制 `auths/workbuddy-<uid>.json` 即可，池启动时自动对齐目录
- Session 失效账号被禁用（`disabled_reason` 透出在 `/status`）后，可用 `./login.sh` 重新登录覆盖凭证；已持久化 `disabled=true` 的账号可在源码侧调用 `Pool.ReviveDisabled(uid)` 复活（`state.json` 中清除 `disabled` 标志）
- 备份 = `auths/`（凭证）+ `data/state.json`（池状态：积分 / 冷却 / 计数）；配置 Upstash 后状态另镜像至 Redis（7 天 TTL）

## 安全与合规

### 本仓定位与研究目的

本仓的定位是**协议研究与个人自用**：记录客户端如何经网关把平台提供的模型额度转成 OpenAI / Codex / Claude Code 兼容形态，以及这条链路上的协议细节、前缀缓存复用与错误分类。文中出现的端点、请求头与错误码都来自实测记录，用途是说明实现依据，不是提供绕过手段。

这不构成对任何平台服务条款的豁免，也不代表本仓认可以下用法：

- 违反目标平台用户协议或所在地法律法规的用途；
- 批量注册小号、聚合多号池后**对外开设中转站、售卖额度或二次分发**——这是上游于 2026-10-21 停更的直接原因之一，也是本仓明确反对的用法。

本仓只提供代码，**不提供账号、额度、托管服务，也不代办注册或充值**。使用方式是否合规由使用者自行判断，后果由使用者承担。

### 1. 凭据管理（auths）

- **位置**：`./auths`（`auth_dir` 可配），文件名 `workbuddy-<uid>.json`
- **内容**：明文 `accessToken` / `refreshToken` + 账号元信息（`account.uid` / `enterpriseId` / `nickname`）
- **权限**：容器内以 `app` 用户（uid 10001）运行；token 刷新由 `SaveAtomic` 以 `0600` 原子写回（tmp + rename）；`login.sh` 首次落盘遵循登录 umask，建议手动 `chmod 600 auths/*.json`
- **切勿提交 git**：`.gitignore` 已排除 `auths/`、`data/`、`backups/`、`config.json`、`*.key`、`*.pem`、`*.env`、`docs/` 及除 README 外的全部 `*.md` 工作文档
- **可从官方 CLI 直接导入**：官方 CodeBuddy CLI 的登录态在 `%LOCALAPPDATA%\CodeBuddyExtension\Data\Public\auth\Tencent-Cloud.coding-copilot.info`（Linux/macOS 对应 `~/.local/share`、`~/Library/Application Support`），字段与本仓 auth 文件同构（`account.uid/nickname` + `auth.accessToken/refreshToken/domain`），复制成 `auths/workbuddy-<uid>.json` 即可入池，无需重走 SSO。**两处差异已由解析层吸收**：① 官方 `expiresAt` 是**毫秒**（本仓内部按秒，`Parse` 自动归一，否则到期时间会落到公元 58800 年 → token 永不刷新 → 一个月后静默全 401）；② 官方国际站 domain 是 `www.codebuddy.ai`（本仓已按 `*.codebuddy.ai` 判 global，并按 domain 选上游主机）

### 2. 网络暴露与日志敏感度

- 默认监听 `:7863`，compose 暴露 `0.0.0.0:7863`，**无内置 TLS**；公网部署必须设置 `api_key`，建议前置反代 / 内网
- 请求日志字段：序号 / 模型 / 模式 / 状态码 / **uid 前 8 位** / TTFB / token 数——**不含** `accessToken` / `refreshToken` / `api_key` 明文（不读取 `Authorization` 头）
- 日志写 **stdout / stderr**（容器内进入 `docker logs`），代码无任何落盘日志文件

### 3. 发布来源与合规边界

- **预编译二进制**：推送到 `main` 或手动运行时，Actions 按系统架构分开上传 artifact，名字是 `wb2api-panel-<ref>-<os>-<arch>`，里面是主程序、`config.example.json`、`README.md`。推送 `v*` tag 时同样构建，并各挂一个 `wb2api-panel-<tag>-<os>-<arch>.zip` 到 Release。Docker 仍由本地 `docker compose build` 构建
- 登录 / 签到 / 积分工具：`./login.sh` / `./signin.sh` / `./credit.sh`
- **无产物校验和**：`go.sum` 仅约束 Go 模块依赖；Docker 镜像由本地 `docker compose build` 生成，未引用第三方镜像
- 上游 CodeBuddy 属腾讯系商业产品，本项目是其**非官方 OpenAI 兼容网关**；使用其账号做 API 网关涉及目标平台服务条款与账号风险，作者不对账号封禁、条款违约或使用结果负责

### 4. 授权使用边界

- 仅限**本人授权账号**、本机 / 私有环境测试
- 不得共享、转售、违规分发，或用于违反目标平台条款的用途
- 遵守 CodeBuddy 平台服务条款与所在地法律
- 妥善保管 `auths/`（明文凭证）与网关端口

## 常见问题

### 429 code=6004（模型级限流）的冷却语义？

上游 `429` + `code 6004` / `code 14003` 都是**模型级**信号，**不是账号整体被限流**：账号健康，只是这个模型此刻不可用（同号换模型立即可用）。

- **6004 冷却到上游重置时间**：msg 带「将在 … 重置」时，该模型的冷却 `until` 精确等于该墙钟（按 UTC+8 解释），并封顶 `soft_rate_max`（默认 2h）
- **14003 用独立短窗口**：`14003` 的 msg 是 `too many requests`、displayMsg「模型繁忙，请换模型或稍后重试」，body 里**没有**恢复时刻。它只停 (账号, 模型) 60s 起，按命中次数翻倍、封顶 3 分钟；不套 `soft_rate` 的 600s→2h 阶梯（否则一次瞬时抖动就变成十分钟不可用）
- **切模型立即可用**：冷却由 6004/14003 触发时会记录触发模型；同一账号改用**其他模型**请求时视为可用
- **只有其余 429 才走账号级指数退避**：非 6004/14003 的普通软限流（或没有模型名的场景）→ `soft_rate`（600s 起，连续触发指数退避，封顶 `soft_rate_max`）

### 多图会话请求体超限怎么办？

网关**不再设请求体上限**（`server.max_body_mb` 已移除，对齐上游）：任意大小的请求体都会完整读入并转发上游，超限类问题由上游自然返回错误——其响应信息量更大（能看到上游的真实策略），网关不再以 413 提前拦截。

- 多图/长上下文会话（历史图片每轮以 base64 重发，编码再膨胀约 37%）不会再撞网关侧 413
- 若上游真的返回 413/超限错误，网关按既有错误分类链路如实透传（不打码、不罚号——超限是请求侧问题）
- 客户端中途断流导致的半截 body 在读入阶段即报 `400 invalid_request`，不会把截断 JSON 喂给上游（issue #41 语义保留在读错误路径）

### Docker 部署登录后报「写入 auths/…json.tmp 失败： permission denied」？

容器以 `app` 用户（uid 10001）运行，而宿主机挂载的 `./auths`、`./data` 目录属主不是它——写凭证 tmp 文件被拒。三种解法任选（前两种均**无需 root 容器**）：

```bash
# 方案 1（推荐，非 root）：让容器以你自己的 uid 运行——挂载目录本来就是你建的
PUID=$(id -u) PGID=$(id -g) docker compose up -d --force-recreate
# 或写进 .env 文件长期生效（.env 已被 .gitignore 忽略）：
#   echo "PUID=1000" > .env && echo "PGID=1000" >> .env

# 方案 2：把挂载目录属主交给容器默认用户（需要 sudo）
sudo chown -R 10001:10001 ./auths ./data ./config.json

# 方案 3：compose 设 user: "0:0" 以 root 运行（NAS/群晖不便 chown 时用）
```

报错信息里自带这条指引；compose 的 `user` 已参数化为 `${PUID:-10001}:${PGID:-10001}`。

### 账号被 Disable 后如何恢复？

- **用 `./login.sh` 重新登录**覆盖凭证，重启后自动回池；
- 或源码侧调用 `Pool.ReviveDisabled(uid)` 清除 `disabled` 状态（`state.json` 同步刷新）。

### 系统提示词被内容策略误杀怎么办？

默认 `prompt.mode=custom` 已用网关自有提示词替换客户端 system，从源头消除大部分误报；用户 / assistant 消息中的指纹串由 `features.sanitize_blacklist_fingerprints` 清洗，两层叠加。`passthrough` 模式下首遇拦截会自动换 Degraded 中性提示词同请求重试一次。

### 如何让官网「使用端」列显示为 WorkBuddy？

官网「使用端」列按出站请求 UA 服务端归因。配置 `upstream.user_agent: "WorkBuddy/2.x.x"`（或环境变量 `WB2A_USER_AGENT`）即可改写全部出站请求的 UA；默认保持 `CLI/2.63.2 CodeBuddy/2.63.2` 现状（指纹净化考虑，可配而非改死）。

## 关键断言 ↔ 代码出处

| 断言 | 出处 |
|---|---|
| `prompt.mode` 默认 `custom` | `cmd/server/config.go:148` |
| 请求体无网关侧上限（max_body_mb 已移除） | `internal/server/handler.go` chatCompletions 读 body 段 |
| 出站强制 `stream:true` | `internal/upstream/payload.go:28` |
| DeepSeek 思维链注入（`thinking.type=enabled`） | `internal/upstream/thinking.go:110` |
| 默认 `reasoning_effort` 档位 = `high` | `internal/upstream/thinking.go:32` |
| `reasoning_content` 多轮回填（assistant 消息） | `internal/upstream/thinking.go:54` |
| Degraded 中性提示词常量 | `internal/prompt/prompt.go:25` |
| 降级触发与次日 00:00 CST 重置 | `internal/server/degrade.go:30`（Trigger）、`:46`（nextMidnightCST） |
| 6004 模型级限流 code 与重置时间解析 | `internal/upstream/client.go:127`、`internal/upstream/client.go:147` |
| `11101` / Unmarshal 失败不罚号 | `internal/upstream/client.go:114-115`；处理分支 `internal/server/handler.go:489` |
| 出站 UA 覆盖（空 = 现状 `CLI/2.63.2 CodeBuddy/2.63.2`） | `cmd/server/config.go:73`；接线 `cmd/server/main.go:96` |
| session-dead 连续阈值 3 才禁用 | `internal/pool/pool.go:249-253`（`sessionDeadThreshold`） |
| `ReviveDisabled` 人工复活 | `internal/pool/pool.go:951` |
| disabled 账号透出 `disabled_reason` | `internal/pool/pool.go:1162-1165` |
| 硬冷却至次日 04:00 | `internal/pool/pool.go:882`（`CooldownUntilTomorrow4AM`） |
| 软冷却退避封顶 2h | `internal/pool/pool.go:247`（`defaultSoftRateMax`） |
| Top-5 候选短名单 | `internal/pool/pool.go:584` |
| `activity_hours` 默认 `[10]` | `cmd/server/config.go:135` |
| 活跃自检回读 streak | `internal/scheduler/scheduler.go:227`（`checkActivityStreak`） |
| streak 端点 `activity/growth/streak` | `internal/upstream/travel.go:24`（常量）、`:139`（`GrowthStreak`） |
| Redis 粘性镜像 7 天 TTL | `internal/redisstore/redisstore.go:21` |
| 静态模型表含 `deepseek-v4-flash` 等 | `internal/server/handler.go:146` |

## 免责声明

本项目仅供学习和研究使用。使用者需遵守 CodeBuddy 服务条款，自行承担使用风险（包括账号封禁、条款违约等）。作者不对任何因使用本项目产生的直接或间接损失负责。

## License

本项目采用 [MIT License](LICENSE) 开源协议。

- 允许任意使用、复制、修改、合并、发布、分发、再授权及销售
- 再分发（源码或二进制形式）时，请保留原仓库的 MIT 版权声明与许可声明（如在 NOTICE 或 README 中注明原始出处 `https://github.com/Sliverkiss/workbuddy2api`）
- 本项目不授予任何上游（CodeBuddy / 腾讯）接口或服务的权利；使用者仍需自行遵守上游服务条款
