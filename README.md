# ownspire-grace

基于 WireGuard 的个人 Overlay 网络。`grace/` 为 Go 单二进制，`ui/` 为控制界面占位。

## 角色与边界

- Great Grace：单一配置权威，SQLite 节点登记、IPAM、审批、配置 API。
- Grace：主动拉取本机配置，上报心跳，保留最后一次配置。
- Golden Grace：经管理员授权的 Grace，承担单 Hub 转发。

V1 不包含多控制器选主、状态复制、自动故障切换、NAT、子网网关或出口网关。控制面可以运行于 macOS/Linux；自动应用 WireGuard 仅支持 Linux。Great Grace 当前单独运行，控制主机要接入 Overlay 可使用另一个 state-dir 运行普通节点。

## 编译

```sh
cd grace
go mod download
go test ./...
go build -o grace .
```

## 节点怎么连在一起

控制面和数据面分开。Great Grace 不下发流量，只发配置。V1 只有一个 Hub，普通节点之间不直连，流量都经 Golden Grace 转发。

```text
Great Grace（控制权威，不进 Overlay）
    |  HTTPS：登记、审批、下发配置、接收心跳
    |
    +---- Golden Grace（唯一 Hub，监听公网 UDP）
    |         ^
    |         |  WireGuard：普通节点主动连 Hub 的 endpoint
    |         |  Hub 为每个已批准节点保留一个 Peer
    |
    +---- Grace（普通节点，数据面只与 Hub 建一条隧道）
```

| 角色 | 怎么产生 | 数据面拿到什么 |
| --- | --- | --- |
| Great Grace | `init --role great-grace`，单独一个 state-dir | 不加入 Overlay。API 只监听 loopback |
| Golden Grace | 与普通节点一样先 `join`，再由管理员 `nodes gateway` 提升 | 监听 endpoint 里的 UDP 端口；Peer 是其余已批准节点，AllowedIPs 为各自 `/32`，没有 Endpoint（由对方连入） |
| Grace | `join` 后等待 `nodes approve` | 只有一个 Peer：Hub 的公钥、公网 Endpoint、Keepalive 25 秒，AllowedIPs 为整个 Overlay 网段 |

`join` 写入的角色一律是 `grace`。Golden Grace 不是另一种 `init` 角色，只是数据库里 `gateway=true` 的那个已批准节点。V1 同时只允许一个网关。未批准节点拉不到配置；已批准的普通节点在网关尚未指定时也会被拒绝。

控制主机本身不在 Overlay 里。要让它也上网，用另一个 state-dir 再跑一个普通 Grace。

## 操作流程

全局 `--state-dir` 放在命令之前。每个进程用独立目录；目录和配置含秘密，限制访问。WireGuard 私钥只留在节点本机。一次性令牌 15 分钟有效、只能消费一次，令牌和节点凭据在库里只存 SHA-256。

远程节点必须通过系统信任证书的 HTTPS 访问控制面，客户端不跟随重定向。本机调试可用 `http://127.0.0.1:8443`。公网入口由 HTTPS 反向代理提供，不要把 API 直接暴露出去。

默认网段 `10.94.1.0/24`，不得与已有网络重叠，也拒绝 Tailscale 的 `100.64.0.0/10`。

### 1. 启动 Great Grace

在控制主机上：

```sh
cd grace
./grace --state-dir ./controller init --role great-grace
./grace --state-dir ./controller run
```

`init` 只接受 `great-grace`。可选 `--cidr 10.94.1.0/24`（规范 IPv4，`/16` 到 `/30`）和 `--listen 127.0.0.1:8443`（必须是 loopback）。管理员令牌写在该目录的 `config.yaml`。此进程保持运行。

需要远程接入时，在前面加 HTTPS 反向代理，把 `https://controller.example.com` 转到上述 loopback 端口。

### 2. 先准备 Hub 主机

在即将成为 Golden Grace 的 Linux 主机上，由运维打开 IPv4 转发、放行 WireGuard UDP，并允许该接口转发。程序只检查 `net.ipv4.ip_forward=1`，不改 sysctl 或防火墙。未打开转发时，`--apply` 会失败。

