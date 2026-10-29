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

## 使用

全局 `--state-dir` 放在命令之前。每个进程使用独立目录，目录及配置含秘密，请限制访问。

```sh
# 控制主机
./grace --state-dir ./controller init --role great-grace
./grace --state-dir ./controller run
# 另一个终端创建 15 分钟有效、只能消费一次的令牌
./grace --state-dir ./controller token

# 节点（通过可信 HTTPS 反向代理访问控制面）
./grace --state-dir ./node join https://controller.example.com --token TOKEN --name ecs-01

# 控制主机审批；网关命令同时批准节点
./grace --state-dir ./controller nodes list
./grace --state-dir ./controller nodes gateway NODE_ID --endpoint vpn.example.com:51820
./grace --state-dir ./controller nodes approve OTHER_NODE_ID

# 节点先预览目标配置（默认仅同步，不修改系统网络）
./grace --state-dir ./node run --once
./grace --state-dir ./node status
./grace --state-dir ./node doctor
# Linux root，安装 wireguard-tools / iproute2 后
sudo ./grace --state-dir ./node run --apply

# 撤销节点（在线代理下次同步时删除相应 Peer）
./grace --state-dir ./controller nodes revoke NODE_ID
```

本机调试可用 `http://127.0.0.1:8443`。远程必须使用系统信任证书的 HTTPS；客户端禁止重定向。API 只监听 loopback，公网入口由 HTTPS 反向代理提供，勿绕过 TLS。管理员凭据与节点凭据分开，一次性令牌及节点凭据在数据库中存 SHA-256 摘要。WireGuard 私钥仅保存于节点。

网关先由运维启用 IPv4 forwarding、允许 WireGuard UDP 端口和接口内转发。程序检查 forwarding，不改系统 sysctl/firewall。默认网段 `10.77.0.0/24`，不得与已有网络重叠；拒绝使用 Tailscale 的 `100.64.0.0/10`。不修改维护网络接口。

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
