# 个人Infra梳理

> 来源: https://chatgpt.com/share/6ae3454e-2e94-83ee-abf5-2762146422e7 · 导出于 2026-10-29

## 🧑 User

我在整理我的个人infra该做哪些事情，比如说这么几大块
1.网络虚拟化
1.1设备虚拟网内互联
2存储虚拟化
3	计算虚拟化
3.1AI infra 3.1.1      协议兼容层 cc-switch  3.1.2 agent-loop+沙盒 3.1.3 Agent远程控制 

这样来梳理

我建议把你的个人 Infra 按照 **基础资源虚拟化 → 通用运行环境 → AI Infra → 统一控制与运维** 这条主线整理。

你现在的分类方向是对的，而且很适合形成一个长期维护的个人基础设施体系。但我建议做一个调整：

**不要按照具体软件或项目来划分顶层结构，而是按照提供的基础能力来划分。**

例如：

- WireGuard、Tailscale 属于网络虚拟化的实现方案。
- Docker、VM、Sandbox 属于计算资源的运行与隔离能力。
- cc-switch、Agent Loop 属于 AI Infra。
- Raven、OpenClaw、Claude Code 属于运行在 AI Infra 上的服务或应用。

这样以后更换技术实现时，不需要重新组织整个体系。

## 一、推荐的 Infra 能力树

