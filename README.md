# Net-Recorder

<p align="center">
  <strong>高性能流媒体录像服务器 - RTMP拉流、录制、上传云存储(aws)的一站式解决方案。同一个流允许多个同时录像。</strong>
</p>

<p align="center">
  <a href="#特性">特性</a> •
  <a href="#快速开始">快速开始</a> •
  <a href="#架构">架构</a> •
  <a href="#配置">配置</a> •
  <a href="#API文档">API</a> •
  <a href="#部署">部署</a>
</p>

---

## 📖 项目简介

基于 Go 语言开发的企业级流媒体录制系统，专为游戏直播录制场景设计。系统从 CDN 拉取视频流，通过本地 RTMP 服务器实现 MP4 录像功能，并自动上传至 AWS S3 或 Minio 实现视频回放。

### 核心能力
- 🎯 **多路并发录制**: 支持多用户同时录像，同一个流允许多个录像任务
- 🔄 **自动故障恢复**: 内置重试机制和指数退避策略，确保录制稳定性
- ☁️ **云存储集成**: 支持 AWS S3 和 Minio，自动上传和同步
- 🚀 **高性能设计**: 基于 Go 并发模型，优化的内存和 CPU 使用
- 📊 **实时监控**: 系统资源监控、录制状态追踪、告警通知
- 🔐 **安全可靠**: JWT 认证、速率限制、HTTPS 支持

## ✨ 特性

### 🎬 录制功能
- 支持 RTSP/RTMP/HTTP 等多种协议源
- 使用 FFmpeg 进行高效拉流和转码
- MP4 格式录制，支持 Faststart 优化
- 分段录制和按需录制
- 自动清理过期录像文件

