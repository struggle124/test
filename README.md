## mdnscan 使用说明（mDNS 资产测绘 CLI）

本文档说明如何在本地编译、运行和使用基于 Golang 实现的 mDNS 网站测绘 CLI 工具 `mdnscan`。工具主要能力是：**输入 IP 网段（CIDR）和端口范围，输出该范围内 mDNS 协议资产的信息（包括 ip、port、hostname 以及深度解析的 banner）**，结果以 JSON 形式输出，便于后续程序处理。

---

### 一、环境准备

- **操作系统**：Windows / Linux / macOS（示例以 Windows + PowerShell 为主）
- **Golang**：建议 Go 1.20+ 且已加入 `PATH`
- **网络要求**：本机所在网卡需能访问局域网中的 mDNS 设备（使用 IPv4 `224.0.0.251:5353` 或 IPv6 `ff02::fb:5353`）

> 若访问 `proxy.golang.org` 缓慢或失败，可配置国内 GOPROXY：
>
> ```powershell
> go env -w GOPROXY=https://goproxy.cn,direct
> ```

---

### 二、目录结构示例

假设源码位于 `d:\code\test\mdnscan`，目录结构如下：

```text
d:\code\test
  ├─ README.md           # 本文档
  └─ mdnscan
      ├─ go.mod
      └─ cmd
          └─ mdnscan
              └─ main.go
```

---

### 三、编译步骤

1. 打开 PowerShell，进入项目目录：

   ```powershell
   cd d:\code\test\mdnscan
   ```

2. （可选）配置 GOPROXY（如果依赖下载失败）：

   ```powershell
   go env -w GOPROXY=https://goproxy.cn,direct
   ```

3. 拉取依赖并整理 `go.mod`：

   ```powershell
   go mod tidy
   ```

4. 编译生成可执行文件：

   ```powershell
   go build -o mdnscan.exe .\cmd\mdnscan
   ```

5. 编译成功后，将在当前目录生成：

   ```text
   d:\code\test\mdnscan\mdnscan.exe
   ```

---

### 四、命令行参数说明

`mdnscan` 是一个单命令 CLI 工具，基础用法：

```powershell
.\mdnscan.exe [FLAGS]
```

主要参数（FLAGS）如下：

- **`--cidr`**（必选）  
  - **含义**：待扫描的 IP 网段（CIDR），支持多个，逗号分隔。  
  - **示例**：`--cidr 192.168.0.0/24,192.168.1.0/24`

- **`--ports`**  
  - **含义**：端口列表或端口范围，用于对 mDNS 返回的服务端口进行过滤。  
  - **格式**：  
    - 单个端口：`80`  
    - 多个端口：`80,443,5000`  
    - 端口段：`8000-8100`  
    - 混合：`9,445,5000-5010`  
  - **示例**：`--ports 9,445,5000,548`

- **`--iface`**  
  - **含义**：指定使用的网络接口名称（网卡）。  
  - **缺省行为**：自动选择第一个 “up 且非 loopback” 的网卡。  
  - **示例**：`--iface Ethernet` 或 `--iface eth0`

- **`--timeout`**  
  - **含义**：单次 mDNS 查询/监听的最大持续时间。  
  - **默认值**：`10s`  
  - **建议**：局域网设备较多时可适当增加，如 `--timeout 20s`。

- **`--concurrency`**  
  - **含义**：并发扫描 worker 数（当前实现主要为保留参数，后续用于多网卡/多 CIDR 并发）。  
  - **默认值**：`4`

- **`--service`**  
  - **含义**：要查询的 mDNS service type 列表（**不带 `.local` 后缀**）。  
  - **默认值**：
    - `_workstation._tcp`
    - `_http._tcp`
    - `_smb._tcp`
    - `_qdiscover._tcp`
    - `_device-info._tcp`
    - `_afpovertcp._tcp`
  - **示例**：只扫描 HTTP 服务：`--service _http._tcp`

- **`--json-out`**  
  - **含义**：将扫描结果以 JSON 格式输出到指定文件；若不指定，则打印到标准输出（控制台）。  
  - **示例**：`--json-out mdns_assets.json`

- **`--log-level`**  
  - **含义**：日志级别（预留，当前实现主要用于占位）。  
  - **可选值**：`debug`, `info`, `warn`, `error`  
  - **默认值**：`info`

- **`--help` / `-h`**  
  - 显示帮助信息和所有参数说明。

- **`--version`**  
  - 显示版本号和构建时间（如果在构建时通过 `-ldflags` 注入）。

---

### 五、基础用法示例

#### 1. 查看帮助

```powershell
cd d:\code\test\mdnscan
.\mdnscan.exe --help
```

你应该能看到所有参数列表及说明。

#### 2. 查看版本

```powershell
.\mdnscan.exe --version
```

