# Technical Specification — mDNS 测绘 CLI（Golang）

长期规格说明：防止实现漂移。与 `evaluation_harness.md`、`test_cases/mock_mdns_responses.json` 保持一致。

---

## 1. 范围与非目标

**范围**

- 命令行工具：输入 CIDR（或可扩展为多个网段）与端口范围，输出 mDNS 发现的资产与服务详情。
- 深度识别：**PTR 枚举 → SRV 定位 → TXT 键值解析**，合并为示例中的 `services` / `device-info` / `answers` 文本形态。

**非目标**

- 不保证替代专业漏洞扫描；不解析非 mDNS 的任意 TCP Banner（除非规格扩展）。
- 多播仅在具备链路本地多播能力的网络环境中可用；规格以逻辑解析正确性为主。

---

## 2. 协议栈与依赖

| 组件 | 要求 |
|------|------|
| 语言 | Go（建议 1.21+） |
| mDNS | `github.com/hashicorp/mdns` 作为默认实现；监听 UDP **5353**，处理查询/响应或与库能力匹配的客户端发现流程 |
| 并发 | 使用 `golang.org/x/sync/errgroup` 或 **带缓冲 worker 的 channel** 限制网段/任务并发，可配置 `-workers` 或等价参数，**禁止**无界 `go func` 扫描 |

实现若需补充 DNS 解析辅助包，须在 README 中列出，且不得破坏 Harness 中的输出契约。

---

## 3. 解析深度（Levels）

| Level | 内容 | 验收 |
|-------|------|------|
| **L1** | PTR：枚举 `_services._dns-sd._udp.local` 及响应中的服务实例 PTR | `answers.PTR` 列表 |
| **L2** | SRV：主机名、端口、优先级/权重；结合 A/AAAA 得 IPv4/IPv6 | 每条服务绑定正确 IP 与端口 |
| **L3** | TXT：按字节串拆分键值对（`=分隔`），合并进服务 Banner；**固件/型号**等须从 TXT 提取 | 与 Golden qdiscover / device-info 一致 |

---

## 4. 输入输出契约

### 4.1 CLI 参数（建议）

- `-cidr`：网段，如 `192.168.1.0/24`（可多值或逗号分隔，实现任选其一并文档化）
- `-ports`：端口范围，如 `1-65535` 或 `445,548,5000`
- `-timeout`：每目标等待时间
- `-workers`：并发上限

### 4.2 输出（文本，示例响应）

以下为**样式契约**（值来自 Golden）：

```text
services:
9/tcp workstation:
Name=slw-nas [24:5e:be:69:a3:13]
IPv4=x.x.x.x
IPv6=fe80::265e:beff:fe69:a313
Hostname=slw-nas.local
TTL=10
5000/tcp http:
Name=slw-nas
IPv4=x.x.x.x
IPv6=fe80::265e:beff:fe69:a313
Hostname=slw-nas.local
TTL=10
path=/
445/tcp smb:
Name=slw-nas
IPv4=x.x.x.x
IPv6=fe80::265e:beff:fe69:a313
Hostname=slw-nas.local
TTL=10
5000/tcp qdiscover:
Name=slw-nas
IPv4=x.x.x.x
IPv6=fe80::265e:beff:fe69:a313
Hostname=slw-nas.local
TTL=10
accessType=https,accessPort=86,model=TS-X64,displayModel=TS-464C,fwVer=5.2.9,fwBuildNum=20260214
device-info:
Name=slw-nas(AFP)
IPv4=x.x.x.x
IPv6=fe80::265e:beff:fe69:a313
Hostname=slw-nas.local
TTL=10
model=Xserve
548/tcp afpovertcp:
Name=slw-nas(AFP)
IPv4=x.x.x.x
IPv6=fe80::265e:beff:fe69:a313
Hostname=slw-nas.local
TTL=10
answers:
PTR:
_workstation._tcp.local
_http._tcp.local
_smb._tcp.local
_qdiscover._tcp.local
_device-info._tcp.local
_afpovertcp._tcp.local
```

**说明**

- `path=/` 等来自 TXT 的键可单独成行或并入 Banner 行；**qdiscover 行**必须体现完整键值深度。
- `device-info` 为逻辑分组（可与 `_device-info._tcp` 实例对应）。

---

## 5. 数据模型（`internal/model/asset.go`）

使用 **Go struct**（非 Pydantic），字段须覆盖：资产级 IPv4/IPv6/Hostname/TTL、服务级 Port/Kind/Name/TXT 键值、聚合的 PTR 列表。具体字段名在实现阶段固化，变更须同步 Harness。

---

## 6. 错误处理

- 超时、无响应：跳过，不崩溃。
- 部分解析失败：尽可能保留已解析字段；严重错误记录到 stderr，退出码约定为 `0`（仅测绘）或 `1`（参数错误），在 README 写明。

---

## 7. 修订记录

| 版本 | 日期 | 说明 |
|------|------|------|
| 0.1 | 2026-04-08 | 初稿 |
