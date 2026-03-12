# API 文档

本文档基于当前代码实现（`comm/apis/route.go`, `comm/apis/api.go`）。

## 1. 通用说明

- 服务默认监听配置文件中的 `httpPort` / `httpsPort`。
- 返回结构统一为：

```json
{
  "code": 200,
  "msg": "OK",
  "data": null
}
```

- 其中 `code` 为 HTTP 状态码值（接口内部也放在 JSON 的 `code` 字段）。
- CORS 允许任意来源 `*`。

## 2. 健康检查

- 方法：`GET`
- 路径：`/health`
- 鉴权：无

### 响应示例

```json
{
  "code": 0,
  "msg": "success",
  "data": {
    "app": "net-recorder",
    "version": "v1.0.0"
  }
}
```

## 3. 分段录制控制

- 方法：`POST`
- 路径：`/api/split-rec`
- `Content-Type`：`application/json`
- 鉴权：请求头 `Authorization` 必填，值为 MD5 签名（见下文“签名算法”）

### 请求体

```json
{
  "time": "1710000000",
  "table": "table_001",
  "round": "round_001",
  "game": "game_001"
}
```

字段说明：

- `time`：必填，Unix 时间戳（秒），作为签名过期时间。
- `table`：必填，桌号/流分组标识。
- `round`：可选，回合标识。
- `game`：可选，游戏标识。

### 签名算法

1. 拼接字符串：
   - 必选部分：`net-recorder + time + table`
   - 若 `round` 长度大于 1，则追加 `round`
   - 若 `game` 长度大于 1，则追加 `game`
2. 对拼接结果做 MD5（32 位小写十六进制）。
3. 将 MD5 值放入请求头 `Authorization`。
4. 服务端还会校验 `time` 是否过期（当前时间大于 `time` 则拒绝）。

### 成功响应

```json
{
  "code": 200,
  "msg": "OK",
  "data": null
}
```

### 常见失败响应

1. 参数或头缺失：

```json
{
  "code": 400,
  "msg": "missing parameters.",
  "data": ""
}
```

2. JSON 解析失败：

```json
{
  "code": 400,
  "msg": "invalid request: ...",
  "data": ""
}
```

3. 签名不正确：

```json
{
  "code": 401,
  "msg": "invalid token!",
  "data": ""
}
```

4. 时间戳过期或非法：

```json
{
  "code": 401,
  "msg": "token expired!",
  "data": ""
}
```

5. 触发限流（同 IP 同 API 每秒最多 500 次）：

```json
{
  "code": 429,
  "msg": "rate limit exceeded: max 500 req/s per IP per API",
  "data": {
    "ip": "127.0.0.1",
    "path": "/api/split-rec"
  }
}
```

## 4. 调用示例（curl）

```bash
# 先构造 body
TIME=$(date +%s)
TIME=$((TIME+60))
TABLE="table_001"
ROUND="round_001"
GAME="game_001"

RAW="net-recorder${TIME}${TABLE}${ROUND}${GAME}"
TOKEN=$(echo -n "$RAW" | md5sum | awk '{print $1}')

curl -X POST "http://127.0.0.1:8080/api/split-rec" \
  -H "Content-Type: application/json" \
  -H "Authorization: ${TOKEN}" \
  -d "{\"time\":\"${TIME}\",\"table\":\"${TABLE}\",\"round\":\"${ROUND}\",\"game\":\"${GAME}\"}"
```
