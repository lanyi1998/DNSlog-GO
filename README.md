[![lanyi1998/DNSlog-GO repository activity](https://gitstock.org/lanyi1998/DNSlog-GO/badge.webp?v=1)](https://gitstock.org/lanyi1998/DNSlog-GO)

简介
---

DNSLog-GO 是一款golang编写的监控 DNS 解析记录的工具。

支持:

- docker一行命令部署
- WEB界面 或者 API 模式
- 多账号，可供多人使用。或者工具扫描和人工测试，数据互不干扰
- 支持通过置DNA A记录，用于临时测试或者ns服务自解析
- 支持 MCP（Streamable HTTP），可被 Claude Code / Cursor 等客户端直接接入

演示截图:

![avatar](images/demo.png)

安装
---

详细图文教程:https://mp.weixin.qq.com/s/m_UXJa0imfOi721bkBpwFg

# 1.获取发行版

这里 https://github.com/lanyi1998/DNSlog-GO/releases 下载最新发行版,并解压

或者docker启动
```shell
wget https://raw.githubusercontent.com/lanyi1998/DNSlog-GO/master/config.yaml
#修改你的config.yaml文件
docker run -d -p 53:53 -p 53:53/udp -p 8000:8000 -v `pwd`/config.yaml:/DNSlog-GO/config.yaml --name dnslog --privileged --restart=always lanyi1998/dnslog-go:latest
```

# 2.域名与公网 IP 准备

```
搭建并使用 DNSLog，你需要拥有一个域名如(a.com),还需要有一个公网 IP 地址(如：1.1.1.1)
    
修改 a.com 的 NS 记录为 

NS1.vpsip.NIP.IO
NS2.vpsip.NIP.IO

如 
ns1.1.1.1.1.nip.io
ns1.1.1.1.1.nip.io

本步骤中，需要在域名提供商提供的页面进行设置，部分域名提供商只允许修改 NS 记录为已经认证过的 NS 地址。所以需要找一个支持修改 NS 记录为自己 NS 的域名提供商。
    
注意: NS 记录修改之后部分地区需要 24-48 小时会生效
```

# 3.修改配置文件 config.ini

```
Http:
  host: 0.0.0.0
  port: 8000
  consoleDisable: false

User:
  #"token":"用户对应子域名"
  'admin': 'dnslog'

Dns:
  domain: demo.com
  ARecord:
    'www': '1.1.1.1'
```

# 4.Agent 接入

DNSlog-GO 提供两种 Agent 接入方式：**MCP 接入**（直接调用服务端的 MCP 端点，无需本地安装）与 **Skill 接入**（本地 CLI + Agent Skill）。

## 4.1 MCP 接入

服务端提供 MCP Streamable HTTP 端点 `/mcp`，鉴权方式与 REST API 相同（请求头 `token: your_token`，或 `Authorization: Bearer your_token`）。

客户端配置示例（Claude Code / Cursor 等支持 Streamable HTTP 的 MCP 客户端）：

```json
{
  "mcpServers": {
    "dnslog-go": {
      "type": "http",
      "url": "http://your-server:8000/mcp",
      "headers": {
        "token": "your_token"
      }
    }
  }
}
```

可用工具：

| 工具 | 说明 |
| --- | --- |
| `verify_token` | 校验 token，返回专属子域名 |
| `random_subdomain` | 生成随机子域名及对应 HTTP 路径（可选 `length`，范围 1–63，默认 8） |
| `get_dns_data` | 获取记录（可选 `type`、`limit`） |
| `get_dns_data_clear` | 获取并清空记录 |
| `clean` | 清空记录 |
| `verify_dns` | 验证子域名是否有记录（可选 `type`、`query`） |
| `verify_http` | 验证 HTTP 路径是否被访问 |
| `bulk_verify_dns` | 批量验证子域名（`queries`） |
| `bulk_verify_http` | 批量验证 HTTP 路径 |
| `wait_for_record` | 轮询等待回连（`query`、`type`、`timeout_seconds`、`interval_ms`，轮询间隔最短 100 毫秒，默认 500 毫秒） |
| `set_a_record` | 设置 A 记录（全局生效，不按 token 隔离） |
| `set_txt_record` | 设置 TXT 记录（全局生效，不按 token 隔离） |
| `query_ip` | IP 归属地查询 |

完整请求/响应格式参见 [API.md](API.md)。

## 4.2 Skill 接入

把下面的提示词整段复制发给你的 Agent（Codex、Claude Code、Cursor 等），它会自动安装 CLI 和 Skill，并引导你在本地完成 token 配置。token 始终留在你自己的终端里，不会进入对话内容。

````text
帮我接入 DNSlog-GO：安装 dnslog-cli 与 dnslog-go Agent Skill，并引导我完成 token 配置。按下面步骤执行。

1. 安装 CLI，按优先级任选一种：
   - 如果有 Go 环境：go install github.com/lanyi1998/DNSlog-GO/cmd/dnslog-cli@latest，并确认 $(go env GOPATH)/bin 在 PATH 中。
   - 如果没有 Go 环境：从 https://github.com/lanyi1998/DNSlog-GO/releases 下载对应系统的 dnslog-cli-macos.zip / dnslog-cli-macos-arm64.zip / dnslog-cli-linux.zip / dnslog-cli-windows.zip，解压得到 dnslog-cli（Windows 为 dnslog-cli.exe），放入 PATH 中的目录。
   - 如果以上都不行：clone https://github.com/lanyi1998/DNSlog-GO ，执行 make build-cli，使用 ./build/dnslog-cli。
   安装完成后执行 dnslog-cli help 确认命令可用。

2. 安装 Skill：把仓库里的 skills/dnslog-go 目录复制到你的 skill 目录，例如 Codex 为 ~/.codex/skills/dnslog-go，Claude Code 为 ~/.claude/skills/dnslog-go，需要包含 SKILL.md 和 agents/ 子目录。如果已经在源码仓库中，直接 cp -R skills/dnslog-go <skill 目录>/dnslog-go。

3. 引导我配置凭据。不要让我把 token 粘贴到对话里，也不要读取、打印或总结 token 和配置文件内容：
   - 先问我 DNSlog-GO 的服务地址（例如 http://1.1.1.1:8000）和 token。
   - 让我自己在终端执行：dnslog-cli config set --url "<服务地址>" --token "<TOKEN>"；或者让我自己设置环境变量 DNSLOG_BASE_URL 与 DNSLOG_TOKEN（优先级高于配置文件）。
   - 我说配置完成后，你执行一次 dnslog-cli verify-token，把返回的子域名告诉我。

4. 最后给一份简短总结：CLI 的安装路径、Skill 的安装路径、当前生效的配置来源（环境变量还是配置文件，不要显示 token 值），以及一条示例用法，例如 dnslog-cli random-domain。
````

Agent 完成接入后，你可以直接说「用 $dnslog-go 生成一个 DNS 回连域名并等待回显」，它会调用 CLI 完成生成域名、轮询 DNS/HTTP 回显、清理记录等操作。

# 5.启动对应系统的客户端

**注意服务端重启以后，如果修改了用户对应子域名，必须清空一下浏览器中的localStorage,否则会获取不到数据**

---

API Python Demo

```python
import requests
import random
import json


class DnsLog():
    domain = ""
    token = ""
    Webserver = ""

    def __init__(self, Webserver, token):
        self.Webserver = Webserver  # dnslog的http监听地址，格式为 ip:端口
        self.token = token  # token
        # 检测DNSLog服务器是否正常
        res = requests.post("http://" + Webserver + "/api/verifyToken", json={"token": token}).json()
        if res['code'] == 401:
            exit(res['msg'])
        self.domain = res['data']['subdomain']


    # 生成随机子域名
    def randomSubDomain(self, length=5):
        subDomain = ''.join(random.sample('zyxwvutsrqponmlkjihgfedcba', length)) + '.' + self.domain
        return subDomain

    # 验证子域名是否存在
    def checkDomain(self, domain):
        res = requests.post("http://" + self.Webserver + "/api/verifyDns", json={"Query": domain},
                            headers={"token": self.token}).json()
        if res["msg"] == 'success':
            return True
        else:
            return False


url = "https://www.baidu.com/"

dns = DnsLog("1.1.1.1:8000", "admin")

subDomain = dns.randomSubDomain()

payload = {
    "b": {
        "@type": "java.net.Inet4Address",
        "val": subDomain
    }
}

requests.post(url, json=payload)

if dns.checkDomain(subDomain):
    print("存在FastJosn")
```

# 6.CLI

可以从 [GitHub Releases](https://github.com/lanyi1998/DNSlog-GO/releases) 下载适合当前操作系统的 CLI：`dnslog-cli-macos.zip`、`dnslog-cli-macos-arm64.zip`、`dnslog-cli-linux.zip` 或 `dnslog-cli-windows.zip`（除 macos-arm64 外均为 amd64；Apple Silicon 请下载 `dnslog-cli-macos-arm64.zip`）。解压后得到 `dnslog-cli`（Windows 为 `dnslog-cli.exe`），将其所在目录加入 `PATH` 后即可使用。

构建 CLI：

```bash
make build-cli
```

使用 CLI 写入连接配置，无需手动创建配置文件：

```bash
./build/dnslog-cli config set \
  --url "http://127.0.0.1:8000" \
  --token "admin"
```

token 可能被 shell 历史记录保存。共享机器上建议临时关闭历史记录，或改用环境变量。CLI 默认把配置写入 `~/.config/dnslog-go/config.yaml`，文件权限为 `0600`：

```yaml
base_url: http://127.0.0.1:8000
token: admin
```

也可以通过环境变量提供配置。环境变量的优先级高于配置文件：

```bash
export DNSLOG_BASE_URL="http://127.0.0.1:8000"
export DNSLOG_TOKEN="admin"
```

`DNSLOG_CONFIG` 可以指定其他配置文件路径。常用命令：

```bash
./build/dnslog-cli verify-token
./build/dnslog-cli config path
./build/dnslog-cli get-dns
./build/dnslog-cli verify-dns abc.dnslog.demo.com
./build/dnslog-cli verify-http /dnslog/test --timeout 15s --interval 1s
./build/dnslog-cli random-domain
./build/dnslog-cli help
```

`verify-dns` 和 `verify-http` 会先立即查询一次；未找到时默认每 `500ms` 重试，最多等待 `10s`。可以通过 `--timeout` 和 `--interval` 调整，或使用 `--timeout 0` 禁用轮询。

轮询期间成功查询但未命中时返回 `{"found":false}`；请求失败或在请求过程中超时时返回非零退出码，并将错误写入标准错误。

除帮助信息外，CLI 的标准输出均为 JSON，错误写入标准错误，适合 Agent 调用。

# 7.Agent Skill

仓库提供了可配合 CLI 使用的 Agent Skill：[skills/dnslog-go](skills/dnslog-go)。Skill 不保存或接收 token，CLI 会自动从环境变量或用户配置文件读取凭据。

安装 CLI：

```bash
go install github.com/lanyi1998/DNSlog-GO/cmd/dnslog-cli@latest
```

也可以从 [GitHub Releases](https://github.com/lanyi1998/DNSlog-GO/releases) 下载对应系统的 `dnslog-cli-*.zip`，无需安装 Go。解压后将 `dnslog-cli`（Windows 为 `dnslog-cli.exe`）所在目录加入 `PATH`，确保 Skill 能通过 `dnslog-cli` 命令调用。可运行 `dnslog-cli help` 检查安装是否成功。

将 Skill 安装到 Codex：

```bash
mkdir -p ~/.codex/skills
cp -R skills/dnslog-go ~/.codex/skills/dnslog-go
```

之后可以通过 `$dnslog-go` 显式调用，也可以让 Agent 在处理 DNSlog-GO 任务时自动选择它。

# 8.Golang SDK

```golang
package main

import (
	"net/http"

	"github.com/lanyi1998/DNSlog-GO/pkg/sdk"
)

func main() {
	client, err := sdk.NewDnsLogClient("http://127.0.0.1:8000", "admin")
	if err != nil {
		panic(err)
	}

	dnslog :=  client.RandomSubDomain(10)
	client.RandomSSRFUrl(10)
	http.Get("http://" + dnslog)
	// 一个http请求一个dns
	if ok, _ := client.VerifyDns(dnslog); ok {
		println(">> [DNS] 验证成功", dnslog)
	}
	// 一个请求验证多个DNS,高效率,适用于扫描器等大批量发送dns请求的场景
	if ok, _ := client.VerifyDnsV2(dnslog); ok {
		println(">> [DNS] 验证成功", dnslog)
	}
	client.Clear()
}
```

## Stargazers over time

[![lanyi1998/DNSlog-GO GitStock K-Line Chart](https://gitstock.org/lanyi1998/DNSlog-GO/stock.svg)](https://gitstock.org/lanyi1998/DNSlog-GO)

## 404星链计划

[![Stargazers over time](https://github.com/knownsec/404StarLink-Project/raw/master/logo.png)](https://starchart.cc/lanyi1998/DNSlog-GO)

DNSlog-Go 现已加入 [404星链计划](https://github.com/knownsec/404StarLink)