### 🌐 流媒体支持
基于 [MediaMTX](https://github.com/bluenviron/mediamtx) 流媒体服务器：
- **RTSP** (Real-Time Streaming Protocol)
- **RTMP** (Real-Time Messaging Protocol)
- **HLS** (HTTP Live Streaming)
- **WebRTC** (Web Real-Time Communication)
- **SRT** (Secure Reliable Transport)

### ☁️ 存储方案
- **AWS S3**: 支持多区域部署
- **Minio**: 私有云存储解决方案
- **本地存储**: 临时缓存和备份

### 🔧 运维功能
- REST API 接口
- 健康检查端点
- 飞书（Lark）告警通知
- 详细的日志系统
- Prometheus 指标导出（可选）

## 🏗️ 架构

```
┌─────────────────────────────────────────────────────────────┐
│                 Backend Lotto Recorder                       │
│                                                              │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐     │
│  │   拉流任务    │  │   上传任务    │  │   监控任务    │     │
│  │  (Ingestion) │  │  (Uploader)  │  │  (Monitor)   │     │
│  └──────────────┘  └──────────────┘  └──────────────┘     │
│                                                              │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐     │
│  │  REST API    │  │   通知服务    │  │   MediaMTX   │     │
│  │   Server     │  │  (Notifier)  │  │   Streamer   │     │
│  └──────────────┘  └──────────────┘  └──────────────┘     │
│                                                              │
└─────────────────────────────────────────────────────────────┘
         │                      │                    │
         ▼                      ▼                    ▼
   ┌──────────┐          ┌──────────┐        ┌──────────┐
   │  Redis   │          │  Nacos   │        │ AWS S3/  │
   │  Cache   │          │  Config  │        │  Minio   │
   └──────────┘          └──────────┘        └──────────┘
```

### 数据流程

```
CDN 视频流
    ↓
FFmpeg 拉流
    ↓
RTMP 推流到本地
    ↓
MediaMTX 录制
    ↓
MP4 文件（本地）
    ↓
上传队列
    ↓
AWS S3 / Minio
    ↓
回放 URL
```

## 🚀 快速开始

### 前置要求

- Go 1.22+
- FFmpeg 4.0+
- Redis (可选，用于分布式部署)
- AWS S3 或 Minio 存储

### 安装步骤

1. **克隆项目**
```bash
git clone <repository-url>
cd backend-lotto-recorder
```

2. **安装依赖**
```bash
go mod download
```

3. **配置文件**

创建配置文件 `config.yaml`:
```yaml
# Redis 配置（可选）
redisServer:
  host: "localhost"
  port: 6379
  password: ""
  db: 0

# 输入流列表
inputStreamList:
  - "rtsp://example.com/stream1"
  - "rtsp://example.com/stream2"

# 存储配置
storage:
  outputBucket: "my-recordings"

# HTTP 服务
httpPort: 8080
httpsPort: 8443
httpsCrtFile: "/path/to/cert.pem"
httpsKeyFile: "/path/to/key.pem"
```

4. **配置环境变量**
```bash
# Nacos 配置（可选）
export BOOTSTRAP_NACOS_CONFIG_SERVER="nacos.example.com"
export BOOTSTRAP_NACOS_CONFIG_SERVER_PORT="8848"
export BOOTSTRAP_NACOS_CONFIG_USERNAME="nacos"
export BOOTSTRAP_NACOS_CONFIG_PASSWORD="<encrypted_password>"
export BOOTSTRAP_NACOS_CONFIG_NAMESPACE="production"

# AWS 配置
export AWS_ACCESS_KEY_ID="your_access_key"
export AWS_SECRET_ACCESS_KEY="your_secret_key"
export AWS_REGION="us-east-1"
```

5. **构建项目**
```bash
# Linux/Mac
chmod +x build.sh
./build.sh

# Windows
build.bat
```

6. **运行服务**
```bash
./backend-lotto-recorder [config_file]
```

### Docker 部署

```bash
# 构建镜像
docker build -t backend-lotto-recorder:latest .

# 运行容器
docker run -d \
  --name recorder \
  -p 8080:8080 \
  -v /path/to/config:/config \
  -v /path/to/recordings:/recordings \
  -e AWS_ACCESS_KEY_ID=xxx \
  -e AWS_SECRET_ACCESS_KEY=xxx \
  backend-lotto-recorder:latest
```

## ⚙️ 配置

### 配置文件结构

详细配置说明参见 `config.yaml.example`：

```yaml
# 基础配置
inputStreamList:           # 输入流地址列表
  - "rtsp://stream1.example.com/live"
  - "rtsp://stream2.example.com/live"

# Redis 缓存（用于分布式部署）
redisServer:
  host: "localhost"
  port: 6379
  password: ""
  db: 0

# AWS S3 配置
storage:
  outputBucket: "my-video-bucket"

# Minio 配置（二选一）
awsMinio:
  endpoint: "minio.example.com:9000"
  accessKey: "minioadmin"
  secretKey: "minioadmin"
  bucket: "recordings"
  useSSL: true

# HTTP 服务
httpPort: 8080              # HTTP 端口
httpsPort: 8443             # HTTPS 端口
httpsCrtFile: "/etc/ssl/cert.pem"
httpsKeyFile: "/etc/ssl/key.pem"

# 录制配置
outputRtmpServer: "rtmp://localhost:1935"
recordSavePath: "/recordings"
notAlwaysRecord: false      # 是否总是录制
```

### Nacos 动态配置

支持从 Nacos 配置中心读取配置，配置项：
- `InputStreamList`: 拉流地址列表

## 📡 API 文档
please refer **apidoc.md**

## 🔨 开发指南


### 关键模块

#### 1. Ingestion Task (拉流任务)
负责从 CDN 拉取视频流并推送到本地 RTMP 服务器。

**特性**:
- 自动重连和故障恢复
- 指数退避重试策略
- Context 控制优雅关闭
- 支持动态启停

#### 2. Uploader Task (上传任务)
将录制的 MP4 文件上传到云存储。

**特性**:
- 支持 AWS S3 和 Minio
- 失败重试（最多10次）
- 动态超时计算
- 定时同步

#### 3. Monitor Task (监控任务)
系统状态监控和资源管理。

**监控项**:
- CPU 使用率
- 内存使用
- 磁盘空间
- 活跃流数量
- 上传队列状态

### 添加新功能

1. 在 `comm/apis/` 中添加 API 路由
2. 在 `comm/services/` 中实现业务逻辑
3. 在 `comm/models/` 中定义数据模型
4. 更新配置文件和文档

### 运行测试

```bash
go test ./...
```

## 📊 监控和运维

### 日志级别

- `Trace`: 详细追踪信息
- `Debug`: 调试信息
- `Info`: 一般信息
- `Warn`: 警告信息
- `Error`: 错误信息

### 日志查看

```bash
# 查看实时日志
tail -f logs/app.log

# 按模块过滤
grep "INGEST" logs/app.log
grep "UPLOAD" logs/app.log
```

### 性能指标

- 并发拉流数: 由 `numIngestWorker` 统计
- 上传成功率: 通过日志分析
- 系统资源: CPU、内存、磁盘使用率

### 告警通知

支持通过飞书（Lark）发送告警通知：
- 录制失败
- 上传失败
- 系统异常

## 🔧 故障排查

### 常见问题

**Q: FFmpeg 进程过多导致系统卡顿**
```bash
# 检查 FFmpeg 进程数
ps aux | grep ffmpeg | wc -l

# 终止所有 FFmpeg 进程
pkill -9 ffmpeg

# 调整配置减少并发数
```

**Q: 上传失败率高**
```bash
# 检查网络连接
ping s3.amazonaws.com

# 检查 AWS 凭证
aws s3 ls

# 查看上传日志
grep "aws-s3-write" logs/app.log
```

**Q: 内存使用过高**
```bash
# 查看内存使用
free -h

# 降低 GC Percent
# 在 main.go 中调整: debug.SetGCPercent(100)

# 减少并发数
```

### 优雅重启

```bash
# 发送 SIGTERM 信号
kill -TERM <pid>

# 等待所有任务完成后自动退出
```

## 📈 性能优化

### 系统优化

```go
// CPU 优化
runtime.GOMAXPROCS(runtime.NumCPU())

// 内存优化
debug.SetGCPercent(200)
debug.SetMemoryLimit(int64(capacity * 70 / 100))
```

### FFmpeg 优化

```bash
# 使用 copy codec 避免转码
ffmpeg -i <input> -c copy -f flv <output>

# 降低延迟
ffmpeg -i <input> -preset ultrafast -f flv <output>
```

### 网络优化

- 使用 CDN 加速
- 启用 HTTP/2
- 配置连接池

## 🛡️ 安全

### 网络安全
- ✅ HTTPS/TLS 支持
- ✅ CORS 策略配置
- ✅ 速率限制
- ✅ IP 白名单（可配置）

### 认证授权
- ✅ JWT Token 认证
- ✅ Session 管理
- ✅ API Key 验证

### 数据安全
- ✅ 配置加密（AES-128-ECB）
- ✅ 传输加密（TLS）
- ✅ 访问日志审计

## 📦 部署建议

### 生产环境配置

**系统要求**:
- CPU: 8核+
- 内存: 16GB+
- 磁盘: 500GB+ SSD
- 网络: 1Gbps+

**推荐配置**:
```yaml
# 并发限制
maxConcurrentIngests: 50
maxConcurrentUploads: 10

# 资源限制
memoryLimit: "12GB"
gcPercent: 200

# 重试策略
maxRetries: 10
retryInterval: "1s"
```

### 高可用部署

使用 Redis 实现分布式部署：
```
┌──────────┐  ┌──────────┐  ┌──────────┐
│ Recorder │  │ Recorder │  │ Recorder │
│  Node 1  │  │  Node 2  │  │  Node 3  │
└────┬─────┘  └────┬─────┘  └────┬─────┘
     │             │             │
     └─────────────┴─────────────┘
                   │
             ┌─────▼─────┐
             │   Redis   │
             │  Cluster  │
             └───────────┘
```

## 🤝 贡献

欢迎贡献代码、报告问题或提出建议！

1. Fork 项目
2. 创建特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 开启 Pull Request

## 📄 许可证

本项目采用 MIT 许可证 - 详见 [LICENSE](LICENSE) 文件

## 🙏 致谢

- [MediaMTX](https://github.com/bluenviron/mediamtx) - 优秀的流媒体服务器
- [FFmpeg](https://ffmpeg.org/) - 强大的媒体处理工具
- [Gin](https://gin-gonic.com/) - 高性能 Web 框架
- [AWS SDK for Go](https://aws.amazon.com/sdk-for-go/) - AWS 服务集成

## 📞 联系方式

- 项目主页: [GitHub Repository]
- 问题反馈: [GitHub Issues]
- 技术文档: [Wiki]