若未通过 `-ldflags` 注入，默认版本为 `v0.1.0`。

#### 3. 扫描典型局域网网段并输出为 JSON 文件

假设你的设备在 `192.168.0.0/16` 网段，关心端口为 `9, 445, 5000, 548`：

```powershell
cd d:\code\test\mdnscan

.\mdnscan.exe `
  --cidr 192.168.0.0/16 `
  --ports 9,445,5000,548 `
  --timeout 15s `
  --json-out mdns_assets.json
```

执行完成后，将在当前目录生成 `mdns_assets.json`，内容类似：

```json
[
  {
    "ip": "192.168.x.x",
    "port": 5000,
    "hostname": "slw-nas.local.",
    "service_type": "_http._tcp.local.",
    "instance": "slw-nas",
    "ttl": 10,
    "banner": {
      "accessType": "https",
      "accessPort": "86",
      "model": "TS-X64",
      "displayModel": "TS-464C",
      "fwVer": "5.2.9",
      "fwBuildNum": "20260214"
    },
    "raw_txt": [
      "accessType=https",
      "accessPort=86",
      "model=TS-X64",
      "displayModel=TS-464C",
      "fwVer=5.2.9",
      "fwBuildNum=20260214"
    ]
  }
]
```

> 其中 `banner` 字段即为对 mDNS TXT 记录的深度解析（key=value），能达到你需求示例中的识别深度。

#### 4. 指定网卡扫描

在多网卡 / VPN / 虚拟网卡环境中，建议显式指定真实网卡名称：

```powershell
.\mdnscan.exe `
  --cidr 192.168.1.0/24 `
  --ports 9,445,5000,548 `
  --iface "Ethernet" `
  --timeout 15s `
  --json-out mdns_assets_eth.json
```

网卡名称可以通过 `Get-NetAdapter`（Windows）或 `ip link`（Linux）查看。

---

### 六、输出字段说明

当前版本每条记录为一个 `MDNSRecord`，字段说明如下：

- **`ip`**：设备的 IP 地址（优先 IPv4，若无则使用 IPv6）
- **`port`**：mDNS 返回的服务端口（用于匹配你指定的端口范围）
- **`hostname`**：主机名，一般为 `xxx.local.` 形式
- **`service_type`**：mDNS 服务类型，例如 `_http._tcp.local.`、`_workstation._tcp.local.` 等
- **`instance`**：服务实例名称（例如 `slw-nas`）
- **`ttl`**：mDNS 记录的 TTL（单位秒）
- **`banner`**：对 TXT 记录的深度解析结果：
  - 若 TXT 为 `key=value` 形式，则解析为 `"key": "value"`
  - 若 TXT 不含 `=`，则使用 `txtN` 作为 key，例如 `"txt0": "something"`
- **`raw_txt`**：原始 TXT 字符串数组，用于调试或更高级别的指纹识别

后续可以在此基础上增加“资产层”（按设备聚合多个服务），并提取诸如 `vendor`、`model`、`firmware_version` 等更高层指纹信息。

---

### 七、常见问题与排查建议

- **1. `go get` / `go mod tidy` 失败，提示无法访问 `proxy.golang.org`**
  - 尝试设置 GOPROXY：
    ```powershell
    go env -w GOPROXY=https://goproxy.cn,direct
    ```
  - 然后重新执行：
    ```powershell
    go mod tidy
    ```

- **2. 扫描结果为空数组 `[]`**
  - 确认局域网中存在开启 mDNS 的设备（NAS、路由器、打印机、智能电视等）。
  - 适当增大超时时间：`--timeout 20s` 或更多。
  - 检查是否选中了正确的网卡，必要时指定 `--iface`。
  - 检查防火墙是否阻断了 UDP 224.0.0.251:5353 流量。

- **3. 如何与其他系统联动？**
  - 由于输出为 JSON 数组或可重定向到文件，可以在后续脚本中用 Python、Go、PowerShell 等继续解析：
    - 自动导入到数据库
    - 转换成资产表
    - 与漏洞扫描/资产平台联动

---

### 八、后续扩展方向（可选）

- 资产聚合：将同一设备的多条 `MDNSRecord` 聚合到单一 `Asset` 结构，字段包含 `services` 数组，输出结构上更接近你给的示例片段。
- 文本视图：在 JSON 输出之外，增加人类可读的文本格式，例如：
  - `services:` 下按端口/协议列出
  - `answers:` 列出所有 PTR 记录
- 多协议扩展：在 mDNS 的基础上，进一步支持 SSDP/UPnP、LLMNR 等局域网常见服务发现协议，形成通用局域网资产测绘 CLI。

以上即为当前 `mdnscan` 在 `test` 目录下的运行与使用文档，可根据后续功能扩展继续补充细节。