记下对普通节点可达的地址，形如 `vpn.example.com:51820`。端口会成为 Hub 的 `ListenPort`。

### 3. 登记并提升 Golden Grace

控制主机发令牌，Hub 主机加入，控制主机再把它标成网关。`gateway` 同时完成批准。

```sh
# 控制主机，复制输出里的 token
./grace --state-dir ./controller token

# Hub 主机；打印 node_id，此时尚未批准
./grace --state-dir ./hub join https://controller.example.com --token TOKEN --name hub-01

# 控制主机
./grace --state-dir ./controller nodes list
./grace --state-dir ./controller nodes gateway NODE_ID --endpoint vpn.example.com:51820
```

### 4. 登记普通 Grace

每台机器重复：新令牌、独立 state-dir、`join`，然后在控制主机上只批准、不标网关。

```sh
./grace --state-dir ./controller token

# 普通节点
./grace --state-dir ./node join https://controller.example.com --token TOKEN --name ecs-01

# 控制主机
./grace --state-dir ./controller nodes approve NODE_ID
```

可以先 `join` 再批准。节点在批准且 Hub 已存在之前，`run` 同步会失败并保留本机已有配置。

### 5. 各节点拉配置并接上 WireGuard

Hub 和每台普通节点都要跑。默认只同步，不改系统网络。先预览，确认后再在 Linux 上以 root 应用。需要已安装 `wireguard-tools` 和 `iproute2`。

```sh
./grace --state-dir ./hub doctor
./grace --state-dir ./hub run --once
./grace --state-dir ./hub status

sudo ./grace --state-dir ./hub run --apply
```

普通节点把 `./hub` 换成自己的 state-dir。`run` 不加 `--once` 时每 10 秒重拉配置。Hub 的 status 里应出现其余已批准节点；普通节点的 status 里应只有 Hub 一个 Peer，且 Endpoint 为第 3 步的地址。

此后新批准的节点会在下一轮同步进入 Hub 的 Peer 列表；普通节点不用改配置，仍只连 Hub。

### 6. 撤销

```sh
./grace --state-dir ./controller nodes revoke NODE_ID
```

在线节点下次同步时删掉该 Peer。离线节点上已有的 WireGuard 会话不会立刻断开。

## API（供未来 UI 使用）

所有 `/v1/admin/*` 请求使用 `Authorization: Bearer <config.yaml 中的 admin_token>`。

| 方法 | 路径 | 功能 |
| --- | --- | --- |
| POST | /v1/admin/tokens | 创建一次性令牌 |
| GET | /v1/admin/nodes | 节点及最后心跳 |
| PUT | /v1/admin/nodes/{id} | 完整设置 approved、gateway、endpoint |
| POST | /v1/join | token、name、public_key 换取节点身份 |
| GET | /v1/config | 用节点 Bearer 获取本机期望配置 |
| POST | /v1/heartbeat | 用节点 Bearer 上报 report |
| GET | /healthz | 进程存活 |

## 恢复与当前限制

- 网络身份持久化，V1 epoch 固定为 1；节点拒绝不同网络、不同 epoch 或倒退 revision。不要复制配置启动第二个控制权威。
- 相同 state-dir 的 run 使用排他进程锁。数据库变更事务化；令牌消费与注册在同一事务。
- 备份时停止控制进程并复制完整 controller 目录；恢复后保留网络身份和凭据。不要直接仅复制正在写入的 SQLite 主文件。
- 控制器不可达不会拆除已有 WireGuard 接口；节点每 10 秒重试。节点撤销无法立即终止离线节点间的现有连接，依赖其他在线节点删除该 Peer。
- 已有接口使用 wg syncconf 更新；同步失败尝试恢复 Peer 配置。完整配置另存 `.previous`。系统路由操作和首次 wg-quick up 的失败不提供完整事务回滚，应检查日志并人工恢复；请先在测试节点验证。
- 当前心跳仅报告同步版本和是否应用；尚未实现 WireGuard handshake / ping 主动健康探测。
- status 展示最近一次目标配置；applied.json 记录最近应用版本。配置密钥和默认接口名在同一个节点生命周期内保持不变；切换网关角色建议重建接口，以清理旧 wg-quick 路由。
