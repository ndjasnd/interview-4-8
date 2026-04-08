# Evaluation Harness — mDNS 网站测绘 CLI

本文档定义**什么叫成功**：在写实现代码之前，先固定输入集、Golden Answers 与评分规则。实现与重构均以通过本 Harness 为准。

---

## 1. 目标能力（Success Criteria）

CLI 接受 **IP/CIDR 网段** 与 **端口范围**，在指定范围内发现 **mDNS（Multicast DNS）** 暴露的资产，输出至少包含：

| 字段维度 | 最低要求 |
|---------|---------|
| 网络标识 | IPv4、IPv6（若存在） |
| 服务 | 端口、协议语义（如 `_http._tcp` 映射为 `http`）、实例名（Name） |
| 主机 | Hostname（如 `*.local`）、可选 MAC/设备名片段 |
| Banner 深度 | 不仅限于「有 TXT」，须从 TXT 中解析出**键值对**，并合并进可读的 `banner`/服务详情；深度须达到下文 Golden 示例（含 `model`、`fwVer`、`accessType` 等） |
| 枚举完整性 | `answers` 中列出与本资产相关的 **PTR** 服务类型域名（如 `_qdiscover._tcp.local`） |

输出**文本样式**须与 `technical_spec.md` 中的「示例响应」章节对齐（字段名、缩进、`services:` / `device-info:` / `answers:` 结构）。

---

## 2. 输入集定义（Input Set）

### 2.1 固定 Harness 输入（离线）

| ID | 说明 | 用途 |
|----|------|------|
| `mock_mdns_responses.json` | 解码后的逻辑记录（PTR/SRV/TXT/A/AAAA 等） | 单元测试与 CI，不依赖真实网络 |
| `tests/fixtures/*.pcapng`（可选后续补充） | 真实抓包 | 解析回归、与库行为对齐 |

### 2.2 集成/手测输入（在线，非 CI 必需）

| ID | 说明 | 用途 |
|----|------|------|
| `LAB_SUBNET` | 实验网段，已知存在 mDNS 设备 | 验收扫描路径与并发 |
| `LAB_PORTS` | 如 `1-65535` 或设备常用端口子集 | 验证端口过滤 |

**约束**：Harness 的**必过项**以离线 JSON + 单元测试为准；在线环境仅作补充说明。

---

## 3. Golden Answers（期望输出）

以下 Golden 针对**同一逻辑设备**（代号 `slw-nas`），用于校验解析深度与输出结构。IP 在测试中用占位符 `x.x.x.x` 或与 JSON 内一致的可预测地址。

### 3.1 服务级 Golden（节选）

- **9/tcp workstation**  
  - `Name` 含 `slw-nas` 与 MAC 形态 `[24:5e:be:69:a3:13]`  
  - `Hostname=slw-nas.local`，`TTL=10`  
  - `IPv4` / `IPv6` 与资产一致  

- **5000/tcp http**  
  - `Name=slw-nas`，TXT 中至少 `path=/`（或等价键值写入 Banner 行）  

- **445/tcp smb**  
  - 基础字段同上，服务类型 `_smb._tcp`  

- **5000/tcp qdiscover**（深度 Banner）  
  - TXT 解析后须**同时**包含以下键（允许顺序不同）：  
    `accessType=https`，`accessPort=86`，`model=TS-X64`，`displayModel=TS-464C`，`fwVer=5.2.9`，`fwBuildNum=20260214`  
  - 合并为一行或多行时，须保留**键=值**可读形式，且可被测试用正则或键存在性断言。  

- **device-info**（逻辑块）  
  - `Name=slw-nas(AFP)`，`model=Xserve`（来自 TXT 或子服务）  

- **548/tcp afpovertcp**  
  - `Name=slw-nas(AFP)`  

### 3.2 answers 段 Golden

`answers` → `PTR:` 下列字符串**集合**须与 Golden 一致（顺序可约定为字典序以稳定对比）：

- `_workstation._tcp.local`
- `_http._tcp.local`
- `_smb._tcp.local`
- `_qdiscover._tcp.local`
- `_device-info._tcp.local`
- `_afpovertcp._tcp.local`

### 3.3 匹配规则

- **IP/端口**：与模拟数据或 Golden 中声明的一致；端口范围过滤时，仅保留范围内服务。  
- **深度**：对 `_qdiscover._tcp` 的 TXT，缺失任一上述关键键则视为 Harness **失败**。  
- **稳定性**：同一输入运行多次，输出集合一致（可排序后对比）。

---

## 4. 评分标准（Scoring）

| 维度 | 权重 | 判定 |
|------|------|------|
| **准确率** | 高 | IP、端口、服务类型与 Golden 一致；误报在空输入下为 0 |
| **深度** | 高 | Banner/TXT 含 `model`、`fwVer`、`accessType` 等（见 3.1 qdiscover） |
| **鲁棒性** | 中 | 非 mDNS、畸形包、超时：不 panic，可记录 skip/计数，进程退出码 0（或文档约定） |
| **完备性** | 中 | `answers.PTR` 列表完整；`services` 覆盖 Golden 中的条目 |

**通过线**：离线单元测试全部通过 + Golden 关键断言通过（见 `tests/` 实现）。

---

## 5. 与仓库文件的对应关系

| 文件 | 作用 |
|------|------|
| `test_cases/mock_mdns_responses.json` | 输入桩：逻辑记录 |
| `internal/model/asset.go` | 单一事实来源：字段与序列化约束（Go struct + tag，非 Pydantic，但语义等价） |
| `tests/*_test.go` | 加载 JSON → 调解析与格式化 → `assertGolden` |

---

## 6. 修订记录

| 版本 | 日期 | 说明 |
|------|------|------|
| 0.1 | 2026-04-08 | 初稿，与 technical_spec、mock JSON 同步 |