<box border radius="xl" padding={3} gap={2}>
  <text color="secondary" weight="medium" size="xs">PERSONAL INFRA · CAPABILITY MAP</text>
  <box background="surface-secondary" radius="lg" padding={3} align="center" gap={1}>
    <icon name="network" size="lg"/>
    **Personal Infrastructure**
    <text color="secondary" size="xs">个人可控的分布式计算与 AI 工作环境</text>
  </box>
  <grid columns={2} gap={2}>
    {#each [{n:"01",name:"网络虚拟化",en:"Network",desc:"连通、路由、访问控制",ic:"network"},{n:"02",name:"存储虚拟化",en:"Storage",desc:"持久化、共享、备份",ic:"database"},{n:"03",name:"计算虚拟化",en:"Compute",desc:"部署、运行、隔离、调度",ic:"server"},{n:"04",name:"AI Infra",en:"Intelligence",desc:"模型、Agent、工具执行",ic:"brain-circuit"},{n:"05",name:"控制与运维",en:"Control Plane",desc:"身份、配置、监控、自动化",ic:"sliders-horizontal"}] as item}
      <grid-item>
        <box border radius="lg" padding={3} gap={1}>
          <row align="center" justify="between">
            <icon name={item.ic} color="secondary"/>
            <text color="tertiary" size="2xs">{item.n}</text>
          </row>
          **{item.name}**
          <text size="xs" color="secondary">{item.en}</text>
          <text size="xs">{item.desc}</text>
        </box>
      </grid-item>
    {/each}
  </grid>
</box>

注意：这里我把 **AI Infra 从计算虚拟化中独立出来**。原因是 AI Infra 不仅消耗算力，还涉及模型 API、协议兼容、Agent 状态、工具调用与远程操作，是一个横跨网络、存储和计算的上层能力域。

## 二、完整的分层目录

下面是一版适合你当前 NUC + 家庭设备 + 云端 ECS + Agent 工具链的结构。

<box border radius="lg" padding={3} gap={1}>
  <text color="secondary" size="xs" weight="medium">INFRA REGISTRY</text>
  <text preserveWhitespace size="sm" color="default">{`1. Network Virtualization
   1.1 设备虚拟网互联
       WireGuard / Tailscale
   1.2 子网路由与服务发现
       Routing / DNS / MagicDNS
   1.3 网关与服务暴露
       Reverse Proxy / Ingress
   1.4 网络隔离与访问控制
       Firewall / ACL / Tenant Network

2. Storage Virtualization
   2.1 持久化存储
       Volume / Docker Bind Mount
   2.2 跨设备共享存储
       NFS / SMB / Object Storage
   2.3 数据备份与恢复
       Snapshot / Backup / Restore
   2.4 数据同步与迁移
       Replication / Sync

3. Compute Virtualization
   3.1 容器化运行环境
       Docker / Compose
   3.2 虚拟机与沙盒
       VM / Container Sandbox
   3.3 远程计算与任务执行
       Remote Worker / Job Queue
   3.4 计算资源管理
       CPU / RAM / GPU / Quota

4. AI Infrastructure
   4.1 模型接入与协议兼容层
       cc-switch / Provider Adapter
   4.2 Agent Runtime
       Agent Loop / Tool Calling
   4.3 Agent 执行隔离
       Sandbox / Permission
   4.4 Agent 远程控制
       SSH / Remote Execution / TUI
   4.5 Agent 服务托管
       OpenClaw / Claude Code / G-Loop
   4.6 记忆与上下文服务
       Raven / Retrieval / World State
   4.7 模型用量与成本管理
       Token Usage / Billing / Routing

5. Control & Operations
   5.1 身份、密钥与权限
       Auth / SSH Key / Secrets
   5.2 服务部署与配置管理
       Compose / Config / GitOps
   5.3 监控、日志与告警
       Metrics / Logs / Alerts
   5.4 服务入口与控制台
       Dashboard / Web Terminal
   5.5 自动化维护
       Scheduled Jobs / Updates
   5.6 灾难恢复
       Recovery / Runbook`}</text>
</box>

我建议把你的个人 Infra 按照 **基础资源虚拟化 → 通用运行环境 → AI Infra → 统一控制与运维** 这条主线整理。

你现在的分类方向是对的，而且很适合形成一个长期维护的个人基础设施体系。但我建议做一个调整：

**不要按照具体软件或项目来划分顶层结构，而是按照提供的基础能力来划分。**

例如：

- WireGuard、Tailscale 属于网络虚拟化的实现方案。
- Docker、VM、Sandbox 属于计算资源的运行与隔离能力。
- cc-switch、Agent Loop 属于 AI Infra。
- Raven、OpenClaw、Claude Code 属于运行在 AI Infra 上的服务或应用。

这样以后更换技术实现时，不需要重新组织整个体系。

## 一、推荐的 Infra 能力树

<box border radius="xl" padding={3} gap={2}>
  <text color="secondary" weight="medium" size="xs">PERSONAL INFRA · CAPABILITY MAP</text>
  <box background="surface-secondary" radius="lg" padding={3} align="center" gap={1}>
    <icon name="network" size="lg"/>
    **Personal Infrastructure**
    <text color="secondary" size="xs">个人可控的分布式计算与 AI 工作环境</text>
  </box>
  <grid columns={2} gap={2}>
    {#each [{n:"01",name:"网络虚拟化",en:"Network",desc:"连通、路由、访问控制",ic:"network"},{n:"02",name:"存储虚拟化",en:"Storage",desc:"持久化、共享、备份",ic:"database"},{n:"03",name:"计算虚拟化",en:"Compute",desc:"部署、运行、隔离、调度",ic:"server"},{n:"04",name:"AI Infra",en:"Intelligence",desc:"模型、Agent、工具执行",ic:"brain-circuit"},{n:"05",name:"控制与运维",en:"Control Plane",desc:"身份、配置、监控、自动化",ic:"sliders-horizontal"}] as item}
      <grid-item>
        <box border radius="lg" padding={3} gap={1}>
          <row align="center" justify="between">
            <icon name={item.ic} color="secondary"/>
            <text color="tertiary" size="2xs">{item.n}</text>
          </row>
          **{item.name}**
          <text size="xs" color="secondary">{item.en}</text>
          <text size="xs">{item.desc}</text>
        </box>
      </grid-item>
    {/each}
  </grid>
</box>

注意：这里我把 **AI Infra 从计算虚拟化中独立出来**。原因是 AI Infra 不仅消耗算力，还涉及模型 API、协议兼容、Agent 状态、工具调用与远程操作，是一个横跨网络、存储和计算的上层能力域。

## 二、完整的分层目录

下面是一版适合你当前 NUC + 家庭设备 + 云端 ECS + Agent 工具链的结构。

<box border radius="lg" padding={3} gap={1}>
  <text color="secondary" size="xs" weight="medium">INFRA REGISTRY</text>
  <text preserveWhitespace size="sm" color="default">{`1. Network Virtualization
   1.1 设备虚拟网互联
       WireGuard / Tailscale
   1.2 子网路由与服务发现
       Routing / DNS / MagicDNS
   1.3 网关与服务暴露
       Reverse Proxy / Ingress
   1.4 网络隔离与访问控制
       Firewall / ACL / Tenant Network

2. Storage Virtualization
   2.1 持久化存储
       Volume / Docker Bind Mount
   2.2 跨设备共享存储
       NFS / SMB / Object Storage
   2.3 数据备份与恢复
       Snapshot / Backup / Restore
   2.4 数据同步与迁移
       Replication / Sync

3. Compute Virtualization
   3.1 容器化运行环境
       Docker / Compose
   3.2 虚拟机与沙盒
       VM / Container Sandbox
   3.3 远程计算与任务执行
       Remote Worker / Job Queue
   3.4 计算资源管理
       CPU / RAM / GPU / Quota

4. AI Infrastructure
   4.1 模型接入与协议兼容层
       cc-switch / Provider Adapter
   4.2 Agent Runtime
       Agent Loop / Tool Calling
   4.3 Agent 执行隔离
       Sandbox / Permission
   4.4 Agent 远程控制
       SSH / Remote Execution / TUI
   4.5 Agent 服务托管
       OpenClaw / Claude Code / G-Loop
   4.6 记忆与上下文服务
       Raven / Retrieval / World State
   4.7 模型用量与成本管理
       Token Usage / Billing / Routing

5. Control & Operations
   5.1 身份、密钥与权限
       Auth / SSH Key / Secrets
   5.2 服务部署与配置管理
       Compose / Config / GitOps
   5.3 监控、日志与告警
       Metrics / Logs / Alerts
   5.4 服务入口与控制台
       Dashboard / Web Terminal
   5.5 自动化维护
       Scheduled Jobs / Updates
   5.6 灾难恢复
       Recovery / Runbook`}</text>
</box>

## 三、我建议特别明确三个边界

### 1. 计算虚拟化与 AI Infra 分开

计算虚拟化负责回答：

> 我能在哪里运行程序？如何分配资源、隔离执行、远程调度？

AI Infra 负责回答：

> 我如何调用模型、运行 Agent、提供工具并管理 Agent 的行为？

例如 Agent Sandbox 的隔离机制由 Compute 提供，但 Agent 的权限策略由 AI Infra 管理。两者可以有依赖关系，不需要合并成一个项目。

### 2. Agent 远程控制拆成两个方向

你原来的 `3.1.3 Agent 远程控制` 实际有两种不同含义。

| 能力 | 说明 |
|---|---|
| Agent 控制远程设备 | Agent 通过 SSH、文件系统、受控命令等工具操作其他设备 |
| 人远程控制 Agent | 你从手机、MacBook、Web Terminal 访问部署在 NUC/ECS 上的 Agent |

前者属于 AI Infra 的 Tool Execution，后者更接近 Control Plane 的统一入口。

它们可以共享基础设施，但最好分别登记能力。

### 3. 能力和项目分离

建议建立两个视图。

**能力树（Capability Registry）**：回答个人 Infra 应该拥有哪些能力，保持长期稳定。

**项目注册表（Project Registry）**：记录当前使用哪些软件实现这些能力，以及完成情况。

例如：

| 能力 | 项目或实现 | 状态 |
|---|---|---|
| 设备虚拟网互联 | WireGuard / Tailscale | 已有基础 |
| 容器运行环境 | Docker Compose | 已有基础 |
| 模型协议兼容 | cc-switch / Adapter | 持续完善 |
| Agent Runtime | G-Loop | 开发中 |
| Agent 数据与检索 | Raven | 开发中 |
| Agent 远程终端 | Web Terminal | 规划中 |
| 备份与恢复 | 待选型 | 待建设 |

这些状态只是依据你此前讨论的大致进度归类，不代表已通过验收。

## 四、建设顺序：先让 Infra 真正发挥作用

我不建议把这五大块平均投入精力。你的 Infra 是为了给日常工作和独立创作提速，而不是为了建设一个完整的私人云平台。

因此优先级可以是：

<box gap={3}>
  {#each [{name:"P0 · 可持续运行",desc:"完成设备互联、Docker 部署、持久化、基础备份、密钥保护。",value:100},{name:"P1 · AI 工作能力",desc:"完善模型接入、Agent Loop、受控工具执行、远程终端。",value:75},{name:"P2 · 统一管理",desc:"增加监控、用量汇总、配置管理、恢复流程。",value:45},{name:"P3 · 高级资源管理",desc:"按需研究 GPU 调度、多租户网络、分布式存储等。",value:20}] as p}
    <box gap={1}>
      <row align="center" justify="between">
        **{p.name}**
        <text color="secondary" size="xs">{p.value===100?"首先保障":"逐步投入"}</text>
      </row>
      <box background="surface-tertiary" height="5px" radius="full" clip>
        <box background={p.value===100?"success-solid":"#7B8798"} height="100%" width={`${p.value}%`} radius="full"/>
      </box>
      <text color="secondary" size="sm">{p.desc}</text>
    </box>
  {/each}
  <caption>横条表示建议的投入优先级，不表示当前完成度。</caption>
</box>

## 五、进一步演化成个人 Infra 的管理体系

你还可以为每个能力节点统一记录以下字段：

```yaml
id: ai.agent-runtime
name: Agent Runtime
domain: ai-infrastructure

status: working
priority: P1

implementations:
  - g-loop

dependencies:
  - compute.container
  - network.overlay
  - ai.model-gateway

acceptance:
  - 多模型可切换
  - 工具调用可控
  - 运行状态持久化
  - Agent 异常可恢复
```

这样每个能力节点都可以关联你的专题研究、实现项目和验收标准，不必给每个技术问题创建一个新的长期项目。

**最终我建议固定五大 Domain：Network、Storage、Compute、AI、Operations。** 它们是长期能力分类，而不是五个必须同时开发的项目。

你的个人 Infra 更应该像一套小型、可持续演化的基础设施产品：底层资源稳定，上层 Agent 灵活迭代，最终让游戏、音乐和创作管线直接消费这些能力，而不需要各自重复建设。

## 三、我建议特别明确三个边界

### 1. 计算虚拟化与 AI Infra 分开

计算虚拟化负责回答：

> 我能在哪里运行程序？如何分配资源、隔离执行、远程调度？

AI Infra 负责回答：

> 我如何调用模型、运行 Agent、提供工具并管理 Agent 的行为？

例如 Agent Sandbox 的隔离机制由 Compute 提供，但 Agent 的权限策略由 AI Infra 管理。两者可以有依赖关系，不需要合并成一个项目。

### 2. Agent 远程控制拆成两个方向

你原来的 `3.1.3 Agent 远程控制` 实际有两种不同含义。

| 能力 | 说明 |
|---|---|
| Agent 控制远程设备 | Agent 通过 SSH、文件系统、受控命令等工具操作其他设备 |
| 人远程控制 Agent | 你从手机、MacBook、Web Terminal 访问部署在 NUC/ECS 上的 Agent |

前者属于 AI Infra 的 Tool Execution，后者更接近 Control Plane 的统一入口。

它们可以共享基础设施，但最好分别登记能力。

### 3. 能力和项目分离

建议建立两个视图。

**能力树（Capability Registry）**：回答个人 Infra 应该拥有哪些能力，保持长期稳定。

**项目注册表（Project Registry）**：记录当前使用哪些软件实现这些能力，以及完成情况。

例如：

| 能力 | 项目或实现 | 状态 |
|---|---|---|
| 设备虚拟网互联 | WireGuard / Tailscale | 已有基础 |
| 容器运行环境 | Docker Compose | 已有基础 |
| 模型协议兼容 | cc-switch / Adapter | 持续完善 |
| Agent Runtime | G-Loop | 开发中 |
| Agent 数据与检索 | Raven | 开发中 |
| Agent 远程终端 | Web Terminal | 规划中 |
| 备份与恢复 | 待选型 | 待建设 |

这些状态只是依据你此前讨论的大致进度归类，不代表已通过验收。

## 四、建设顺序：先让 Infra 真正发挥作用

我不建议把这五大块平均投入精力。你的 Infra 是为了给日常工作和独立创作提速，而不是为了建设一个完整的私人云平台。

因此优先级可以是：

<box gap={3}>
  {#each [{name:"P0 · 可持续运行",desc:"完成设备互联、Docker 部署、持久化、基础备份、密钥保护。",value:100},{name:"P1 · AI 工作能力",desc:"完善模型接入、Agent Loop、受控工具执行、远程终端。",value:75},{name:"P2 · 统一管理",desc:"增加监控、用量汇总、配置管理、恢复流程。",value:45},{name:"P3 · 高级资源管理",desc:"按需研究 GPU 调度、多租户网络、分布式存储等。",value:20}] as p}
    <box gap={1}>
      <row align="center" justify="between">
        **{p.name}**
        <text color="secondary" size="xs">{p.value===100?"首先保障":"逐步投入"}</text>
      </row>
      <box background="surface-tertiary" height="5px" radius="full" clip>
        <box background={p.value===100?"success-solid":"#7B8798"} height="100%" width={`${p.value}%`} radius="full"/>
      </box>
      <text color="secondary" size="sm">{p.desc}</text>
    </box>
  {/each}
  <caption>横条表示建议的投入优先级，不表示当前完成度。</caption>
</box>

## 五、进一步演化成个人 Infra 的管理体系

你还可以为每个能力节点统一记录以下字段：

```yaml
id: ai.agent-runtime
name: Agent Runtime
domain: ai-infrastructure

status: working
priority: P1

implementations:
  - g-loop

dependencies:
  - compute.container
  - network.overlay
  - ai.model-gateway

acceptance:
  - 多模型可切换
  - 工具调用可控
  - 运行状态持久化
  - Agent 异常可恢复
```

这样每个能力节点都可以关联你的专题研究、实现项目和验收标准，不必给每个技术问题创建一个新的长期项目。

**最终我建议固定五大 Domain：Network、Storage、Compute、AI、Operations。** 它们是长期能力分类，而不是五个必须同时开发的项目。

你的个人 Infra 更应该像一套小型、可持续演化的基础设施产品：底层资源稳定，上层 Agent 灵活迭代，最终让游戏、音乐和创作管线直接消费这些能力，而不需要各自重复建设。

## 🧑 User

一般做infra和云计算的是怎么规划这个大方向的，我在大的模块切分上还是比较专业化，具体的技术选项和产品 根据需求调整。后续如果owner比较正经的平台，可以按需升级

我会参考主流云平台和平台工程的能力划分，把“长期稳定的模块边界”和“可替换的技术实现”分开，再整理一版适合个人 Infra、也能向正式平台演进的结构。

<details>
<summary>思考过程</summary>

已搜索 8 个网站

</details>

你现在想做的其实已经接近专业的 **Infrastructure Architecture（基础设施架构规划）** 和 **Platform Engineering（平台工程）** 了。

但你的目标不是立即建设一套企业级平台，而是：

**用专业的能力域划分建立长期稳定的架构，具体技术栈保持轻量，未来根据规模、可靠性和多租户需求逐步升级。**

这是合理的路线。专业基础设施规划通常也会区分：能力架构、技术架构、部署架构和运营治理，而不是直接把 Docker、WireGuard、Kubernetes 等产品组织成一棵树。

## 一、专业云计算通常怎么切分？

可以参考三套不同层次的行业框架。

| 框架 | 解决的问题 | 适合你借鉴的内容 |
|---|---|---|
| IaaS 资源模型 | 提供哪些基础资源 | Compute / Network / Storage |
| Cloud Native / Platform Engineering | 如何提供可复用的运行平台 | Runtime / Orchestration / Delivery / Observability |
| Well-Architected Framework | 如何保证架构质量 | Security / Reliability / Operations / Cost |

AWS、Google Cloud、Azure 的 Well-Architected 体系主要强调可靠性、安全、运维、性能、成本等质量维度，而不是将这些维度全部定义为资源模块。<Cite refs={["turn938029search0","turn938029search2","turn938029search12"]}/>

CNCF 的云原生体系则更关注底层资源、运行时、编排、平台治理和开发者体验的分层。<Cite refs={["turn938029search7","turn938029search13"]}/>

因此，我推荐你的 Infra 采用 **资源域 + 平台服务域 + 横向治理能力** 的设计。

## 二、建议的专业能力架构

<box border radius="xl" padding={3} gap={2}>
  <text color="secondary" weight="medium" size="xs">PERSONAL CLOUD · LOGICAL ARCHITECTURE</text>
  <box background="surface-secondary" radius="lg" padding={3} align="center" gap={1}>
    **Workloads / Applications**
    <text color="secondary" size="xs">Game Dev · Jupiter.FM · OpenClaw · Raven · G-Loop</text>
  </box>
  <box background="rgba(47,120,180,0.09)" border={{size:1,color:"rgba(47,120,180,0.25)"}} radius="lg" padding={3} gap={2}>
    <row align="center" justify="between">
      **Platform Services**
      <text color="secondary" size="2xs">PaaS</text>
    </row>
    <grid columns={3} gap={2}>
      {#each ["AI Platform","Runtime & Orchestration","Developer Platform"] as item}
        <grid-item>
          <box background="surface" radius="md" padding={2} align="center" justify="center" minHeight="60px">
            <text size="xs" textAlign="center" weight="medium">{item}</text>
          </box>
        </grid-item>
      {/each}
    </grid>
  </box>
  <box background="rgba(40,150,105,0.08)" border={{size:1,color:"rgba(40,150,105,0.25)"}} radius="lg" padding={3} gap={2}>
    <row align="center" justify="between">
      **Infrastructure Resources**
      <text color="secondary" size="2xs">IaaS</text>
    </row>
    <grid columns={3} gap={2}>
      {#each [{n:"Network",ic:"network"},{n:"Storage",ic:"database"},{n:"Compute",ic:"cpu"}] as item}
        <grid-item>
          <box background="surface" radius="md" padding={2} gap={1} align="center">
            <icon name={item.ic} color="secondary" size="lg"/>
            <text weight="medium" size="xs">{item.n}</text>
          </box>
        </grid-item>
      {/each}
    </grid>
  </box>
  <box background="surface-secondary" radius="lg" padding={3} align="center" gap={1}>
    **Physical / Cloud Resources**
    <text color="secondary" size="xs">NUC · PC / GPU · MacBook · ECS · Router</text>
  </box>
  <divider color="subtle"/>
  <row align="center" gap={2} justify="center" wrap="wrap">
    <icon name="shield-check" color="secondary"/>
    <text size="xs" weight="medium">Security & Identity</text>
    <icon name="activity" color="secondary"/>
    <text size="xs" weight="medium">Observability & Operations</text>
    <icon name="settings-2" color="secondary"/>
    <text size="xs" weight="medium">Control Plane</text>
  </row>
  <caption>横向治理能力贯穿资源层与平台层，不限定为某一个部署层级。</caption>
</box>

这个结构的重要特点是：**Network、Storage、Compute 是基础资源域，而 AI 并不是第四种基础资源。**

AI 是建立在基础资源之上的平台能力。今天可以是外部模型 API + 简单的 Agent Runtime，未来可以升级成自托管推理集群、模型网关、Agent 编排平台，而不改变整个架构分类。

## 三、我建议最终固定 8 个顶层能力域

这是我认为适合你的专业化版本。

| Domain | 职责 | 子能力示例 |
|---|---|---|
| 1. Networking | 网络连接与流量管理 | Overlay Network、Routing、DNS、Ingress、Network Policy |
| 2. Storage | 数据持久化与存储访问 | Block、File、Object、Backup、Replication |
| 3. Compute | 计算资源与执行环境 | VM、Container、Sandbox、Scheduling、GPU |
| 4. Platform Runtime | 工作负载运行与交付 | Deployment、Orchestration、Service Lifecycle、Jobs |
| 5. AI Platform | 模型与 Agent 的通用平台 | Model Gateway、Agent Runtime、Tool Execution、Context Services |
| 6. Identity & Security | 身份、认证、授权、安全 | IAM、Secrets、RBAC、Policy、Audit |
| 7. Observability & Operations | 可观测性与运行保障 | Metrics、Logging、Tracing、Alerting、Recovery |
| 8. Control Plane | 资源管理与统一操作 | Inventory、Provisioning、API、Dashboard、Automation |

这里有两个值得注意的设计决定。

**第一，Platform Runtime 从 Compute 中独立。** Compute 管资源，Runtime 管工作负载生命周期。例如 Docker 容器本身的资源隔离归 Compute，服务部署、任务调度和持续运行归 Runtime。对个人使用而言，两者完全可以由 Docker Compose 实现，无须物理拆分。

**第二，Security 和 Observability 独立成治理域。** 在小型环境中它们可能只是 SSH Key、基础 Firewall、日志文件和定时备份；在正式平台中则可能发展为 IAM、Secrets Manager、集中审计、监控告警和灾难恢复体系。

## 四、按这个结构梳理你的具体需求

<box border radius="lg" padding={3}>
  <text preserveWhitespace size="sm">{`Personal Infrastructure
│
├── 1. Networking
│   ├── 1.1 Overlay Networking
│   │   └── 跨设备虚拟网络互联
│   ├── 1.2 Routing & DNS
│   ├── 1.3 Ingress & Service Exposure
│   └── 1.4 Network Segmentation
│
├── 2. Storage
│   ├── 2.1 Persistent Storage
│   ├── 2.2 Shared File Storage
│   ├── 2.3 Object Storage
│   └── 2.4 Backup & Replication
│
├── 3. Compute
│   ├── 3.1 Container & VM
│   ├── 3.2 Execution Sandbox
│   ├── 3.3 Remote Compute
│   └── 3.4 GPU & Resource Management
│
├── 4. Platform Runtime
│   ├── 4.1 Deployment & Configuration
│   ├── 4.2 Workload Orchestration
│   ├── 4.3 Background Jobs
│   └── 4.4 Service Lifecycle
│
├── 5. AI Platform
│   ├── 5.1 Model Gateway
│   │   ├── Provider & Protocol Adapter
│   │   └── Model Routing
│   ├── 5.2 Agent Runtime
│   │   ├── Agent Loop
│   │   └── Tool Registry
│   ├── 5.3 Agent Tool Execution
│   │   ├── Sandbox Integration
│   │   └── Remote Execution
│   ├── 5.4 Context & Memory
│   └── 5.5 Usage & Cost Tracking
│
├── 6. Identity & Security
│   ├── 6.1 Identity & Authentication
│   ├── 6.2 Access Control
│   ├── 6.3 Secrets Management
│   └── 6.4 Audit & Security Policy
│
├── 7. Observability & Operations
│   ├── 7.1 Metrics & Logging
│   ├── 7.2 Tracing & Diagnostics
│   ├── 7.3 Alerting
│   └── 7.4 Backup Recovery Operations
│
└── 8. Control Plane
    ├── 8.1 Resource Inventory
    ├── 8.2 Provisioning & Automation
    ├── 8.3 Unified Management API
    └── 8.4 Console & Remote Access`}</text>
</box>

这是逻辑上的能力归属，不要求每个叶节点对应独立软件。跨域能力允许存在依赖，例如备份的数据管理属于 Storage，而恢复演练和应急流程属于 Operations。

## 五、未来正式平台化，如何做到平滑升级？

不要以“换用 Kubernetes”作为平台升级的标志。专业平台更重要的是能力契约和运维要求是否发生变化。

下面是更实用的演进方式：

| 能力域 | 个人阶段 | 正式平台阶段 |
|---|---|---|
| Networking | WireGuard / Tailscale | 集中网络策略、租户隔离、SDN |
| Storage | 本地磁盘、NFS、备份 | 分布式存储、对象存储、复制 |
| Compute | Docker、单机 Worker | 集群计算、调度、资源配额 |
| Runtime | Docker Compose | Kubernetes / Nomad / GitOps |
| AI | cc-switch、G-Loop | 模型网关、Agent 托管、推理服务 |
| Security | SSH Key、密钥文件 | IAM、RBAC、Secret Rotation |
| Operations | 基础日志、监控 | SLO、Tracing、告警、审计 |
| Control Plane | 配置文件、简单管理页面 | 统一 API、自助服务、资源编排 |

这里不一定存在单向迁移。例如即使未来运行正式业务，只要节点规模很小、可靠性要求适中，Compose 仍可能足够；需要多租户自助部署和声明式调度时，Kubernetes 才有明显优势。

## 六、规划方法上，再引入 Capability / Implementation / Maturity 三个维度

专业化的管理不只是有一棵技术目录树，还需要把能力和当前实现分开。

<box border radius="lg" padding={3} gap={3}>
  <box gap={1}>
    <text color="secondary" weight="medium" size="xs">CAPABILITY</text>
    **1.1 Overlay Networking**
    <text color="secondary" size="sm">提供跨设备的安全三层网络互联能力，不绑定具体软件。</text>
  </box>
  <divider color="subtle"/>
  <box gap={1}>
    <text color="secondary" weight="medium" size="xs">IMPLEMENTATION</text>
    **WireGuard / Tailscale**
    <text color="secondary" size="sm">当前使用的技术方案，可以替换或组合。</text>
  </box>
  <divider color="subtle"/>
  <box gap={2}>
    <text color="secondary" weight="medium" size="xs">MATURITY TARGET</text>
    {@body const stages = [{name:"L0 — Experimental",detail:"手工验证连通性"},{name:"L1 — Personal",detail:"可持续使用、重启恢复"},{name:"L2 — Managed",detail:"配置受控、监控与备份"},{name:"L3 — Platform",detail:"API 化、自助服务、权限管理"},{name:"L4 — Production",detail:"高可用、SLO、审计与规模化运营"}]}
    <box gap={2}>
      {#each stages as s,i}
        <row align="center" gap={2}>
          <box background={i===1?"rgba(40,150,105,0.14)":"surface-secondary"} radius="md" padding={2}>
            <icon name={i===1?"check-circle-2":"circle"} color={i===1?"success":"tertiary"}/>
          </box>
          <box flex="1" gap={0}>
            <text size="sm" weight="medium">{s.name}</text>
            <text color="secondary" size="xs">{s.detail}</text>
          </box>
        </row>
      {/each}
    </box>
    <caption>自定义成熟度模型，用于规划和验收，并非行业统一标准。L1 是个人环境的合理初期目标。</caption>
  </box>
</box>

你可以让不同能力长期停留在不同成熟度。例如：

- Overlay Networking 达到 L2。
- AI Agent Runtime 达到 L1。
- Storage Backup 达到 L2。
- GPU Scheduling 维持 L0，甚至暂时不建设。

这比统一要求所有 Infra 达到“企业级”更符合个人工程环境的成本结构。

## 七、最后一个架构建议：把 AI Platform 保留下来，但不要让它吞掉通用 Infra

例如：

- `Agent Loop` 属于 AI Platform。
- `Sandbox` 的资源隔离属于 Compute。
- `Remote SSH` 的连接基础属于 Networking / Security。
- `Agent Remote Execution` 是 AI Platform 调用这些通用能力的接口。
- `Web Terminal` 是 Control Plane 的交互入口之一。

这样未来不只有 AI 可以使用沙盒、远程计算和文件存储，游戏构建任务、自动化脚本、素材处理管线也可以使用同一套基础设施。

这正符合平台工程的一条核心思路：**通用能力建设一次，上层工作负载按标准接口消费。** CNCF 对内部开发者平台的讨论也强调共享能力、自助服务和标准化工作流程。<Cite refs={["turn938029search11","turn938029search13"]}/>

---

我的建议是：**以这 8 个 Domain 作为长期稳定的能力目录，但不要立即建设 8 个独立系统。**

你现在管理的是一个个人混合云环境（Personal Hybrid Cloud）。现阶段只需要确保基本资源可用、AI 工作环境顺畅、数据可恢复；未来如果转为正式对外提供服务的平台，再针对多租户、安全边界、SLO、资源调度和控制面进行专项升级。

还有一个值得长期坚持的原则：

**Domain 是能力边界，Project 是实现手段，Maturity 是建设深度，Workload 是最终消费者。**

只要这四个概念不混在一起，你的 Infra 目录就可以相当长时间保持稳定，而不会因为从 WireGuard 换到 Tailscale，或者从 Docker Compose 升级到 Kubernetes，就需要推翻原来的规划。

## 🧑 User

我现在使用Tailscale把核心的几个节点接在一起了，我现在准备拿Tailscale做应急维护工具。用WireGuard搭Overlay Network，然后做一个基于web的配置面并在web配置部署的设备上做健康检查

这个方案可以把 Tailscale 和自建 WireGuard 明确分成两套职责。我先核对一下 WireGuard 的配置管理和健康检测机制，再按控制面、数据面、节点 Agent 的边界整理架构。

这个方案我很赞成。你实际上已经把 **网络基础设施的管理通道（Management Plane）与业务网络（Data Plane）分离** 了。

而且它非常适合你现在的个人 Infra：只有少量核心节点，不需要立刻引入 Kubernetes、SDN 或复杂的网络控制器，但可以用专业的网络架构方法设计，未来逐渐扩展。

我建议把这个专题正式定义为：

**Network Infrastructure / Overlay Network & Management**

它包含三部分：

1. **Tailscale — Out-of-Band Management（带外管理通道）**：用于应急 SSH、故障恢复和管理自建网络。严格来说，这仍是共享物理网络的逻辑独立管理通道，并非真正的物理带外网络。
2. **WireGuard — Production Overlay Network**：用于 NUC、ECS、工作站等设备之间的日常服务通信。
3. **Network Controller — 自建控制面**：通过 Web 管理节点、网络、Peer、路由和配置下发，采集节点状态并进行健康检查。

## 一、目标架构

<box border radius="xl" padding={3} gap={2}>
  <box background="surface-secondary" padding={3} radius="lg" align="center" gap={1}>
    <icon name="monitor-cog" color="secondary" size="lg"/>
    **Web Management Console**
    <text color="secondary" size="xs">设备管理 · Overlay 配置 · 状态与诊断</text>
  </box>
  <box align="center" gap={1}>
    <icon name="arrow-down-up" color="tertiary"/>
    <box border radius="lg" padding={3} width="100%" gap={1} align="center">
      **Network Control Plane**
      <text color="secondary" size="xs">API · Device Registry · Desired State · Reconciliation</text>
    </box>
  </box>
  <row align="center" justify="center" gap={2}>
    <icon name="arrow-down-up" color="tertiary"/>
    <text color="secondary" size="xs">认证的节点 Agent 通道</text>
  </row>
  <grid columns={3} gap={2}>
    {#each [{name:"NUC",type:"Home Node"},{name:"ECS",type:"Cloud Node"},{name:"PC / Mac",type:"Client Node"}] as node}
      <grid-item>
        <box border radius="lg" padding={2} align="center" gap={2}>
          <icon name="server" color="secondary"/>
          <text weight="medium" size="sm">{node.name}</text>
          <text color="secondary" size="2xs">{node.type}</text>
          <divider color="subtle"/>
          <text size="xs">Node Agent</text>
          <text color="secondary" size="2xs">WireGuard</text>
          <text color="secondary" size="2xs">Health Probe</text>
        </box>
      </grid-item>
    {/each}
  </grid>
  <box background="rgba(40,150,105,0.09)" radius="md" padding={2} align="center" gap={1}>
    <row align="center" gap={2}>
      <icon name="network" color="success"/>
      **WireGuard Overlay**
    </row>
    <text color="secondary" size="xs">日常业务流量 · 内部服务访问</text>
  </box>
  <box border={{size:1,color:"rgba(180,120,40,0.45)"}} radius="md" padding={2} align="center" gap={1}>
    <row align="center" gap={2}>
      <icon name="shield-check" color="secondary"/>
      **Tailscale Emergency Access**
    </row>
    <text color="secondary" size="xs">独立保留的故障维护通道，不受自建 Controller 管理</text>
  </box>
  <caption>逻辑架构示意：Tailscale 与自建 WireGuard 使用不同的接口和地址空间。</caption>
</box>

关键是：**即使你的 Network Controller、WireGuard Overlay 完全故障，也不能妨碍你通过 Tailscale 登录核心设备进行修复。**

这需要从路由、Firewall 和配置管理三个方面保证隔离，而不是仅仅安装两套 VPN。

<details>
<summary>思考过程</summary>

已搜索 4 个网站

</details>

这个方案我很赞成。你实际上已经把 **网络基础设施的管理通道（Management Plane）与业务网络（Data Plane）分离** 了。

而且它非常适合你现在的个人 Infra：只有少量核心节点，不需要立刻引入 Kubernetes、SDN 或复杂的网络控制器，但可以用专业的网络架构方法设计，未来逐渐扩展。

我建议把这个专题正式定义为：

**Network Infrastructure / Overlay Network & Management**

它包含三部分：

1. **Tailscale — Out-of-Band Management（带外管理通道）**：用于应急 SSH、故障恢复和管理自建网络。严格来说，这仍是共享物理网络的逻辑独立管理通道，并非真正的物理带外网络。
2. **WireGuard — Production Overlay Network**：用于 NUC、ECS、工作站等设备之间的日常服务通信。
3. **Network Controller — 自建控制面**：通过 Web 管理节点、网络、Peer、路由和配置下发，采集节点状态并进行健康检查。

## 一、目标架构

<box border radius="xl" padding={3} gap={2}>
  <box background="surface-secondary" padding={3} radius="lg" align="center" gap={1}>
    <icon name="monitor-cog" color="secondary" size="lg"/>
    **Web Management Console**
    <text color="secondary" size="xs">设备管理 · Overlay 配置 · 状态与诊断</text>
  </box>
  <box align="center" gap={1}>
    <icon name="arrow-down-up" color="tertiary"/>
    <box border radius="lg" padding={3} width="100%" gap={1} align="center">
      **Network Control Plane**
      <text color="secondary" size="xs">API · Device Registry · Desired State · Reconciliation</text>
    </box>
  </box>
  <row align="center" justify="center" gap={2}>
    <icon name="arrow-down-up" color="tertiary"/>
    <text color="secondary" size="xs">认证的节点 Agent 通道</text>
  </row>
  <grid columns={3} gap={2}>
    {#each [{name:"NUC",type:"Home Node"},{name:"ECS",type:"Cloud Node"},{name:"PC / Mac",type:"Client Node"}] as node}
      <grid-item>
        <box border radius="lg" padding={2} align="center" gap={2}>
          <icon name="server" color="secondary"/>
          <text weight="medium" size="sm">{node.name}</text>
          <text color="secondary" size="2xs">{node.type}</text>
          <divider color="subtle"/>
          <text size="xs">Node Agent</text>
          <text color="secondary" size="2xs">WireGuard</text>
          <text color="secondary" size="2xs">Health Probe</text>
        </box>
      </grid-item>
    {/each}
  </grid>
  <box background="rgba(40,150,105,0.09)" radius="md" padding={2} align="center" gap={1}>
    <row align="center" gap={2}>
      <icon name="network" color="success"/>
      **WireGuard Overlay**
    </row>
    <text color="secondary" size="xs">日常业务流量 · 内部服务访问</text>
  </box>
  <box border={{size:1,color:"rgba(180,120,40,0.45)"}} radius="md" padding={2} align="center" gap={1}>
    <row align="center" gap={2}>
      <icon name="shield-check" color="secondary"/>
      **Tailscale Emergency Access**
    </row>
    <text color="secondary" size="xs">独立保留的故障维护通道，不受自建 Controller 管理</text>
  </box>
  <caption>逻辑架构示意：Tailscale 与自建 WireGuard 使用不同的接口和地址空间。</caption>
</box>

关键是：**即使你的 Network Controller、WireGuard Overlay 完全故障，也不能妨碍你通过 Tailscale 登录核心设备进行修复。**

这需要从路由、Firewall 和配置管理三个方面保证隔离，而不是仅仅安装两套 VPN。

## 二、各模块具体应该承担什么职责

| 模块 | 职责 | 初期实现 |
|---|---|---|
| Web Console | 配置设备、查看拓扑和状态 | Next.js |
| Controller API | 管理设备、IP、Peer、网络配置 | Next.js API / 独立服务 |
| State Store | 保存期望配置、节点状态与历史 | SQLite |
| Node Agent | 应用配置、采集 WireGuard 状态、执行诊断 | 轻量常驻服务 |
| WireGuard | 加密隧道及网络数据传输 | 系统原生 WireGuard |
| Health Service | 节点、隧道与服务连通性检测 | Agent + Controller |
| Recovery Channel | 自建网络失效后的应急访问 | Tailscale |

我建议 **Controller 管理期望状态，Node Agent 管理本机实际状态**。这也是很多云原生控制器采用的 Reconciliation（状态协调）思路。

例如 Web 上修改一个节点的配置：

<box border radius="lg" padding={3} gap={2}>
  <list marker="number" connector="solid" gap={2}>
    <list-item>Web 修改网络拓扑，生成新的 Desired State（期望状态）</list-item>
    <list-item>Controller 校验 IP 地址、Peer、路由是否冲突，并创建配置版本</list-item>
    <list-item>Node Agent 接收或拉取属于自己的配置</list-item>
    <list-item>Agent 应用 WireGuard 配置，进行本地检查与连通性探测</list-item>
    <list-item>Agent 向 Controller 上报实际状态与配置版本</list-item>
    <list-item>失败时恢复上一份已知可用配置，并保留故障记录</list-item>
  </list>
</box>

这里特别建议不要让 Web 后端直接执行任意 SSH 命令修改所有机器。Agent 应当只暴露经过校验的结构化操作，并对关键网络变更设置自动回滚机制。

## 三、健康检查需要分成四层

WireGuard 有一个容易忽略的问题：**有 Peer、有配置，甚至最近有 Handshake，不代表业务一定可达。**

WireGuard 自带 `wg show`，能提供 Peer、最近握手、传输数据等信息，但不能独立证明完整的端到端业务健康。<Cite refs={["turn928154search2","turn928154search10"]}/>

我会这样设计：

| 检查层级 | 检查对象 | 方法 |
|---|---|---|
| L1 · Agent | 节点管理是否在线 | Heartbeat、Agent 状态 |
| L2 · Tunnel | WireGuard 是否正常 | Interface、Handshake、Rx/Tx |
| L3 · Network | Overlay 是否真正可达 | Overlay IP 的 ICMP 或 TCP 探测 |
| L4 · Service | 上层服务是否正常 | HTTP Health、TCP Connect |

在 Web 上可以看到这样的效果：

<box border radius="xl" padding={3} gap={3}>
  <row align="center" justify="between">
    **Overlay Network**
    <badge color="success">3 / 3 Nodes Online</badge>
  </row>
  <grid columns={3} gap={2}>
    {#each [{name:"NUC",ip:"10.77.0.1"},{name:"ECS-01",ip:"10.77.0.2"},{name:"PC",ip:"10.77.0.3"}] as n}
      <grid-item>
        <box background="surface-secondary" padding={2} radius="md" gap={1} align="center">
          <row gap={1} align="center">
            <icon name="circle-check" color="success" size="sm"/>
            <text weight="medium" size="xs">{n.name}</text>
          </row>
          <text color="secondary" size="2xs" tabularNums>{n.ip}</text>
        </box>
      </grid-item>
    {/each}
  </grid>
  <divider color="subtle"/>
  <text color="secondary" weight="medium" size="xs">PEER CONNECTIVITY</text>
  <table>
    <table-row><table-cell>NUC → ECS-01</table-cell><table-cell align="end"><text color="success" size="sm">Healthy</text></table-cell></table-row>
    <table-row><table-cell>NUC → PC</table-cell><table-cell align="end"><text color="success" size="sm">Healthy</text></table-cell></table-row>
    <table-row><table-cell>ECS-01 → PC</table-cell><table-cell align="end"><text color="success" size="sm">Healthy</text></table-cell></table-row>
  </table>
  <caption>示意 UI，节点及健康状态均为虚构数据。</caption>
</box>

健康检查最好是**节点之间主动探测，而不只是 Controller Ping 所有节点**。否则只能证明 Controller 到各节点可达，不能证明任意两个 Peer 能够互通。

## 四、我建议你首先选择简单的 Hub-and-Spoke 拓扑

你现在核心只有几台 ECS、NUC 和其他设备，没有必要第一期就做完整 Mesh 和 NAT 穿透协调。

<box gap={2}>
  <svg viewBox="0 0 340 198" width="100%" xmlns="http://www.w3.org/2000/svg">
    {#each [{x:70,y:38,label:"ECS-01"},{x:270,y:38,label:"ECS-02"},{x:70,y:160,label:"Home PC"},{x:270,y:160,label:"MacBook"}] as p}
      <line x1="170" y1="99" x2={p.x} y2={p.y} stroke="currentColor" strokeOpacity=".35" strokeWidth="1.8" strokeDasharray="5 4"/>
      <rect x={p.x-48} y={p.y-23} width="96" height="46" rx="9" fill="#8595a7" fillOpacity=".12" stroke="#8291a5" strokeOpacity=".65"/>
      <text x={p.x} y={p.y+4} fontSize="12" fill="currentColor" textAnchor="middle">{p.label}</text>
    {/each}
    <rect x="119" y="72" width="102" height="54" rx="10" fill="#277f6d" fillOpacity=".17" stroke="#27917d" strokeWidth="1.8"/>
    <text x="170" y="94" fontSize="13" fontWeight="600" fill="currentColor" textAnchor="middle">WG Gateway</text>
    <text x="170" y="111" fontSize="10" fill="currentColor" textAnchor="middle" opacity=".75">Hub</text>
  </svg>
  <caption>Hub-and-Spoke 示例。中心 Gateway 应选公网连通性稳定、能承担转发的节点。</caption>
</box>

但要注意：Hub-and-Spoke 的中心网关会成为可用性和性能瓶颈。如果你的 PC 和 NUC 经常需要传大文件或进行高吞吐计算，可以后续引入直连 Peer，升级为部分 Mesh。

另外，WireGuard 本身不会替你完成 Tailscale 那样的 Peer Discovery、NAT Traversal、Relay 等协调功能。Tailscale 的控制面确实负责这些工作。<Cite ref="turn928154search3"/>

因此第一期不要承诺任意网络环境中的设备都能自动直连。先支持具有稳定 Endpoint 的网关，再逐步扩展。

## 五、第一期 MVP 的范围

我建议把项目限制在下面六项：

- Web 创建、编辑、停用节点，并分配 Overlay IP。
- 节点本地生成私钥，Controller 只保存公钥及配置元数据。
- Controller 根据网络拓扑生成 Peer 配置。
- Node Agent 安全地拉取、应用、验证配置，失败自动回滚。
- 展示 Agent 在线状态、Tunnel 状态和节点间连通性。
- 保留 Tailscale 应急访问；在发布前验证路由不会互相覆盖，防火墙规则不会切断维护通道。

初期不做多租户、动态路由、自研 NAT Traversal、Relay、复杂 RBAC 和自动 Mesh 优化。

技术实现可以考虑官方 <Link url="https://github.com/WireGuard/wgctrl-go" title="wgctrl-go"/>；它支持控制多平台 WireGuard 设备，但不负责接口创建、IP 地址分配等操作，因此你的 Node Agent 仍需要补充这部分能力。<Cite ref="turn928154search8"/>

还有一个很实际的问题：**Controller 不能只依赖尚未建成的 WireGuard Overlay 来联系 Agent。** 初次部署可以通过 Tailscale 或明确的 Bootstrap 通道完成；稳定后再决定 Agent 是否通过业务 Overlay 通信。对手机尤其要区别处理，因为移动系统对并行 VPN 有限制，不适合直接套用 Linux 节点的方案。

---

从你的 Infra Registry 来看，这个项目可以清晰登记为：

```text
1. Networking
   1.1 Overlay Networking
       1.1.1 WireGuard Data Plane
       1.1.2 Network Control Plane
       1.1.3 Node Configuration Agent
       1.1.4 Connectivity Monitoring

   1.2 Management Network
       1.2.1 Tailscale Emergency Access
       1.2.2 Recovery & Rollback
```

我认为这里最值得做的，不是自己重新实现 Tailscale，而是**完成一次真正的声明式网络配置管理实践**：从 Web 定义目标网络，Controller 分发期望状态，节点独立应用配置，并将实际状态和健康情况反馈回来。

这个最小闭环做出来之后，其管理模型可以直接复用到将来的 Compute、Storage 和 AI Infra 中。<MemoryCite />

## 二、各模块具体应该承担什么职责

| 模块 | 职责 | 初期实现 |
|---|---|---|
| Web Console | 配置设备、查看拓扑和状态 | Next.js |
| Controller API | 管理设备、IP、Peer、网络配置 | Next.js API / 独立服务 |
| State Store | 保存期望配置、节点状态与历史 | SQLite |
| Node Agent | 应用配置、采集 WireGuard 状态、执行诊断 | 轻量常驻服务 |
| WireGuard | 加密隧道及网络数据传输 | 系统原生 WireGuard |
| Health Service | 节点、隧道与服务连通性检测 | Agent + Controller |
| Recovery Channel | 自建网络失效后的应急访问 | Tailscale |

我建议 **Controller 管理期望状态，Node Agent 管理本机实际状态**。这也是很多云原生控制器采用的 Reconciliation（状态协调）思路。

例如 Web 上修改一个节点的配置：

<box border radius="lg" padding={3} gap={2}>
  <list marker="number" connector="solid" gap={2}>
    <list-item>Web 修改网络拓扑，生成新的 Desired State（期望状态）</list-item>
    <list-item>Controller 校验 IP 地址、Peer、路由是否冲突，并创建配置版本</list-item>
    <list-item>Node Agent 接收或拉取属于自己的配置</list-item>
    <list-item>Agent 应用 WireGuard 配置，进行本地检查与连通性探测</list-item>
    <list-item>Agent 向 Controller 上报实际状态与配置版本</list-item>
    <list-item>失败时恢复上一份已知可用配置，并保留故障记录</list-item>
  </list>
</box>

这里特别建议不要让 Web 后端直接执行任意 SSH 命令修改所有机器。Agent 应当只暴露经过校验的结构化操作，并对关键网络变更设置自动回滚机制。

## 三、健康检查需要分成四层

WireGuard 有一个容易忽略的问题：**有 Peer、有配置，甚至最近有 Handshake，不代表业务一定可达。**

WireGuard 自带 `wg show`，能提供 Peer、最近握手、传输数据等信息，但不能独立证明完整的端到端业务健康。<Cite refs={["turn928154search2","turn928154search10"]}/>

我会这样设计：

| 检查层级 | 检查对象 | 方法 |
|---|---|---|
| L1 · Agent | 节点管理是否在线 | Heartbeat、Agent 状态 |
| L2 · Tunnel | WireGuard 是否正常 | Interface、Handshake、Rx/Tx |
| L3 · Network | Overlay 是否真正可达 | Overlay IP 的 ICMP 或 TCP 探测 |
| L4 · Service | 上层服务是否正常 | HTTP Health、TCP Connect |

在 Web 上可以看到这样的效果：

<box border radius="xl" padding={3} gap={3}>
  <row align="center" justify="between">
    **Overlay Network**
    <badge color="success">3 / 3 Nodes Online</badge>
  </row>
  <grid columns={3} gap={2}>
    {#each [{name:"NUC",ip:"10.77.0.1"},{name:"ECS-01",ip:"10.77.0.2"},{name:"PC",ip:"10.77.0.3"}] as n}
      <grid-item>
        <box background="surface-secondary" padding={2} radius="md" gap={1} align="center">
          <row gap={1} align="center">
            <icon name="circle-check" color="success" size="sm"/>
            <text weight="medium" size="xs">{n.name}</text>
          </row>
          <text color="secondary" size="2xs" tabularNums>{n.ip}</text>
        </box>
      </grid-item>
    {/each}
  </grid>
  <divider color="subtle"/>
  <text color="secondary" weight="medium" size="xs">PEER CONNECTIVITY</text>
  <table>
    <table-row><table-cell>NUC → ECS-01</table-cell><table-cell align="end"><text color="success" size="sm">Healthy</text></table-cell></table-row>
    <table-row><table-cell>NUC → PC</table-cell><table-cell align="end"><text color="success" size="sm">Healthy</text></table-cell></table-row>
    <table-row><table-cell>ECS-01 → PC</table-cell><table-cell align="end"><text color="success" size="sm">Healthy</text></table-cell></table-row>
  </table>
  <caption>示意 UI，节点及健康状态均为虚构数据。</caption>
</box>

健康检查最好是**节点之间主动探测，而不只是 Controller Ping 所有节点**。否则只能证明 Controller 到各节点可达，不能证明任意两个 Peer 能够互通。

## 四、我建议你首先选择简单的 Hub-and-Spoke 拓扑

你现在核心只有几台 ECS、NUC 和其他设备，没有必要第一期就做完整 Mesh 和 NAT 穿透协调。

<box gap={2}>
  <svg viewBox="0 0 340 198" width="100%" xmlns="http://www.w3.org/2000/svg">
    {#each [{x:70,y:38,label:"ECS-01"},{x:270,y:38,label:"ECS-02"},{x:70,y:160,label:"Home PC"},{x:270,y:160,label:"MacBook"}] as p}
      <line x1="170" y1="99" x2={p.x} y2={p.y} stroke="currentColor" strokeOpacity=".35" strokeWidth="1.8" strokeDasharray="5 4"/>
      <rect x={p.x-48} y={p.y-23} width="96" height="46" rx="9" fill="#8595a7" fillOpacity=".12" stroke="#8291a5" strokeOpacity=".65"/>
      <text x={p.x} y={p.y+4} fontSize="12" fill="currentColor" textAnchor="middle">{p.label}</text>
    {/each}
    <rect x="119" y="72" width="102" height="54" rx="10" fill="#277f6d" fillOpacity=".17" stroke="#27917d" strokeWidth="1.8"/>
    <text x="170" y="94" fontSize="13" fontWeight="600" fill="currentColor" textAnchor="middle">WG Gateway</text>
    <text x="170" y="111" fontSize="10" fill="currentColor" textAnchor="middle" opacity=".75">Hub</text>
  </svg>
  <caption>Hub-and-Spoke 示例。中心 Gateway 应选公网连通性稳定、能承担转发的节点。</caption>
</box>

但要注意：Hub-and-Spoke 的中心网关会成为可用性和性能瓶颈。如果你的 PC 和 NUC 经常需要传大文件或进行高吞吐计算，可以后续引入直连 Peer，升级为部分 Mesh。

另外，WireGuard 本身不会替你完成 Tailscale 那样的 Peer Discovery、NAT Traversal、Relay 等协调功能。Tailscale 的控制面确实负责这些工作。<Cite ref="turn928154search3"/>

因此第一期不要承诺任意网络环境中的设备都能自动直连。先支持具有稳定 Endpoint 的网关，再逐步扩展。

## 五、第一期 MVP 的范围

我建议把项目限制在下面六项：

- Web 创建、编辑、停用节点，并分配 Overlay IP。
- 节点本地生成私钥，Controller 只保存公钥及配置元数据。
- Controller 根据网络拓扑生成 Peer 配置。
- Node Agent 安全地拉取、应用、验证配置，失败自动回滚。
- 展示 Agent 在线状态、Tunnel 状态和节点间连通性。
- 保留 Tailscale 应急访问；在发布前验证路由不会互相覆盖，防火墙规则不会切断维护通道。

初期不做多租户、动态路由、自研 NAT Traversal、Relay、复杂 RBAC 和自动 Mesh 优化。

技术实现可以考虑官方 <Link url="https://github.com/WireGuard/wgctrl-go" title="wgctrl-go"/>；它支持控制多平台 WireGuard 设备，但不负责接口创建、IP 地址分配等操作，因此你的 Node Agent 仍需要补充这部分能力。<Cite ref="turn928154search8"/>

还有一个很实际的问题：**Controller 不能只依赖尚未建成的 WireGuard Overlay 来联系 Agent。** 初次部署可以通过 Tailscale 或明确的 Bootstrap 通道完成；稳定后再决定 Agent 是否通过业务 Overlay 通信。对手机尤其要区别处理，因为移动系统对并行 VPN 有限制，不适合直接套用 Linux 节点的方案。

---

从你的 Infra Registry 来看，这个项目可以清晰登记为：

```text
1. Networking
   1.1 Overlay Networking
       1.1.1 WireGuard Data Plane
       1.1.2 Network Control Plane
       1.1.3 Node Configuration Agent
       1.1.4 Connectivity Monitoring

   1.2 Management Network
       1.2.1 Tailscale Emergency Access
       1.2.2 Recovery & Rollback
```

我认为这里最值得做的，不是自己重新实现 Tailscale，而是**完成一次真正的声明式网络配置管理实践**：从 Web 定义目标网络，Controller 分发期望状态，节点独立应用配置，并将实际状态和健康情况反馈回来。

这个最小闭环做出来之后，其管理模型可以直接复用到将来的 Compute、Storage 和 AI Infra 中。<MemoryCite />

## 🧑 User

管理面部署在哪里，我考虑一个模式，用go做一个二进制的后端，做server和client两种模式。之间互联组网。前端的控制界面调用server的api，这样内网任何一台设备我都可以配置ip和访问密钥后，进行管理

这个设计可以做成单二进制、双角色的架构。我会重点看 Server 的部署位置、Client 如何发现和连接 Server，以及能否避免把“任意节点可管理”变成控制面的单点故障或密钥风险。

<details>
<summary>思考过程</summary>

已搜索 4 个网站

</details>

我认为 **Go 单二进制 + Server/Client 双模式** 很适合这个项目。而且可以把它设计成一个轻量级的 Network Controller，不依赖 Docker 或 Kubernetes。

但有一个重要的架构决策：

**Server 不一定要部署在网络中心节点上。控制面的中心节点和 WireGuard 的流量转发节点应该分离。**

你想要的“任意设备配置 IP 和密钥就能管理”，完全可以支持；不过需要区分 **管理入口可以部署在任意设备** 和 **任意设备都可以成为配置权威节点**。

## 一、我推荐的部署方式

初期建议：

- **Server 部署在 NUC**：负责网络配置、节点注册、IP 分配、健康状态、Web API。
- **Client 部署在所有受管节点**：包括 NUC 自己、ECS、PC 等。
- **WireGuard Gateway 部署在公网 ECS**：负责转发没有直连能力的节点流量。
- **Tailscale 保留为独立维护网络**：Server 不可用时仍能 SSH 到 NUC、ECS。

<box border radius="xl" padding={3} gap={2}>
  <box background="surface-secondary" radius="lg" padding={3} align="center" gap={1}>
    <icon name="laptop" size="lg"/>
    **Web Console**
    <text color="secondary" size="xs">浏览器访问 Server API</text>
  </box>
  <box align="center">
    <icon name="arrow-down" color="tertiary"/>
  </box>
  <grid columns={2} gap={2}>
    <grid-item>
      <box border={{size:1,color:"rgba(50,135,190,0.5)"}} radius="lg" padding={3} gap={2}>
        <badge color="info">Control Plane</badge>
        **NUC**
        <text size="xs" weight="medium">Go Server + Client</text>
        <text color="secondary" size="xs">API / SQLite / Config / Health</text>
      </box>
    </grid-item>
    <grid-item>
      <box border radius="lg" padding={3} gap={2}>
        <badge>Data Plane</badge>
        **ECS Gateway**
        <text size="xs" weight="medium">Go Client + WireGuard</text>
        <text color="secondary" size="xs">UDP Endpoint / Forwarding</text>
      </box>
    </grid-item>
  </grid>
  <row align="center" justify="center" gap={2}>
    <icon name="arrow-left-right" color="secondary"/>
    <text size="xs" color="secondary">Authenticated Agent Channel</text>
    <icon name="arrow-left-right" color="secondary"/>
  </row>
  <grid columns={3} gap={2}>
    {#each ["Home PC","ECS-02","MacBook"] as n}
      <grid-item>
        <box background="surface-secondary" padding={3} radius="lg" gap={1} align="center">
          <icon name="monitor" color="secondary"/>
          <text size="xs" weight="medium">{n}</text>
          <text color="secondary" size="2xs">Go Client</text>
          <text color="secondary" size="2xs">WireGuard</text>
        </box>
      </grid-item>
    {/each}
  </grid>
  <box border radius="md" padding={2} gap={1} align="center">
    <row align="center" gap={2}>
      <icon name="shield-check" color="success"/>
      **Tailscale Maintenance Network**
    </row>
    <text color="secondary" size="xs">独立维护通道，不依赖自建 Overlay 的可用性</text>
  </box>
</box>

选择 NUC 的理由是：你已经把它当成个人基础设施的主要宿主，适合承载持久状态。但代价是家庭断网时，Controller 会不可用。

如果未来要求家庭断网后云端节点仍能正常接受配置变更，可以将 Server 迁移到 ECS，甚至做主备。**第一期不需要高可用 Controller**，只要已经建立的 WireGuard 网络在 Server 离线时仍然正常工作。

这也是成熟 Overlay 网络通常具备的特征：控制面暂时失效，不应自动导致已经建立的数据通道中断。<Cite ref="turn585638search0"/>

## 二、Go 单二进制建议支持三种启动形式

虽然对外只需要 Server / Client 两种角色，但实现上我建议加一个便捷的 `all-in-one` 模式。

```bash
# 控制面节点
navi server --config server.yaml

# 普通受管节点
navi client --server https://10.x.x.x:8443

# 个人单节点环境
navi all-in-one --config config.yaml
```

三个命令使用同一个二进制，共享底层模块。

```text
navi
├── cmd
│   ├── server
│   ├── client
│   └── all-in-one
│
├── controller
│   ├── registry
│   ├── ipam
│   ├── topology
│   ├── policy
│   └── reconciliation
│
├── agent
│   ├── wireguard
│   ├── networking
│   ├── health
│   └── rollback
│
├── transport
│   ├── authentication
│   ├── protocol
│   └── reconnect
│
├── api
│   └── http
│
└── storage
    └── sqlite
```

底层 WireGuard 操作可以使用 <Link url="https://github.com/WireGuard/wgctrl-go" title="wgctrl-go"/>。但它主要操作已有的 WireGuard 设备；创建网络接口、配置 IP 和管理系统路由还需要操作系统适配层。<Cite ref="turn585638search1"/>

## 三、你的“任意设备配置 IP 与密钥进行管理”应该怎么实现？

我建议允许 Web 从任何授权的设备访问 Controller，但不要让各 Client 都直接持有完整管理员权限。

可以定义两种身份：

| 身份 | 权限 |
|---|---|
| Admin | Web 登录、管理节点、分配地址、修改拓扑 |
| Node | 仅管理本机的 WireGuard、读取配置、上报健康状态 |

节点安装流程可以非常简单：

```bash
navi client join \
  --server https://100.x.x.x:8443 \
  --token <enrollment-token>
```

这里的地址可以是 Server 的 Tailscale IP，仅作为示例。生产环境仍需要验证 Server 身份，例如 TLS 证书固定或可信 CA，不能只依赖 IP 和 Token。

执行过程：

1. Client 生成自己的节点身份密钥和 WireGuard 密钥，私钥不上传。
2. Client 向 Server 提交一次性注册 Token 和公钥。
3. Server 注册设备，分配 Overlay IP，建立长期节点身份。
4. Client 拉取自己的目标配置，并应用到系统 WireGuard。
5. Client 持续上报状态、检查配置版本。
6. Token 注册完成后失效，后续通信使用节点证书或密钥认证。

这样既能做到安装方便，又避免每台设备共用一个长期万能密钥。

### Server 与 Client 如何通信？

对于第一期，我推荐 **Client 主动连接 Server**，而不是 Server 主动 SSH 每个 Client。

原因是很多家庭设备位于 NAT 后面，Server 未必能直接访问它们。Client 主动建立 HTTPS 长轮询或 WebSocket 连接，避免这个问题。

同时要保证：

- Server 离线时 Client 维持上一份正常 WireGuard 配置。
- Client 重连后同步配置版本。
- 配置应用失败能够回滚。
- Client 仅接受签名或认证来源可信、版本有效的配置。
- 网络变更不允许覆盖 Tailscale 的维护路由。

## 四、关于 Server 是否可以部署到任意节点

可以，但需要设计成“可迁移”，而不是一开始就做多主分布式控制器。

<box gap={2}>
  <row align="center" gap={2}>
    <box flex="1" border radius="lg" padding={3} gap={1}>
      <text color="secondary" size="xs">V1</text>
      **Single Controller**
      <text size="sm">NUC 主节点</text>
      <text size="xs" color="secondary">SQLite + 本地配置备份</text>
    </box>
    <icon name="arrow-right" color="tertiary"/>
    <box flex="1" border radius="lg" padding={3} gap={1}>
      <text color="secondary" size="xs">V2</text>
      **Portable Controller**
      <text size="sm">可迁移到 ECS</text>
      <text size="xs" color="secondary">稳定域名 + 数据迁移</text>
    </box>
    <icon name="arrow-right" color="tertiary"/>
    <box flex="1" border radius="lg" padding={3} gap={1}>
      <text color="secondary" size="xs">V3</text>
      **Highly Available**
      <text size="sm">主备控制面</text>
      <text size="xs" color="secondary">状态复制 + Leader</text>
    </box>
  </row>
</box>

具体升级顺序我建议是：

**V1：** Server 地址固定，所有节点主动连接它。

**V2：** 将 Server 地址抽象为一个稳定的 DNS 名称，支持迁移控制节点与恢复数据库。

**V3：** 有正式平台化需求时，再考虑主备、状态同步、Leader Election。避免多个 Server 同时分配重复 IP 或下发冲突配置。

## 五、还需要决定一个关键边界

你说的 Server/Client 互联组网，我建议分清两个网络：

- **管理通道**：Server 和 Client 之间的配置、认证和健康上报。
- **业务 Overlay**：WireGuard 节点间承载实际业务流量。

管理通道可以在初期使用 Tailscale。这样即使自建 WireGuard 完全损坏，你仍然能够连接 Client 并修复配置。

但如果将来希望部署到完全没有 Tailscale 的新设备，就需要让 Server 提供一个独立的安全 Bootstrap Endpoint，例如公网 HTTPS 接口。这个能力可以后加，不必在 V1 做复杂。

另外，若希望所有节点彼此互通，不能仅让各 Client 配上 Server 地址就认为 Overlay 已建立。WireGuard 还需要正确的 Peer 公钥、Endpoint、AllowedIPs 和系统路由。官方文档也明确了接口配置和路由配置是不同的操作。<Cite ref="turn585638search2"/>

---

**我建议你把这个项目第一期定义为：**

> 一个由 Go 单二进制实现的、基于声明式配置的 WireGuard Overlay Network Controller，支持 Server/Client 角色、集中 IPAM、节点注册、配置协调和分布式健康检测。以 Tailscale 作为独立应急管理网络。

这一版的边界足够专业，同时工作量可控。

而且之后你的 Storage、Compute、AI Infra 也可以复用同样的 **Controller + Node Agent** 模型，不需要从头发明一套设备管理协议。

## 🧑 User

那是不是需要有三种角色，Gateway Server Client

是的，我建议在架构上定义 **Gateway、Server、Client 三种角色**。

但更准确地说，它们是三种**逻辑角色（Role）**，不一定对应三个独立程序或三台设备。仍然可以用一个 Go 二进制实现，通过配置组合角色。

## 一、三种角色的职责

| 角色 | 所属平面 | 核心职责 |
|---|---|---|
| **Server** | Control Plane | 节点注册、IPAM、拓扑管理、配置下发、健康状态汇总、Web API |
| **Gateway** | Data Plane | WireGuard Peer 接入、数据包转发、路由、可选 NAT |
| **Client** | Node Agent | 注册节点、应用 WireGuard 配置、健康检查、状态上报 |

<box border radius="xl" padding={3} gap={2}>
  <box align="center" background="surface-secondary" radius="lg" padding={3} gap={1}>
    <icon name="settings-2" size="lg"/>
    **Server · Control Plane**
    <text size="xs" color="secondary">Web API / IPAM / Desired State / Health</text>
  </box>
  <row justify="center" align="center" gap={2}>
    <icon name="arrow-down-up" color="secondary"/>
    <text size="xs" color="secondary">配置下发与状态上报</text>
  </row>
  <grid columns={3} gap={2}>
    <grid-item>
      <box border radius="lg" padding={2} align="center" gap={1}>
        <icon name="cloud" color="secondary"/>
        **Gateway**
        <text size="2xs" color="secondary" textAlign="center">ECS 公网接入</text>
      </box>
    </grid-item>
    <grid-item>
      <box border radius="lg" padding={2} align="center" gap={1}>
        <icon name="server" color="secondary"/>
        **Client**
        <text size="2xs" color="secondary" textAlign="center">NUC</text>
      </box>
    </grid-item>
    <grid-item>
      <box border radius="lg" padding={2} align="center" gap={1}>
        <icon name="monitor" color="secondary"/>
        **Client**
        <text size="2xs" color="secondary" textAlign="center">PC / Mac</text>
      </box>
    </grid-item>
  </grid>
  <box align="center" gap={1} background="rgba(39,127,109,0.08)" radius="lg" padding={2}>
    <row align="center" gap={2}>
      <icon name="network" color="success"/>
      **WireGuard Overlay Network**
    </row>
    <text color="secondary" size="xs">业务流量经过 Gateway 转发，或在允许时 Peer 直连</text>
  </box>
</box>

## 二、Gateway 和 Client 的关系需要特别设计

我不建议 Gateway 是完全独立的一套节点程序。

**Gateway 本质上是拥有转发能力的 Client。**

它同样需要注册、接收配置、健康检查、证书管理，只是额外承担流量转发职责。

因此：

```text
Node Agent (Client)
├── Registration
├── Config Reconciliation
├── WireGuard Management
├── Health Reporting
└── Gateway Capability (Optional)
    ├── IP Forwarding
    ├── Route Management
    ├── NAT
    └── Peer Transit
```

这样未来也可以支持某台 NUC 作为家庭子网网关，ECS 作为公网接入网关，甚至同一节点同时具备两种网关能力。

## 三、Go 二进制的运行模式

我建议最终设计成：

```bash
# 仅运行控制面
navi server

# 普通节点
navi node --server https://controller.example.com

# 启用网关能力的节点
navi node --gateway --server https://controller.example.com

# Server + Node 运行在同一台设备
navi server --with-node
```

这里 `--gateway` 最好表示该节点支持网关功能，是否承担转发、转发哪些网段，应由 Controller 的授权策略和配置决定，不能让节点自行声明就获得任意路由权限。

## 四、初期实际部署

| 设备 | 角色 | 功能 |
|---|---|---|
| NUC | Server + Client | 网络控制中心、本机接入 Overlay |
| ECS-01 | Gateway + Client | 公网 WireGuard Endpoint、跨节点转发 |
| ECS-02 | Client | 业务计算节点 |
| PC | Client | 工作站、GPU 计算 |
| MacBook | Client | 移动开发终端 |

另保留 Tailscale 作为独立应急维护网络。Controller 失效时，已经应用的 WireGuard 配置应继续正常运行。

## 五、未来扩展时不需要增加大量 Role

以后你的 Gateway 可以增加不同的能力：

- **Transit Gateway**：Overlay 内节点间路由转发。
- **Subnet Gateway**：将家庭 LAN 或云 VPC 子网接入 Overlay。
- **Exit Gateway**：为指定节点提供默认出口。
- **Ingress Gateway**：为特定服务提供外部接入。

这些是 Gateway 的不同功能，而不是一开始就要拆出的四种进程。

同样，未来还可以有多个 Gateway，Controller 根据不同网络的需求分配路由；但 WireGuard 本身不负责自动最优路径选择和故障切换，这些需要额外的控制逻辑。

**最终推荐的模型是：**

```text
Server
  └── manages Nodes
        ├── Client (ordinary)
        ├── Client + Gateway
        └── Client + Gateway + other capabilities
```

所以从产品设计角度，你有 **三个角色：Server、Gateway、Client**；从代码和运行时设计角度，实际上只需要 **Server 和 Node Agent 两类核心进程**。

这种分法既专业，也适合后续从个人 Infra 升级为多节点、多网关甚至多租户的平台。

## 🧑 User

最简的配置和命令设计是什么样的

我建议第一期采用 **一个 Go 二进制、两个运行命令、三种逻辑角色、一份 YAML 配置**。

项目暂称 `navi`。

核心原则是：

- Server 负责管理网络，不直接承担流量转发。
- Client 负责本机 WireGuard 配置和健康检查。
- Gateway 是开启转发能力的 Client，不单独开发进程。
- 配置由 Server 统一管理，节点只保存最少的连接信息和身份凭据。
- Web Console 直接调用 Server API，不需要单独部署后端。

## 1. 最小 CLI 设计

```bash
# 启动控制面
navi server

# 注册并启动普通节点
navi node join https://controller.example.com --token <token>
navi node run

# Gateway 节点也是普通节点
navi node run
```

Gateway 身份在 Server 端配置，不需要 `navi gateway` 命令。

日常管理命令：

```bash
# Server 上执行
navi token create
navi nodes list
navi nodes inspect <node-id>
navi nodes approve <node-id>

# 任意节点本地执行
navi status
navi doctor
```

第一期不需要额外设计 `network create`、`peer add`、`route add` 等大量命令。这些操作都可以在 Web Console 中完成。

## 2. Server 配置

`/etc/navi/config.yaml`

```yaml
mode: server

server:
  listen: "127.0.0.1:8443"
  database: "/var/lib/navi/navi.db"

network:
  cidr: "10.77.0.0/24"
  interface: "wg-navi"
```

这里 API 默认只绑定 Loopback，通过 Tailscale Serve、反向代理或其他受认证的管理入口提供 HTTPS 访问。不能直接把明文 API 绑定到公网。

Server 维护节点登记、IP 分配、拓扑和期望状态。

## 3. Client / Gateway 配置

普通节点配置：

```yaml
mode: node

server:
  url: "https://controller.example.com"

node:
  identity: "/var/lib/navi/identity.json"
```

Gateway 使用**完全相同的配置结构**。

在 Server 管理面将节点赋予 Gateway 能力：

```yaml
node: ecs-01

gateway:
  enabled: true
  endpoint: "vpn.example.com:51820"
  transit: true
```

这代表 Server 希望该节点成为网关。Agent 在收到配置后，仍需要检查运行权限、IP 转发能力、路由和防火墙条件。

WireGuard 私钥留在节点本地，不通过 Web Console 传输。

## 4. 最小 Web 管理界面

<box border radius="xl" padding={3} gap={3}>
  <row align="center" justify="between">
    <row align="center" gap={2}>
      <icon name="network" size="lg"/>
      **Navi / Network**
    </row>
    <badge color="success">Demo</badge>
  </row>
  <row justify="between" align="center">
    <box gap="1px">
      <text color="secondary" size="xs">Overlay Subnet</text>
      <title size="lg" tabularNums>10.77.0.0/24</title>
    </box>
    <button size="sm" color="primary" onClick={()=>GenUI.issueNewTurn("设计 Navi 的最小节点注册流程，包括一次性 Token、审批、WireGuard 密钥和 API。")}>
      <icon name="plus" size="xs"/> Add Node
    </button>
  </row>
  <table>
    <table-row><table-cell><text weight="medium">NUC</text><text color="secondary" size="xs">10.77.0.1</text></table-cell><table-cell><badge color="success">Server</badge></table-cell></table-row>
    <table-row><table-cell><text weight="medium">ECS-01</text><text color="secondary" size="xs">10.77.0.2</text></table-cell><table-cell><badge>Gateway</badge></table-cell></table-row>
    <table-row><table-cell><text weight="medium">ECS-02</text><text color="secondary" size="xs">10.77.0.3</text></table-cell><table-cell><badge>Client</badge></table-cell></table-row>
  </table>
  <caption>示意数据，不代表当前实际部署情况。</caption>
</box>

<details>
<summary>思考过程</summary>

已搜索 5 个网站

</details>

我建议第一期采用 **一个 Go 二进制、两个运行命令、三种逻辑角色、一份 YAML 配置**。

项目暂称 `navi`。

核心原则是：

- Server 负责管理网络，不直接承担流量转发。
- Client 负责本机 WireGuard 配置和健康检查。
- Gateway 是开启转发能力的 Client，不单独开发进程。
- 配置由 Server 统一管理，节点只保存最少的连接信息和身份凭据。
- Web Console 直接调用 Server API，不需要单独部署后端。

## 1. 最小 CLI 设计

```bash
# 启动控制面
navi server

# 注册并启动普通节点
navi node join https://controller.example.com --token <token>
navi node run

# Gateway 节点也是普通节点
navi node run
```

Gateway 身份在 Server 端配置，不需要 `navi gateway` 命令。

日常管理命令：

```bash
# Server 上执行
navi token create
navi nodes list
navi nodes inspect <node-id>
navi nodes approve <node-id>

# 任意节点本地执行
navi status
navi doctor
```

第一期不需要额外设计 `network create`、`peer add`、`route add` 等大量命令。这些操作都可以在 Web Console 中完成。

## 2. Server 配置

`/etc/navi/config.yaml`

```yaml
mode: server

server:
  listen: "127.0.0.1:8443"
  database: "/var/lib/navi/navi.db"

network:
  cidr: "10.77.0.0/24"
  interface: "wg-navi"
```

这里 API 默认只绑定 Loopback，通过 Tailscale Serve、反向代理或其他受认证的管理入口提供 HTTPS 访问。不能直接把明文 API 绑定到公网。

Server 维护节点登记、IP 分配、拓扑和期望状态。

## 3. Client / Gateway 配置

普通节点配置：

```yaml
mode: node

server:
  url: "https://controller.example.com"

node:
  identity: "/var/lib/navi/identity.json"
```

Gateway 使用**完全相同的配置结构**。

在 Server 管理面将节点赋予 Gateway 能力：

```yaml
node: ecs-01

gateway:
  enabled: true
  endpoint: "vpn.example.com:51820"
  transit: true
```

这代表 Server 希望该节点成为网关。Agent 在收到配置后，仍需要检查运行权限、IP 转发能力、路由和防火墙条件。

WireGuard 私钥留在节点本地，不通过 Web Console 传输。

## 4. 最小 Web 管理界面

<box border radius="xl" padding={3} gap={3}>
  <row align="center" justify="between">
    <row align="center" gap={2}>
      <icon name="network" size="lg"/>
      **Navi / Network**
    </row>
    <badge color="success">Demo</badge>
  </row>
  <row justify="between" align="center">
    <box gap="1px">
      <text color="secondary" size="xs">Overlay Subnet</text>
      <title size="lg" tabularNums>10.77.0.0/24</title>
    </box>
    <button size="sm" color="primary" onClick={()=>GenUI.issueNewTurn("设计 Navi 的最小节点注册流程，包括一次性 Token、审批、WireGuard 密钥和 API。")}>
      <icon name="plus" size="xs"/> Add Node
    </button>
  </row>
  <table>
    <table-row><table-cell><text weight="medium">NUC</text><text color="secondary" size="xs">10.77.0.1</text></table-cell><table-cell><badge color="success">Server</badge></table-cell></table-row>
    <table-row><table-cell><text weight="medium">ECS-01</text><text color="secondary" size="xs">10.77.0.2</text></table-cell><table-cell><badge>Gateway</badge></table-cell></table-row>
    <table-row><table-cell><text weight="medium">ECS-02</text><text color="secondary" size="xs">10.77.0.3</text></table-cell><table-cell><badge>Client</badge></table-cell></table-row>
  </table>
  <caption>示意数据，不代表当前实际部署情况。</caption>
</box>

## 5. 关键实现约定

为了让这套简单设计以后容易升级，我建议现在就固定几个约定。

| 项目 | V1 约定 |
|---|---|
| 拓扑 | 单 Gateway，Hub-and-Spoke |
| 配置权威 | 唯一 Server |
| Client 注册 | 一次性 Token |
| 节点认证 | 独立节点身份密钥 |
| WireGuard 密钥 | 各节点本地生成 |
| 配置同步 | Client 主动拉取 |
| 健康检查 | Heartbeat + `wg show` + 连通性探测 |
| 配置失败 | 本地回滚到上一可用版本 |
| 控制面故障 | 保持现有 WireGuard 网络 |
| 数据持久化 | Server SQLite |

实际实现中，可以利用官方 `wg` 工具管理 Peer，使用 `wg-quick` 进行首次接口初始化，并使用 `wg syncconf` 更新 WireGuard Peer 配置，尽量减少已有连接的中断。接口 IP 与操作系统路由仍需要单独协调。<Cite refs={["turn688657search0","turn688657search4"]}/>

## 6. 我会再砍掉一个复杂度

**V1 只支持 Linux 节点。**

你的 NUC、ECS 可以先完整跑通 Server、Gateway、Client；MacBook、iPhone 暂时通过原生 WireGuard 客户端导入 Server 生成的配置，不要求安装 Go Agent。

这样第一期实际上只需要：

```text
navi server
navi node join
navi node run
navi status
navi doctor
```

以及三个后端核心组件：

```text
Controller
    ├── Node Registry
    ├── IPAM
    └── Config Reconciler

Node Agent
    ├── WireGuard Manager
    ├── Config Sync
    └── Health Reporter

Gateway
    └── Node Agent + IP Forwarding
```

建议把 `navi server` 和 `navi node run` 设计为可由 systemd 托管的常驻进程，而 `join`、`status`、`doctor` 为一次性命令。

**最终你可以用一条命令注册一台 Linux 设备，在 Web 上将它设为 Gateway 或普通 Client，然后由系统自动完成 WireGuard 配置和健康检查。**

这就是我认为当前最值得实现的最小闭环。

## 5. 关键实现约定

为了让这套简单设计以后容易升级，我建议现在就固定几个约定。

| 项目 | V1 约定 |
|---|---|
| 拓扑 | 单 Gateway，Hub-and-Spoke |
| 配置权威 | 唯一 Server |
| Client 注册 | 一次性 Token |
| 节点认证 | 独立节点身份密钥 |
| WireGuard 密钥 | 各节点本地生成 |
| 配置同步 | Client 主动拉取 |
| 健康检查 | Heartbeat + `wg show` + 连通性探测 |
| 配置失败 | 本地回滚到上一可用版本 |
| 控制面故障 | 保持现有 WireGuard 网络 |
| 数据持久化 | Server SQLite |

实际实现中，可以利用官方 `wg` 工具管理 Peer，使用 `wg-quick` 进行首次接口初始化，并使用 `wg syncconf` 更新 WireGuard Peer 配置，尽量减少已有连接的中断。接口 IP 与操作系统路由仍需要单独协调。<Cite refs={["turn688657search0","turn688657search4"]}/>

## 6. 我会再砍掉一个复杂度

**V1 只支持 Linux 节点。**

你的 NUC、ECS 可以先完整跑通 Server、Gateway、Client；MacBook、iPhone 暂时通过原生 WireGuard 客户端导入 Server 生成的配置，不要求安装 Go Agent。

这样第一期实际上只需要：

```text
navi server
navi node join
navi node run
navi status
navi doctor
```

以及三个后端核心组件：

```text
Controller
    ├── Node Registry
    ├── IPAM
    └── Config Reconciler

Node Agent
    ├── WireGuard Manager
    ├── Config Sync
    └── Health Reporter

Gateway
    └── Node Agent + IP Forwarding
```

建议把 `navi server` 和 `navi node run` 设计为可由 systemd 托管的常驻进程，而 `join`、`status`、`doctor` 为一次性命令。

**最终你可以用一条命令注册一台 Linux 设备，在 Web 上将它设为 Gateway 或普通 Client，然后由系统自动完成 WireGuard 配置和健康检查。**

这就是我认为当前最值得实现的最小闭环。

## 🧑 User

项目叫 ownspire-grace 设计参考艾尔登法环的比喻，golden-grace负责gateway great-grace 负责在client的基础上负责提供管理接口

`ownspire-grace` 这个命名可以形成一套很统一的架构隐喻：**Grace 是构成网络的节点，Golden Grace 负责引导流量，Great Grace 则提供管理与协调能力。**

而且按照你现在的定义，我建议把三种角色调整成：

| 角色 | 基础能力 | 特殊职责 |
|---|---|---|
| **Grace** | Client / Node Agent | WireGuard 接入、配置同步、健康检查 |
| **Golden Grace** | Grace + Gateway | 路由转发、公网接入、子网网关 |
| **Great Grace** | Grace + Controller | Web API、节点管理、IPAM、配置下发 |

这比之前的 Server / Gateway / Client 更清晰，因为三个角色有共同的基础能力：

```text
Grace (Base Node)
│
├── Golden Grace
│   └── Gateway Capability
│
└── Great Grace
    └── Controller Capability
```

**Golden Grace 和 Great Grace 不是两套独立程序，而是 Grace 的能力扩展。**

因此一台设备理论上可以同时承担 Gateway 和 Controller，例如：

```yaml
node:
  name: nuc
  roles:
    - grace
    - great-grace
```

或者：

```yaml
node:
  name: ecs-01
  roles:
    - grace
    - golden-grace
```

基础的 `grace` 是隐含角色，不需要每次重复声明。

<details>
<summary>思考过程</summary>

已搜索 6 个网站

</details>

`ownspire-grace` 这个命名可以形成一套很统一的架构隐喻：**Grace 是构成网络的节点，Golden Grace 负责引导流量，Great Grace 则提供管理与协调能力。**

而且按照你现在的定义，我建议把三种角色调整成：

| 角色 | 基础能力 | 特殊职责 |
|---|---|---|
| **Grace** | Client / Node Agent | WireGuard 接入、配置同步、健康检查 |
| **Golden Grace** | Grace + Gateway | 路由转发、公网接入、子网网关 |
| **Great Grace** | Grace + Controller | Web API、节点管理、IPAM、配置下发 |

这比之前的 Server / Gateway / Client 更清晰，因为三个角色有共同的基础能力：

```text
Grace (Base Node)
│
├── Golden Grace
│   └── Gateway Capability
│
└── Great Grace
    └── Controller Capability
```

**Golden Grace 和 Great Grace 不是两套独立程序，而是 Grace 的能力扩展。**

因此一台设备理论上可以同时承担 Gateway 和 Controller，例如：

```yaml
node:
  name: nuc
  roles:
    - grace
    - great-grace
```

或者：

```yaml
node:
  name: ecs-01
  roles:
    - grace
    - golden-grace
```

基础的 `grace` 是隐含角色，不需要每次重复声明。

## 最终命令设计

我建议统一使用 `grace` 作为可执行文件名称，`ownspire-grace` 作为项目及仓库名称。

```bash
# 初始化控制节点
grace init --role great-grace

# 启动控制服务
grace run

# 将普通设备加入网络
grace join https://controller.example.com --token <token>

# 本机启动节点服务
grace run

# 查看状态及诊断
grace status
grace doctor
```

Gateway 不需要特别的启动命令，在 Web 管理界面授权即可：

```yaml
node:
  name: ecs-01

roles:
  - golden-grace

gateway:
  endpoint: "vpn.example.com:51820"
  forwarding: true
```

Great Grace 的配置也保持简单：

```yaml
node:
  name: nuc

roles:
  - great-grace

controller:
  listen: "127.0.0.1:8443"
  database: "/var/lib/grace/grace.db"

network:
  cidr: "10.77.0.0/24"
```

需要特别注意：Great Grace 提供的是网络配置的权威控制面。**不能因为某个普通节点能访问 Web API，就允许它直接修改全网配置。** 管理员认证和节点认证必须分开。

## 命名隐喻

《<Entity category="video_game" value="艾尔登法环" disambig="FromSoftware 开放世界动作角色扮演游戏"/>》中的正式术语是 *Site of Grace*（赐福）和 *Guidance of Grace*（赐福的指引），金色光迹具有引导作用。<Cite refs={["turn620069search0","turn620069search4"]}/>

你的 `Golden Grace` 和 `Great Grace` 可以作为原创的项目术语，不必强求游戏里存在同名概念。

我建议保留这种映射：

- **Grace**：网络中的基础赐福点。
- **Golden Grace**：为其他节点提供路径的赐福点。
- **Great Grace**：管理整个赐福网络的核心节点。

还有一条未来很有用的设计原则：**Great Grace 和 Golden Grace 应该允许部署在同一台设备，但在逻辑和权限上始终独立。**

这样 `ownspire-grace` 可以从个人使用的三节点 Overlay Network，自然演进成多 Gateway、多 Controller 的正式网络平台，而无须修改基本角色模型。

## 最终命令设计

我建议统一使用 `grace` 作为可执行文件名称，`ownspire-grace` 作为项目及仓库名称。

```bash
# 初始化控制节点
grace init --role great-grace

# 启动控制服务
grace run

# 将普通设备加入网络
grace join https://controller.example.com --token <token>

# 本机启动节点服务
grace run

# 查看状态及诊断
grace status
grace doctor
```

Gateway 不需要特别的启动命令，在 Web 管理界面授权即可：

```yaml
node:
  name: ecs-01

roles:
  - golden-grace

gateway:
  endpoint: "vpn.example.com:51820"
  forwarding: true
```

Great Grace 的配置也保持简单：

```yaml
node:
  name: nuc

roles:
  - great-grace

controller:
  listen: "127.0.0.1:8443"
  database: "/var/lib/grace/grace.db"

network:
  cidr: "10.77.0.0/24"
```

需要特别注意：Great Grace 提供的是网络配置的权威控制面。**不能因为某个普通节点能访问 Web API，就允许它直接修改全网配置。** 管理员认证和节点认证必须分开。

## 命名隐喻

《<Entity category="video_game" value="艾尔登法环" disambig="FromSoftware 开放世界动作角色扮演游戏"/>》中的正式术语是 *Site of Grace*（赐福）和 *Guidance of Grace*（赐福的指引），金色光迹具有引导作用。<Cite refs={["turn620069search0","turn620069search4"]}/>

你的 `Golden Grace` 和 `Great Grace` 可以作为原创的项目术语，不必强求游戏里存在同名概念。

我建议保留这种映射：

- **Grace**：网络中的基础赐福点。
- **Golden Grace**：为其他节点提供路径的赐福点。
- **Great Grace**：管理整个赐福网络的核心节点。

还有一条未来很有用的设计原则：**Great Grace 和 Golden Grace 应该允许部署在同一台设备，但在逻辑和权限上始终独立。**

这样 `ownspire-grace` 可以从个人使用的三节点 Overlay Network，自然演进成多 Gateway、多 Controller 的正式网络平台，而无须修改基本角色模型。

## 🧑 User

多个控制节点同时存在 会冲突吗 怎么避免

关键不在于能不能部署多个 Great Grace，而在于它们是否同时拥有写权限。我会按最小可行方案和未来高可用方案区分，避免一开始就引入复杂的分布式一致性。

**会有冲突的可能，但多个 Great Grace 节点本身并不会导致冲突。真正的问题是多个控制节点同时修改同一个 Overlay Network 的期望状态。**

对于 `ownspire-grace`，我建议从一开始就采用：

**Multi-Controller Ready, Single-Writer Architecture（支持多控制节点、单一写入者架构）。**

也就是允许多台设备运行 Great Grace，但同一个网络在同一时刻只能有一个具有配置写入权的 Controller。

## 一、为什么多个 Great Grace 会产生冲突？

例如你有两个 Great Grace：

- NUC：Great Grace A
- ECS-01：Great Grace B

两者同时处理节点注册：

| 操作 | Great Grace A | Great Grace B |
|---|---|---|
| 新节点注册 | PC-01 | PC-02 |
| 分配 Overlay IP | 10.77.0.10 | 10.77.0.10 |
| 更新 Gateway 路由 | 指向 ECS-01 | 指向 ECS-02 |
| 下发配置 | Version 8 | Version 9 |

此时可能发生 IP 冲突、路由不一致、Peer 配置互相覆盖，甚至网络分区。

这里的根本问题是 **Split-Brain（脑裂）**：多个 Controller 都认为自己有权决定网络配置。

尤其需要注意，WireGuard 是根据每个节点的 Peer、AllowedIPs 和系统路由进行转发的，并不知道你的多个 Great Grace 之间谁才是权威控制器。

## 二、推荐的控制节点结构

<box border radius="xl" padding={3} gap={2}>
  <text color="secondary" weight="medium" size="xs">OWNSPIRE-GRACE · CONTROL PLANE</text>
  <grid columns={2} gap={2}>
    <grid-item>
      <box background="rgba(40,150,105,0.09)" border={{size:1,color:"rgba(40,150,105,0.4)"}} radius="lg" padding={3} align="center" gap={1}>
        <badge color="success">Leader</badge>
        **Great Grace A**
        <text color="secondary" size="xs">NUC</text>
        <text size="xs">Read + Write</text>
      </box>
    </grid-item>
    <grid-item>
      <box border radius="lg" padding={3} align="center" gap={1}>
        <badge>Standby</badge>
        **Great Grace B**
        <text color="secondary" size="xs">ECS</text>
        <text size="xs">Read / Replicated</text>
      </box>
    </grid-item>
  </grid>
  <row align="center" justify="center" gap={2}>
    <icon name="arrow-down-up" color="secondary"/>
    <text color="secondary" size="xs">状态复制 · 主节点选举</text>
  </row>
  <box background="surface-secondary" radius="lg" padding={3} align="center" gap={1}>
    **Shared Logical Network State**
    <text color="secondary" size="xs">IPAM · Nodes · Peers · Routes · Revision</text>
  </box>
  <row align="center" justify="center">
    <icon name="arrow-down" color="secondary"/>
  </row>
  <grid columns={3} gap={2}>
    {#each ["Grace 01","Golden Grace","Grace 02"] as name}
      <grid-item>
        <box border radius="md" padding={2} align="center" gap={1}>
          <icon name="server" color="secondary"/>
          <text size="xs" weight="medium" textAlign="center">{name}</text>
        </box>
      </grid-item>
    {/each}
  </grid>
  <caption>目标逻辑架构。真正的自动故障切换还需要一致性存储、Leader 选举和写入隔离，不能只靠两个 Server 互相同步配置。</caption>
</box>

<details>
<summary>思考过程</summary>

已搜索 7 个网站

</details>

**会有冲突的可能，但多个 Great Grace 节点本身并不会导致冲突。真正的问题是多个控制节点同时修改同一个 Overlay Network 的期望状态。**

对于 `ownspire-grace`，我建议从一开始就采用：

**Multi-Controller Ready, Single-Writer Architecture（支持多控制节点、单一写入者架构）。**

也就是允许多台设备运行 Great Grace，但同一个网络在同一时刻只能有一个具有配置写入权的 Controller。

## 一、为什么多个 Great Grace 会产生冲突？

例如你有两个 Great Grace：

- NUC：Great Grace A
- ECS-01：Great Grace B

两者同时处理节点注册：

| 操作 | Great Grace A | Great Grace B |
|---|---|---|
| 新节点注册 | PC-01 | PC-02 |
| 分配 Overlay IP | 10.77.0.10 | 10.77.0.10 |
| 更新 Gateway 路由 | 指向 ECS-01 | 指向 ECS-02 |
| 下发配置 | Version 8 | Version 9 |

此时可能发生 IP 冲突、路由不一致、Peer 配置互相覆盖，甚至网络分区。

这里的根本问题是 **Split-Brain（脑裂）**：多个 Controller 都认为自己有权决定网络配置。

尤其需要注意，WireGuard 是根据每个节点的 Peer、AllowedIPs 和系统路由进行转发的，并不知道你的多个 Great Grace 之间谁才是权威控制器。

## 二、推荐的控制节点结构

<box border radius="xl" padding={3} gap={2}>
  <text color="secondary" weight="medium" size="xs">OWNSPIRE-GRACE · CONTROL PLANE</text>
  <grid columns={2} gap={2}>
    <grid-item>
      <box background="rgba(40,150,105,0.09)" border={{size:1,color:"rgba(40,150,105,0.4)"}} radius="lg" padding={3} align="center" gap={1}>
        <badge color="success">Leader</badge>
        **Great Grace A**
        <text color="secondary" size="xs">NUC</text>
        <text size="xs">Read + Write</text>
      </box>
    </grid-item>
    <grid-item>
      <box border radius="lg" padding={3} align="center" gap={1}>
        <badge>Standby</badge>
        **Great Grace B**
        <text color="secondary" size="xs">ECS</text>
        <text size="xs">Read / Replicated</text>
      </box>
    </grid-item>
  </grid>
  <row align="center" justify="center" gap={2}>
    <icon name="arrow-down-up" color="secondary"/>
    <text color="secondary" size="xs">状态复制 · 主节点选举</text>
  </row>
  <box background="surface-secondary" radius="lg" padding={3} align="center" gap={1}>
    **Shared Logical Network State**
    <text color="secondary" size="xs">IPAM · Nodes · Peers · Routes · Revision</text>
  </box>
  <row align="center" justify="center">
    <icon name="arrow-down" color="secondary"/>
  </row>
  <grid columns={3} gap={2}>
    {#each ["Grace 01","Golden Grace","Grace 02"] as name}
      <grid-item>
        <box border radius="md" padding={2} align="center" gap={1}>
          <icon name="server" color="secondary"/>
          <text size="xs" weight="medium" textAlign="center">{name}</text>
        </box>
      </grid-item>
    {/each}
  </grid>
  <caption>目标逻辑架构。真正的自动故障切换还需要一致性存储、Leader 选举和写入隔离，不能只靠两个 Server 互相同步配置。</caption>
</box>

## 三、三种避免冲突的方案

| 方案 | 实现复杂度 | 自动故障切换 | 适用阶段 |
|---|---|---|---|
| A. 固定主节点 + 备用节点 | 低 | 不支持，手动切换 | **当前推荐** |
| B. 共享数据库 + Leader Lease | 中 | 可以，但需严格写入隔离 | 小型正式平台 |
| C. Raft 共识集群 | 高 | 支持多数派自动选主 | 高可用平台 |

### 方案 A：固定 Primary + Standby

最适合你目前只有几台核心节点的情况。

```yaml
# NUC
roles:
  - great-grace

controller:
  mode: primary
```

```yaml
# ECS
roles:
  - great-grace

controller:
  mode: standby
```

Standby 可以提供管理页面和读取已同步的状态，但不能执行配置变更。

故障时，由管理员通过 Tailscale 手动提升备用节点。切换前必须确保原 Primary 已停止写入，或已被可靠隔离；否则手动切换仍可能造成脑裂。

第一期甚至可以只部署一个 Great Grace，通过数据库备份和 Tailscale 实现恢复，不必立即部署 Standby。

### 方案 B：共享数据库 + Lease

所有 Great Grace 都能提供 Web API，但只有持有有效 Lease 的实例可以修改网络状态。

```text
Great Grace A ──┐
                ├── Consistent State Store
Great Grace B ──┘          │
                           └── Leader Lease
```

需要保证写入操作经过一致性存储校验，并通过不断递增的 `leader_epoch`（fencing token）拒绝旧 Leader 的延迟写入或旧配置下发。

不能只靠内存定时器判断租约是否到期。Kubernetes 的控制器 Leader Election 也采用共享 Lease 进行协调。<Cite refs={["turn570663search0","turn570663search4"]}/>

### 方案 C：Raft 共识

如果你将来希望 Great Grace 自身形成分布式控制集群，可以采用 Raft。

三个投票成员的典型部署：

```text
Great Grace A (NUC)      ─┐
Great Grace B (ECS-01)   ─┼─ Raft Consensus
Great Grace C (ECS-02)   ─┘
```

三节点集群需要至少两个成员可用才能提交新的写操作，可以容忍一个成员故障。

**不建议做双节点 Raft 高可用**，因为两个投票成员都要参与多数派才能继续写入；失去任意一个后就无法形成多数派。etcd 官方也建议使用三个或以上的成员。<Cite refs={["turn570663search3","turn570663search5"]}/>

## 四、无论选哪个方案，Client 都应该防止配置倒退

这点我建议第一期就实现。

每次 Server 下发配置，都携带明确的网络身份、权威版本和配置版本：

```yaml
network_id: home-overlay
leader_epoch: 3
revision: 42

node:
  id: pc-01
  address: 10.77.0.10/32
```

Client 需要校验这些版本是否来自当前合法的配置权威，并拒绝旧版本配置。`leader_epoch` 必须由可信的选主机制单调递增，不能由某个 Controller 自行填写。

如果 Server 暂时不可用：

- Client 保留最后一份已验证配置。
- Golden Grace 继续转发已有网络流量。
- 现有 WireGuard Peer 继续通信。
- 配置管理暂时不可用，但不主动拆除 Overlay。

这相当于设计成 **控制面故障不影响已有数据面**。

---

## 五、我的最终建议

对于现在的 `ownspire-grace`，采用：

**V1：Single Primary Great Grace + 可恢复状态 + Client 配置版本控制。**

架构上预留多个 Great Grace 的概念，但不实现选举和集群状态复制。

等真正出现自动故障切换需求时，再升级到有可靠 Lease、Fencing 和一致性存储的多控制节点方案。

这样你可以先把精力投入到更有实际价值的功能：设备加入、WireGuard 组网、Golden Grace 转发、Web 管理和健康检查。

**还可以进一步把 Great Grace 的两个概念拆开：**

- `Great Grace Instance`：运行控制服务的节点，可以有多个。
- `Network Authority`：对某个 Overlay Network 具有最终配置决定权的逻辑实体，同一时刻只有一个有效写入者。

这能让你未来支持多个独立网络，也可以为不同网络指定不同控制节点，而不需要改动 Grace、Golden Grace、Great Grace 这三个角色的基本设计。

## 三、三种避免冲突的方案

| 方案 | 实现复杂度 | 自动故障切换 | 适用阶段 |
|---|---|---|---|
| A. 固定主节点 + 备用节点 | 低 | 不支持，手动切换 | **当前推荐** |
| B. 共享数据库 + Leader Lease | 中 | 可以，但需严格写入隔离 | 小型正式平台 |
| C. Raft 共识集群 | 高 | 支持多数派自动选主 | 高可用平台 |

### 方案 A：固定 Primary + Standby

最适合你目前只有几台核心节点的情况。

```yaml
# NUC
roles:
  - great-grace

controller:
  mode: primary
```

```yaml
# ECS
roles:
  - great-grace

controller:
  mode: standby
```

Standby 可以提供管理页面和读取已同步的状态，但不能执行配置变更。

故障时，由管理员通过 Tailscale 手动提升备用节点。切换前必须确保原 Primary 已停止写入，或已被可靠隔离；否则手动切换仍可能造成脑裂。

第一期甚至可以只部署一个 Great Grace，通过数据库备份和 Tailscale 实现恢复，不必立即部署 Standby。

### 方案 B：共享数据库 + Lease

所有 Great Grace 都能提供 Web API，但只有持有有效 Lease 的实例可以修改网络状态。

```text
Great Grace A ──┐
                ├── Consistent State Store
Great Grace B ──┘          │
                           └── Leader Lease
```

需要保证写入操作经过一致性存储校验，并通过不断递增的 `leader_epoch`（fencing token）拒绝旧 Leader 的延迟写入或旧配置下发。

不能只靠内存定时器判断租约是否到期。Kubernetes 的控制器 Leader Election 也采用共享 Lease 进行协调。<Cite refs={["turn570663search0","turn570663search4"]}/>

### 方案 C：Raft 共识

如果你将来希望 Great Grace 自身形成分布式控制集群，可以采用 Raft。

三个投票成员的典型部署：

```text
Great Grace A (NUC)      ─┐
Great Grace B (ECS-01)   ─┼─ Raft Consensus
Great Grace C (ECS-02)   ─┘
```

三节点集群需要至少两个成员可用才能提交新的写操作，可以容忍一个成员故障。

**不建议做双节点 Raft 高可用**，因为两个投票成员都要参与多数派才能继续写入；失去任意一个后就无法形成多数派。etcd 官方也建议使用三个或以上的成员。<Cite refs={["turn570663search3","turn570663search5"]}/>

## 四、无论选哪个方案，Client 都应该防止配置倒退

这点我建议第一期就实现。

每次 Server 下发配置，都携带明确的网络身份、权威版本和配置版本：

```yaml
network_id: home-overlay
leader_epoch: 3
revision: 42

node:
  id: pc-01
  address: 10.77.0.10/32
```

Client 需要校验这些版本是否来自当前合法的配置权威，并拒绝旧版本配置。`leader_epoch` 必须由可信的选主机制单调递增，不能由某个 Controller 自行填写。

如果 Server 暂时不可用：

- Client 保留最后一份已验证配置。
- Golden Grace 继续转发已有网络流量。
- 现有 WireGuard Peer 继续通信。
- 配置管理暂时不可用，但不主动拆除 Overlay。

这相当于设计成 **控制面故障不影响已有数据面**。

---

## 五、我的最终建议

对于现在的 `ownspire-grace`，采用：

**V1：Single Primary Great Grace + 可恢复状态 + Client 配置版本控制。**

架构上预留多个 Great Grace 的概念，但不实现选举和集群状态复制。

等真正出现自动故障切换需求时，再升级到有可靠 Lease、Fencing 和一致性存储的多控制节点方案。

这样你可以先把精力投入到更有实际价值的功能：设备加入、WireGuard 组网、Golden Grace 转发、Web 管理和健康检查。

**还可以进一步把 Great Grace 的两个概念拆开：**

- `Great Grace Instance`：运行控制服务的节点，可以有多个。
- `Network Authority`：对某个 Overlay Network 具有最终配置决定权的逻辑实体，同一时刻只有一个有效写入者。

这能让你未来支持多个独立网络，也可以为不同网络指定不同控制节点，而不需要改动 Grace、Golden Grace、Great Grace 这三个角色的基本设计。
