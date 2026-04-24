# mDNS 资产探测 CLI 架构与逻辑设计文档

## 1. 概述 (Overview)
本程序是一个使用 Golang 开发的命令行界面 (CLI) 工具，用于在指定的 IP 网段和端口范围内进行资产探测。核心能力是基于 mDNS (Multicast DNS) 协议，深度识别和解析网络资产信息，包括 IP、端口、主机名以及各种服务类型的详细 Banner 数据（如 HTTP、SMB、AFP、QDiscover 等）。

## 2. 核心架构设计 (Architecture Design)
程序采用模块化架构，分为以下几个核心模块：
1.  **CLI 交互模块 (CLI Interface)**: 负责解析用户输入的命令行参数（IP 网段、端口范围、并发数、超时时间等）。
2.  **调度与并发控制模块 (Scheduler & Concurrency Manager)**: 采用生产者-消费者模型（Worker Pool），根据指定的并发数，分配 IP 和端口的探测任务。
3.  **网络探测模块 (Network Prober)**:
    *   构建和发送 mDNS 探测报文（支持标准组播，或针对目标 IP 指定端口的单播 mDNS 请求）。
    *   监听并接收响应报文。
4.  **协议解析与 Banner 提取模块 (Protocol Parser & Banner Extractor)**: 核心业务逻辑，负责解析 mDNS 响应中的各类资源记录 (PTR, SRV, TXT, A, AAAA)，提取深度 Banner 信息（如设备型号、固件版本、服务名称等）。
5.  **数据聚合与输出格式化模块 (Aggregator & Formatter)**: 将同一 IP 的多条记录聚合，并格式化为要求的层级输出样式。

## 3. 核心处理逻辑与流程 (Logical Flow)
### 3.1 输入解析与任务生成
*   **IP 网段解析**: 使用 CIDR 格式解析工具（如 `net` 标准库），将 `192.168.1.0/24` 等网段展开为具体的 IP 列表。
*   **端口范围解析**: 将 `1-65535` 展开为端口列表。将目标 IP 与目标端口组合成扫描目标。
*   **任务分发**: 将生成的 `(IP, Port)` 组合放入 Task Channel 中供 Worker 消费。

### 3.2 探测与通信机制
*   **并发控制**: 启动 N 个 Goroutine (Worker Pool) 从 Task Channel 消费任务。
*   **探测包构造**: 构建标准的 DNS 协议查询包（mDNS 基于 DNS 协议），通常查询 `_services._dns-sd._udp.local` 以发现所有服务，或直接请求特定的服务类型。
*   **网络 I/O**: 发送 UDP 探测包至目标 IP 和端口，设置读写超时机制以防阻塞，随后接收并缓存响应报文。

### 3.3 深度解析逻辑 (Deep Banner Extraction)
mDNS 响应通常包含多种资源记录 (Resource Records, RR)，需进行深度关联解析：
*   **PTR 记录 (Pointer)**: 获取服务实例名称（如 `_http._tcp.local` -> `slw-nas._http._tcp.local`）。
*   **SRV 记录 (Service)**: 从服务实例获取目标主机的真实 **端口 (Port)** 和 **主机名 (Hostname)**（如 `slw-nas.local`，暴露在 `5000` 端口）。
*   **TXT 记录 (Text)**: 提取深度 **Banner 信息**。例如 `qdiscover` 服务中提取 `accessType=https,model=TS-X64,fwVer=5.2.9` 等键值对；从 `device-info` 提取 `model=Xserve`。
*   **A / AAAA 记录**: 将主机名解析为具体的 **IPv4** 和 **IPv6** 地址。

解析模块需将上述记录根据实例名称相互关联，组合成一个完整的服务实体对象。

### 3.4 数据聚合与输出
*   **聚合**: 以 IP 和服务名称为 Key，将零散的解析结果聚合成完整的结构体：
    ```go
    type AssetInfo struct {
        IP          string
        Port        int
        Protocol    string // tcp/udp
        ServiceType string // http, smb, qdiscover, afpovertcp, workstation
        Name        string // slw-nas
        IPv4        string
        IPv6        string
        Hostname    string // slw-nas.local
        TTL         uint32
        BannerInfo  map[string]string // TXT 记录中的键值对
    }
    ```
*   **格式化**: 实现一个输出渲染器，将聚合后的服务和解答(answers)按照示例要求的文本格式（如缩进、指定字段换行排列）输出至终端或文件中。

## 4. 技术栈与依赖库建议 (Tech Stack & Libraries)
*   **CLI 框架**: `github.com/spf13/cobra` (提供强大的命令行参数解析)
*   **DNS/mDNS 协议解析**: `github.com/miekg/dns` (Go 语言中最成熟的 DNS 库，用于构造查询和深度解析 RR 记录)
*   **并发控制**: Golang 原生 `goroutine`, `channel`, `context.Context` (超时控制), `sync.WaitGroup`

## 5. 异常处理与稳定性 (Error Handling & Reliability)
1.  **超时控制 (Timeout)**: 网络扫描必须有严格的 Context Timeout 机制，防止 Goroutine 泄露和资源枯竭。
2.  **资源限制 (Rate Limiting)**: 引入 Token Bucket 等限流算法控制发包速率，避免网络拥塞或触发安全防护。
3.  **异常包容错**: 对格式不规范、截断的 DNS/mDNS 响应包进行容错和丢弃处理，严防空指针引发的 panic。
