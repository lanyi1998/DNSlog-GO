# DNSlog-GO API 文档

本文档详细描述了 DNSlog-GO 项目的 API 接口。

## 认证

所有需要认证的 API 端点都需要在 HTTP 请求头中包含一个 `token` 字段。

`token: your_token`

## API 端点

### 1. 验证 Token

*   **URL:** `/api/verifyToken`
*   **Method:** `POST`
*   **Description:** 验证提供的 `token` 是否有效。
*   **Request Body:**

    ```json
    {
        "token": "your_token"
    }
    ```

*   **Success Response (200):**

    ```json
    {
        "code": 200,
        "msg": "success",
        "data": {
            "subdomain": "your_subdomain.example.com",
            "token": "your_token"
        }
    }
    ```

*   **Error Response (401):**

    ```json
    {
        "code": 401,
        "msg": "Invalid token"
    }
    ```

### 2. 获取 DNS 解析记录

*   **URL:** `/api/getDnsData`
*   **Method:** `GET`
*   **Description:** 获取与 `token` 关联的所有 DNS 解析记录。
*   **Authentication:** Required
*   **Success Response (200):**

    ```json
    {
        "code": 200,
        "msg": "success",
        "data": [
            {
                "type": "A",
                "subdomain": "test.your_subdomain.example.com",
                "ipaddress": "1.2.3.4",
                "time": 1678886400
            }
        ]
    }
    ```

### 3. 清除 DNS 解析记录

*   **URL:** `/api/clean`
*   **Method:** `GET`
*   **Description:** 清除与 `token` 关联的所有 DNS 解析记录。
*   **Authentication:** Required
*   **Success Response (200):**

    ```json
    {
        "code": 200,
        "msg": "success"
    }
    ```

### 4. 获取并清除 DNS 解析记录

*   **URL:** `/api/getDnsData_clear`
*   **Method:** `GET`
*   **Description:** 获取与 `token` 关联的所有 DNS 解析记录，然后清除它们。
*   **Authentication:** Required
*   **Success Response (200):**

    ```json
    {
        "code": 200,
        "msg": "success",
        "data": [
            {
                "type": "A",
                "subdomain": "test.your_subdomain.example.com",
                "ipaddress": "1.2.3.4",
                "time": 1678886400
            }
        ]
    }
    ```

### 5. 验证单个 DNS 解析记录

*   **URL:** `/api/verifyDns`
*   **Method:** `POST`
*   **Description:** 验证指定的子域名是否存在 DNS 解析记录。
*   **Authentication:** Required
*   **Request Body:**

    ```json
    {
        "query": "test.your_subdomain.example.com"
    }
    ```

*   **Success Response (200 - Found):**

    ```json
    {
        "code": 200,
        "msg": "success",
        "data": {
            "subdomain": "test.your_subdomain.example.com",
            "ipaddress": "1.2.3.4",
            "time": 1678886400,
            "type": "A"
        }
    }
    ```

*   **Success Response (200 - Not Found):**

    ```json
    {
        "code": 200,
        "msg": "Not Found"
    }
    ```

### 6. 批量验证 DNS 解析记录

*   **URL:** `/api/bulkVerifyDns`
*   **Method:** `POST`
*   **Description:** 批量验证指定的子域名是否存在 DNS 解析记录。
*   **Authentication:** Required
*   **Request Body:**

    ```json
    {
        "subdomain": [
            "test1.your_subdomain.example.com",
            "test2.your_subdomain.example.com"
        ]
    }
    ```

*   **Success Response (200):**

    ```json
    {
        "code": 200,
        "msg": "success",
        "data": [
            "test1.your_subdomain.example.com"
        ]
    }
    ```

### 7. 验证单个 HTTP 记录

*   **URL:** `/api/verifyHttp`
*   **Method:** `POST`
*   **Description:** 验证指定的路径是否存在 HTTP 访问记录。
*   **Authentication:** Required
*   **Request Body:**

    ```json
    {
        "query": "/your_subdomain/path"
    }
    ```

*   **Success Response (200 - Found):**

    ```json
    {
        "code": 200,
        "msg": "success",
        "data": {
            "subdomain": "/your_subdomain/path",
            "ipaddress": "1.2.3.4",
            "time": 1678886400,
            "type": "HTTP"
        }
    }
    ```

*   **Success Response (200 - Not Found):**

    ```json
    {
        "code": 200,
        "msg": "Not Found"
    }
    ```

### 8. 批量验证 HTTP 记录

*   **URL:** `/api/bulkVerifyHttp`
*   **Method:** `POST`
*   **Description:** 批量验证指定的路径是否存在 HTTP 访问记录。
*   **Authentication:** Required
*   **Request Body:**

    ```json
    {
        "query": [
            "/your_subdomain/path1",
            "/your_subdomain/path2"
        ]
    }
    ```

*   **Success Response (200):**

    ```json
    {
        "code": 200,
        "msg": "success",
        "data": [
            "/your_subdomain/path1"
        ]
    }
    ```

### 9. 设置 A 记录

*   **URL:** `/api/setARecord`
*   **Method:** `POST`
*   **Description:** 为指定的子域名设置 A 记录。
*   **Authentication:** Required
*   **Request Body:**

    ```json
    {
        "domain": "custom",
        "ip": "1.2.3.4"
    }
    ```

*   **Success Response (200):**

    ```json
    {
        "code": 200,
        "msg": "success"
    }
    ```

### 10. 设置 TXT 记录

*   **URL:** `/api/setTXTRecord`
*   **Method:** `POST`
*   **Description:** 为指定的子域名设置 TXT 记录。
*   **Authentication:** Required
*   **Request Body:**

    ```json
    {
        "domain": "custom",
        "txt": "your_text_record"
    }
    ```

*   **Success Response (200):**

    ```json
    {
        "code": 200,
        "msg": "success"
    }
    ```

## MCP 接口

服务端提供 MCP Streamable HTTP 端点：

*   **URL:** `/mcp`
*   **Method:** `POST` / `GET` / `DELETE`（Streamable HTTP）
*   **Authentication:** 与 REST API 相同，请求头携带 `token: your_token`（或 `Authorization: Bearer your_token`）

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
| `bulk_verify_dns` | 批量验证（`queries`） |
| `bulk_verify_http` | 批量验证 HTTP 路径 |
| `wait_for_record` | 轮询等待回连（`query`、`type`、`timeout_seconds`、`interval_ms`，轮询间隔最短 100 毫秒，默认 500 毫秒） |
| `set_a_record` | 设置 A 记录（全局生效，不按 token 隔离） |
| `set_txt_record` | 设置 TXT 记录（全局生效，不按 token 隔离） |
| `query_ip` | IP 归属地查询 |
