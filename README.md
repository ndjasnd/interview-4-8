# mdns-survey

基于 Go 的 **mDNS（Multicast DNS）测绘 CLI**：对本地链路常见服务类型发起查询，按主机合并 **PTR / SRV / TXT**，输出结构化文本（含深度 TXT/Banner）。支持 **离线 Harness** 与 **实网扫描** 两种模式。

## 依赖

- Go **1.22+**
- 实网模式依赖本机 UDP **5353** 多播/单播能力（防火墙需放行）

## 构建

```bash
go build -o mdns-survey ./cmd/mdns-survey
```

## 用法

### 离线（无网络）

使用仓库内逻辑 JSON，验证输出与 `evaluation_harness.md` 中的 Golden 一致：

```bash
go run ./cmd/mdns-survey -mock-json=test_cases/mock_mdns_responses.json
```

### 实网扫描

在能收到 mDNS 多播的网段上运行；`-cidr`、`-ports` 为空时表示**不做该项过滤**。

```bash
go run ./cmd/mdns-survey -cidr=192.168.0.0/16 -ports=1-65535 -timeout=2s -workers=8
```

| 参数 | 说明 |
|------|------|
| `-mock-json` | 离线加载 `test_cases` 风格 JSON，不访问网络 |
| `-cidr` | 逗号分隔 CIDR，如 `192.168.0.0/16,fe80::/64`；空=不按网段过滤 |
| `-ports` | `1-65535` 或 `80,443,5000`；空=不按端口过滤 |
| `-timeout` | **每个服务类型**一次 mDNS 查询的超时（默认 `1500ms`） |
| `-workers` | 并发查询上限，内部使用 `errgroup.SetLimit`（默认 `8`） |

## 输出说明

- 单台主机聚合为一块：`services:`、`answers:` / `PTR:` 列表。
- TXT 键值会展开为 Banner 行（如 `_qdiscover._tcp` 的 `model`、`fwVer` 等），格式见 `technical_spec.md`。
- 多台主机之间以**空行**分隔。

## 测试

```bash
go test ./...
```

Harness 数据：`test_cases/mock_mdns_responses.json`。评估准则：`evaluation_harness.md`。

## 仓库文档索引

| 文件 | 内容 |
|------|------|
| `evaluation_harness.md` | Golden 与评分标准 |
| `technical_spec.md` | 协议分层、CLI 约定、输出样例 |
| `.cursorrules` | Harness First 开发约束 |

## 限制说明

1. **mDNS 仅在二层广播域内有效**，无法像传统端口扫描那样对任意远程网段「发包测绘」；`-cidr` 用于对**已收到的结果**做过滤。
2. 底层使用 `github.com/hashicorp/mdns`：其 `ServiceEntry` 在 **IP、端口、TXT 齐全** 后才视为完整并投递，**无 TXT 的实例可能不会出现**。
3. 服务类型列表见 `internal/scan/services.go` 中的 `DefaultServiceTypes`，可按环境扩展。

## 许可证

见各依赖库许可证；本项目代码若单独发布请自行补充 LICENSE。
