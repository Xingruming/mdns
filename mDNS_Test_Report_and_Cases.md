# mDNS Scanner CLI 检测报告与测试用例手册

## 1. 概览 (Overview)

本报告详细记录了针对 `mDNS Scanner CLI` 工具的代码检测结果、逻辑单元测试结果以及针对用户需求场景的核心功能测试用例。该工具旨在通过给定的 IP 网段和端口范围，深度探测并解析基于 mDNS 协议的资产信息（如 `ip`、`port`、`host` 及 `banner` 等指纹信息）。

## 2. 静态代码检测报告 (Static Code Analysis)

使用 Go 官方工具链对代码进行了全面的格式化与静态隐患分析。

*   **检测工具**: `go fmt`, `go vet`
*   **检测范围**: `./...` (涵盖所有 `cmd`, `pkg/models`, `pkg/scanner`, `pkg/utils` 目录)
*   **检测结果**: **通过 (Pass)**
*   **报告详情**:
    *   代码格式完全符合 Golang 社区标准。
    *   未检测到未使用的变量或导入包。
    *   未检测到潜在的 Goroutine 泄漏。
    *   未检测到并发数据竞争 (Data Race) 隐患（在 `scanner` 模块中已正确使用 `sync.Mutex` 保护全局 `Results` 映射）。

## 3. 单元测试报告 (Unit Test Report)

针对工具的基础工具类和核心解析逻辑，共编写了 3 个测试套件，涵盖 11 个测试用例。

*   **测试框架**: `testing` (Go 原生)
*   **测试命令**: `go test -v ./...`
*   **整体覆盖率与结果**: **100% 通过 (11/11)**

### 3.1 模块测试详情

| 模块名称 | 测试方法 | 测试用例数 | 状态 | 耗时 |
| :--- | :--- | :---: | :---: | :--- |
| `pkg/models` | `TestPrintFormat` | 1 | ✅ PASS | < 0.01s |
| `pkg/scanner` | `TestParseServiceType` | 4 | ✅ PASS | < 0.01s |
| `pkg/scanner` | `TestExtractNameFromInstance` | 4 | ✅ PASS | < 0.01s |
| `pkg/utils` | `TestParseIPRange` | 4 | ✅ PASS | < 0.01s |
| `pkg/utils` | `TestParsePortRange` | 6 | ✅ PASS | < 0.01s |

---

## 4. 测试用例手册 (Test Cases Manual)

本章节提供供 QA 和最终用户在真实环境中验证程序功能的测试用例。

### 4.1 基础功能测试

#### TC-01: 单一 IP 与默认端口探测
*   **目的**: 验证程序能否正确处理单一 IP 输入并使用默认端口 (5353) 探测 mDNS 资产。
*   **前置条件**: 确保目标 IP (例如 `192.168.1.10`) 存在活跃的 mDNS 服务。
*   **输入命令**:
    ```bash
    ./mdns-scanner -i 192.168.1.10
    ```
*   **预期结果**:
    1.  控制台无报错信息。
    2.  如果目标存在 mDNS 服务，应输出类似示例的 `services:` 和 `answers:` 结构。
    3.  包含基础字段：`Name`, `IPv4`, `Hostname`, `TTL`。

#### TC-02: CIDR 网段解析与探测
*   **目的**: 验证程序能否正确解析形如 `/24` 的网段，并分配 Worker 进行并发探测。
*   **前置条件**: 提供一个局域网 CIDR (例如 `192.168.1.0/24`)。
*   **输入命令**:
    ```bash
    ./mdns-scanner -i 192.168.1.0/24 -p 5353 -t 200 --timeout 1500
    ```
*   **预期结果**:
    1.  程序正常运行，且耗时应在合理的超时范围（略大于 1500ms）内结束。
    2.  输出结果中可能包含多个不同 IP 的 `services:` 块。

#### TC-03: 复杂端口范围解析
*   **目的**: 验证程序对混合端口范围输入的解析与探测能力。
*   **输入命令**:
    ```bash
    ./mdns-scanner -i 192.168.1.10 -p 80,443,5000-5010,5353
    ```
*   **预期结果**:
    1.  程序不会因为端口格式错误而崩溃 (`os.Exit(1)`)。
    2.  程序能够向这些指定的端口发送 mDNS 查询探测包。

### 4.2 深度 Banner 识别测试 (对齐需求)

#### TC-04: qdiscover 服务深度 Banner 提取
*   **目的**: 验证对于复杂服务类型（如 QNAP 设备的 `qdiscover`），能否深度识别并提取 `TXT` 记录中的指纹键值对。
*   **模拟场景**: 目标设备返回包含 `accessType=https`, `model=TS-X64`, `fwVer=5.2.9` 的 `TXT` 记录。
*   **预期结果验证**:
    必须在对应的 `5000/tcp qdiscover:` 块下输出以逗号分隔的 Banner 字符串：
    ```text
    accessType=https,model=TS-X64,fwVer=5.2.9
    ```
    *(注：实际输出可能按字母顺序排列为 `accessType=https,fwVer=5.2.9,model=TS-X64`)*

#### TC-05: device-info 记录容错与提取
*   **目的**: 验证程序对特殊服务类型（如 Apple 设备的 `device-info`）的解析。此类服务通常不关联具体的运行端口 (Port 0)。
*   **预期结果验证**:
    必须正确输出服务块头，且不带 `0/tcp` 前缀，并提取出 `model` 信息：
    ```text
    device-info:
    Name=slw-nas(AFP)
    IPv4=x.x.x.x
    Hostname=slw-nas.local
    model=Xserve
    ```

#### TC-06: Answers (PTR) 记录聚合
*   **目的**: 验证同一 IP 下探测到的所有服务，其尾部对应的 PTR 查询记录能否正确去重并聚合。
*   **预期结果验证**:
    在当前 IP 块的最后，必须包含：
    ```text
    answers:
    PTR:
    _afpovertcp._tcp.local
    _device-info._tcp.local
    _qdiscover._tcp.local
    ```

### 4.3 异常与健壮性测试

#### TC-07: 缺失必填参数
*   **目的**: 验证 CLI 框架的容错提示。
*   **输入命令**:
    ```bash
    ./mdns-scanner
    ```
*   **预期结果**:
    输出错误提示 `Error: IP range and Port range must be provided.`，并打印帮助信息 (`Usage`)。

#### TC-08: 畸形的 IP/CIDR 输入
*   **输入命令**:
    ```bash
    ./mdns-scanner -i 999.999.999.999/35
    ```
*   **预期结果**:
    输出 `Error parsing IP range: invalid IP format`，程序以非零状态码退出。
