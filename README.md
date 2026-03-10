# Skills Manager

Skills Manager 是一个高性能的 OpenClaw Agent Skills 管理系统，提供 Web UI 和 REST API，支持多 Agent 类型（Codex、Claude、Gemini 等）的技能扫描、索引和管理。

## 功能特性

### 核心功能
- 🔍 **智能扫描** - 自动扫描并索引 skills 目录，支持多路径配置
- 📊 **可视化界面** - 现代化 Web UI 浏览和搜索 skills
- 🔌 **RESTful API** - 完整的 REST API 用于集成和自动化
- 💾 **轻量数据库** - SQLite 本地数据存储，零配置
- 📝 **灵活配置** - YAML 配置文件，支持环境变量覆盖
- 🚀 **高性能** - 基于 Go + Chi 框架，支持高并发
- 📈 **指标监控** - 内置 Prometheus 指标端点

### 高级特性
- 🔄 **多 Agent 支持** - 支持 Codex、Claude、Gemini 等多种 Agent 类型
- 🏷️ **分类和标签** - 技能分类和标签管理
- 📚 **版本管理** - 技能版本追踪和历史记录
- 📊 **使用统计** - 技能使用记录和质量评分
- 🛡️ **安全特性** - CORS 配置、速率限制、请求验证
- 🔧 **Docker 部署** - 完整的 Docker 支持和 docker-compose 配置

## 目录结构

```
skills-manager/
├── cmd/
│   └── server/
│       └── main.go              # 服务器入口
├── internal/
│   ├── api/
│   │   ├── handlers/
│   │   │   └── skills.go        # Skills API 处理器
│   │   ├── middleware/
│   │   │   ├── metrics.go       # 指标中间件
│   │   │   └── ratelimit.go     # 速率限制
│   │   └── router.go            # HTTP 路由
│   ├── config/
│   │   └── config.go            # 配置管理
│   ├── database/
│   │   ├── models.go            # 数据库模型
│   │   ├── db.go                # 数据库连接
│   │   ├── database.go          # 数据库操作
│   │   └── schema.sql           # 数据库架构
│   ├── scanner/
│   │   └── scanner.go           # Skills 扫描器
│   └── utils/
│       └── skill_parser.go      # SKILL.md 解析器
├── tests/
│   └── integration/            # 集成测试
│       ├── api_test.go
│       └── database_test.go
├── docs/
│   └── openapi.yaml             # OpenAPI/Swagger 规范
├── web/
│   └── public/
│       └── index.html           # Web UI
├── config.yaml                  # 配置文件（运行时生成）
├── config.example.yaml          # 配置示例
├── docker-compose.yml           # Docker Compose 配置
├── Dockerfile                   # Docker 构建文件
├── .dockerignore               # Docker 忽略文件
└── go.mod                       # Go 模块定义
```

## 快速开始

### 方式一：本地运行

#### 1. 构建

```bash
# 克隆或进入项目目录
cd /Users/aias/.openclaw/workspace/skills-manager

# 构建二进制文件
GO111MODULE=on go build -o bin/skills-manager ./cmd/server
```

#### 2. 配置

复制配置示例并根据需要修改：

```bash
# 编辑配置
vim config.example.yaml

# 重命名为 config.yaml（可选，使用默认值）
cp config.example.yaml config.yaml
```

#### 3. 运行

```bash
# 使用默认配置
./bin/skills-manager

# 指定配置文件
./bin/skills-manager --config /path/to/config.yaml

# 设置日志级别
export SM_LOGGING_LEVEL=debug
./bin/skills-manager

# 后台运行
nohup ./bin/skills-manager > /var/log/skills-manager.log 2>&1 &
```

### 方式二：Docker 运行

#### 1. 使用 Docker Compose（推荐）

```bash
# 启动服务
docker-compose up -d

# 查看日志
docker-compose logs -f

# 停止服务
docker-compose down
```

#### 2. 使用 Docker 直接运行

```bash
# 构建镜像
docker build -t skills-manager:latest .

# 运行容器
docker run -d \
  --name skills-manager \
  -p 8765:8765 \
  -v $(pwd)/skills.db:/app/skills.db \
  -v ~/.agents/skills:/app/skills \
  skills-manager:latest

# 查看日志
docker logs -f skills-manager
```

#### 3. 挂载自定义配置

```bash
docker run -d \
  --name skills-manager \
  -p 8765:8765 \
  -v $(pwd)/config.yaml:/app/config.yaml:ro \
  -v $(pwd)/skills.db:/app/skills.db \
  skills-manager:latest
```

### 访问服务

启动后，可以通过以下方式访问：

- **Web UI**: http://localhost:8765
- **API 基础路径**: http://localhost:8765/api/v1
- **健康检查**: http://localhost:8765/health
- **Prometheus 指标**: http://localhost:8765/metrics

## 配置说明

### 配置文件结构

创建 `config.yaml`（或参考 `config.example.yaml`）：

```yaml
# 服务器配置
server:
  host: "0.0.0.0"         # 监听地址
  port: 8765               # 监听端口
  mode: "debug"            # 运行模式: debug, release, test

# 数据库配置
database:
  path: "./skills.db"      # SQLite 数据库文件路径

# Skills 目录配置
skills:
  directories:
    - "/opt/homebrew/lib/node_modules/openclaw/skills"
    - "~/.agents/skills"
    - "~/.openclaw/workspace/skills"
    # 添加自定义技能目录：
    # - "/path/to/your/skills"

  # 多 Agent 类型配置（扩展性支持）
  agent_types:
    - name: "codex"
      enabled: true
      priority: 1
    - name: "claude"
      enabled: true
      priority: 2
    - name: "gemini"
      enabled: false
      priority: 3

# CORS 配置
cors:
  allowed_origins:
    - "http://localhost:8765"
    - "http://127.0.0.1:8765"
    # 生产环境白名单：
    # - "https://yourdomain.com"
    # - "https://www.yourdomain.com"
  # 注意：生产环境不建议使用 "*" 允许所有来源

# 日志配置
logging:
  level: "info"             # 日志级别: debug, info, warn, error
  format: "json"            # 日志格式: json, text
  output: "stdout"          # 输出目标: stdout, stderr, 或文件路径
```

### 环境变量

可以通过环境变量覆盖配置（前缀：`SM_`，使用双下划线分隔嵌套）：

```bash
# 服务器配置
export SM_SERVER_HOST="0.0.0.0"
export SM_SERVER_PORT=9090
export SM_SERVER_MODE="release"

# 数据库配置
export SM_DATABASE_PATH="/var/lib/skills-manager/skills.db"

# 日志配置
export SM_LOGGING_LEVEL=debug
export SM_LOGGING_FORMAT=text

# CORS 配置
export SM_CORS_ALLOWED_ORIGINS_1="http://localhost:3000"
export SM_CORS_ALLOWED_ORIGINS_2="https://yourdomain.com"
```

### 配置优先级

1. 环境变量（最高优先级）
2. 配置文件（config.yaml）
3. 默认值（最低优先级）

## API 文档

### 基础信息

- **Base URL**: `http://localhost:8765/api/v1`
- **Content-Type**: `application/json`
- **Rate Limit**: 100 requests/second (burst: 10)

### 端点列表

#### 1. 健康检查
```
GET /health
```

**响应示例**：
```json
{
  "status": "ok",
  "service": "skills-manager"
}
```

#### 2. Prometheus 指标
```
GET /metrics
```

返回 Prometheus 格式的指标数据。

#### 3. 列出所有 Skills
```
GET /api/v1/skills?page=1&page_size=50
```

**查询参数**：
- `page` (可选): 页码，默认 1
- `page_size` (可选): 每页数量，默认 50，最大 100

**响应示例**：
```json
{
  "data": [
    {
      "id": 1,
      "slug": "web-search",
      "name": "Web Search",
      "description": "Web search via Tavily and Exa APIs",
      "category": "productivity",
      "source": "clawhub",
      "platform": "generic",
      "status": "active",
      "created_at": "2024-01-01T00:00:00Z",
      "updated_at": "2024-01-01T00:00:00Z"
    }
  ],
  "pagination": {
    "page": 1,
    "page_size": 50,
    "total": 42,
    "total_pages": 1
  }
}
```

#### 4. 获取特定 Skill
```
GET /api/v1/skills/{slug}
```

**路径参数**：
- `slug`: Skill 的唯一标识符

**响应示例**：
```json
{
  "id": 1,
  "slug": "web-search",
  "name": "Web Search",
  "description": "Web search via Tavily and Exa APIs",
  "category": "productivity",
  "source": "clawhub",
  "platform": "generic",
  "status": "active",
  "created_at": "2024-01-01T00:00:00Z",
  "updated_at": "2024-01-01T00:00:00Z"
}
```

#### 5. 搜索 Skills
```
GET /api/v1/skills/search?q=keyword&limit=20&offset=0
```

**查询参数**：
- `q` (必需): 搜索关键词，最大 1000 字符
- `limit` (可选): 返回数量，默认 20，最大 100
- `offset` (可选): 偏移量，默认 0

**搜索范围**：名称、描述、分类

**响应示例**：
```json
{
  "data": [
    {
      "id": 1,
      "slug": "web-search",
      "name": "Web Search",
      "description": "Web search via Tavily and Exa APIs",
      "category": "productivity",
      ...
    }
  ],
  "search": {
    "query": "search",
    "limit": 20,
    "offset": 0,
    "total": 5
  }
}
```

#### 6. 刷新 Skills（异步）
```
POST /api/v1/skills/refresh
```

该接口已改为异步模式：调用后立即返回任务信息，不会等待扫描和同步完成。

**异步刷新流程**：
1. 调用 `POST /api/v1/skills/refresh` 启动刷新任务
2. 读取响应中的 `task_id`
3. 轮询 `GET /api/v1/tasks/{task_id}` 获取任务状态，直到 `status` 变为 `completed` 或 `failed`

**示例代码**：
```bash
# 1) 启动异步刷新任务
curl -X POST http://localhost:8765/api/v1/skills/refresh

# 2) 查询任务状态（将 {task_id} 替换为上一步返回值）
curl http://localhost:8765/api/v1/tasks/{task_id}
```

**启动任务响应示例（202 Accepted）**：
```json
{
  "task_id": "550e8400-e29b-41d4-a716-446655440000",
  "status": "started",
  "message": "Refresh task started. Poll /tasks/{task_id} for status."
}
```

**任务已在运行响应示例（202 Accepted）**：
```json
{
  "task_id": "550e8400-e29b-41d4-a716-446655440000",
  "status": "already_running",
  "started_at": "2026-03-02T10:00:00Z"
}
```

#### 7. 获取刷新任务状态
```
GET /api/v1/tasks/{task_id}
```

查询异步刷新任务状态与结果。

**路径参数**：
- `task_id`: 刷新任务 ID（由 `POST /api/v1/skills/refresh` 返回）

**响应示例（运行中）**：
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "status": "running",
  "message": "Refresh started",
  "count": 0,
  "started_at": "2026-03-02T10:00:00Z"
}
```

**响应示例（完成）**：
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "status": "completed",
  "message": "Skills refreshed successfully",
  "count": 42,
  "started_at": "2026-03-02T10:00:00Z",
  "ended_at": "2026-03-02T10:00:08Z"
}
```

**响应示例（失败）**：
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "status": "failed",
  "message": "Failed to sync skills to database",
  "count": 0,
  "error": "database is locked",
  "started_at": "2026-03-02T10:00:00Z",
  "ended_at": "2026-03-02T10:00:05Z"
}
```

#### 8. 获取统计信息
```
GET /api/v1/skills/stats
```

返回技能统计信息，包括总数、活跃数、分类分布等。

**响应示例**：
```json
{
  "total": 42,
  "active": 38,
  "categories": {
    "productivity": 15,
    "content": 10,
    "integrations": 8,
    "images": 5,
    "finance": 4
  }
}
```

#### 9. 获取 Skill 版本
```
GET /api/v1/skills/{slug}/versions
```

**路径参数**：
- `slug`: Skill 的唯一标识符

**响应示例**：
```json
[
  {
    "id": 1,
    "skill_id": 1,
    "version": "1.0.0",
    "version_type": "semantic",
    "is_active": true,
    "install_date": "2024-01-01T00:00:00Z",
    "metadata": {}
  }
]
```

### 错误响应

所有错误响应都遵循统一格式：

```json
{
  "error": "Error message description"
}
```

**常见错误码**：
- `400 Bad Request`: 请求参数错误
- `404 Not Found`: 资源未找到
- `500 Internal Server Error`: 服务器内部错误

### OpenAPI/Swagger 文档

完整的 OpenAPI 3.0 规范文件位于 `docs/openapi.yaml`。

可以使用以下工具查看：
- [Swagger UI](https://editor.swagger.io/) - 在线查看器
- [Redoc](https://redocly.github.io/redoc/) - 美观文档生成器

```bash
# 使用 Swagger UI Docker 容器
docker run -p 8081:8080 -e SWAGGER_JSON=/swagger.yaml \
  -v $(pwd)/docs/openapi.yaml:/swagger.yaml \
  swaggerapi/swagger-ui

# 访问: http://localhost:8081
```

## 开发指南

### 环境要求

- Go 1.24+
- SQLite 3.x
- Git

### 本地开发

```bash
# 克隆仓库
git clone <repository-url>
cd skills-manager

# 安装依赖
go mod download

# 运行测试
go test ./...

# 运行集成测试
go test -tags=integration ./tests/integration/...

# 构建并运行
go run cmd/server/main.go

# 使用 Makefile（如果存在）
make build
make test
make run
```

### 添加新的 API 端点

1. 在 `internal/api/handlers/` 创建或修改处理器文件
2. 实现处理函数并注册路由
3. 在 `internal/api/router.go` 中注册路由

示例：
```go
// internal/api/handlers/custom.go
func (h *SkillsHandler) CustomEndpoint(w http.ResponseWriter, r *http.Request) {
    // 实现逻辑
    respondJSON(w, http.StatusOK, data)
}

// 在 router.go 中注册
r.Get("/custom", h.CustomEndpoint)
```

### 数据库模型

数据库模型定义在 `internal/database/models.go`。

修改 schema：
1. 编辑 `internal/database/schema.sql`
2. 更新 `models.go` 中的结构体定义
3. 运行迁移或重新创建数据库

### 配置开发

配置管理使用 `github.com/spf13/viper`。

添加新配置项：
1. 在 `config.example.yaml` 添加示例
2. 在 `internal/config/config.go` 添加配置结构
3. 支持环境变量覆盖

### 日志和调试

```bash
# Debug 日志级别
export SM_LOGGING_LEVEL=debug
./bin/skills-manager

# Text 格式日志（更易读）
export SM_LOGGING_FORMAT=text
./bin/skills-manager

# 输出到文件
export SM_LOGGING_OUTPUT="/var/log/skills-manager.log"
./bin/skills-manager
```

### 性能优化

- 使用 `--mode=release` 生产模式运行
- 调整 `page_size` 参数控制响应大小
- 使用数据库索引优化查询性能
- 启用 HTTP 压缩（默认启用）

## 测试

### 单元测试

```bash
# 运行所有测试
go test ./...

# 运行特定包测试
go test ./internal/database

# 查看测试覆盖率
go test -cover ./...

# 生成覆盖率报告
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

### 集成测试

```bash
# 运行集成测试（需要数据库）
go test -tags=integration ./tests/integration/...

# 运行 API 端到端测试
go test -tags=integration -run TestAPI ./tests/integration/

# 运行数据库集成测试
go test -tags=integration -run TestDatabase ./tests/integration/
```

### 并发测试

```bash
# 使用 -race 检测竞态条件
go test -race ./...

# 使用 -count 参数运行多次测试
go test -count=5 ./...
```

## Docker 部署

### 生产环境

```yaml
# docker-compose.prod.yml
version: '3.8'
services:
  skills-manager:
    image: skills-manager:latest
    restart: unless-stopped
    ports:
      - "8765:8765"
    volumes:
      - ./data:/app/data
      - ./config.yaml:/app/config.yaml:ro
    environment:
      - SM_LOGGING_LEVEL=info
      - SM_SERVER_MODE=release
    healthcheck:
      test: ["CMD", "wget", "--spider", "-q", "http://localhost:8765/health"]
      interval: 30s
      timeout: 10s
      retries: 3
```

### 反向代理配置

#### Nginx
```nginx
server {
    listen 80;
    server_name yourdomain.com;

    location / {
        proxy_pass http://localhost:8765;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

#### Traefik
```yaml
labels:
  - "traefik.enable=true"
  - "traefik.http.routers.skills-manager.rule=Host(`yourdomain.com`)"
  - "traefik.http.routers.skills-manager.entrypoints=websecure"
  - "traefik.http.routers.skills-manager.tls.certresolver=letsencrypt"
```

## 监控和运维

### Prometheus 指标

访问 `/metrics` 端点获取 Prometheus 格式的指标：

- `http_requests_total`: HTTP 请求总数
- `http_request_duration_seconds`: 请求响应时间
- `skills_scanned_total`: 扫描的技能总数

示例 Prometheus 配置：
```yaml
scrape_configs:
  - job_name: 'skills-manager'
    static_configs:
      - targets: ['localhost:8765']
    metrics_path: '/metrics'
```

### 日志管理

结构化 JSON 日志输出，便于日志收集和分析。

使用 `jq` 美化日志：
```bash
./bin/skills-manager | jq
```

过滤特定日志：
```bash
./bin/skills-manager | jq 'select(.level == "error")'
```

### 健康检查

```bash
# 简单健康检查
curl http://localhost:8765/health

# 带超时的健康检查
curl -f -s --max-time 5 http://localhost:8765/health

# 在 systemd 或其他进程管理器中使用
[Service]
ExecStart=/usr/bin/skills-manager
ExecStop=/bin/kill -TERM $MAINPID
Restart=always
HealthcheckExec=/usr/bin/curl -f http://localhost:8765/health
```

## 故障排查

### 常见问题

**问题**：无法访问 Web UI
- 检查服务是否启动：`ps aux | grep skills-manager`
- 检查端口是否被占用：`lsof -i :8765`
- 检查防火墙设置

**问题**：数据库错误
- 检查数据库文件权限：`ls -la skills.db`
- 检查磁盘空间：`df -h`
- 删除数据库文件重新创建：`rm skills.db`

**问题**：扫描不到 Skills
- 检查配置的目录是否存在
- 检查目录权限
- 查看 Debug 日志：`export SM_LOGGING_LEVEL=debug`

**问题**：CORS 错误
- 检查配置的 `allowed_origins`
- 确保前端 URL 在白名单中

## 扩展性设计

### 多 Agent 类型支持

系统设计支持未来扩展多种 Agent 类型：

#### Agent 类型配置
```yaml
skills:
  agent_types:
    - name: "codex"
      enabled: true
      priority: 1
    - name: "claude"
      enabled: true
      priority: 2
    - name: "gemini"
      enabled: false
      priority: 3
```

#### API 筛选
```bash
# 筛选特定 Agent 类型的 Skills
GET /api/v1/skills?agent_type=codex

# 获取特定 Agent 的使用统计
GET /api/v1/skills/stats?agent_type=claude
```

#### 数据库 Schema
所有技能相关表（`skills`, `skill_versions`, `skill_usage`）都包含 `agent_type` 字段，便于按 Agent 类型筛选和分析。

## 安全建议

### 生产环境部署

1. 使用 HTTPS/TLS 加密通信
2. 配置严格的 CORS 白名单
3. 使用环境变量或密钥管理工具存储敏感信息
4. 定期备份数据库
5. 启用日志审计
6. 使用生产模式：`server.mode: release`

### 速率限制

默认配置：100 requests/second，burst: 10

可在 `internal/api/middleware/ratelimit.go` 中调整。

## 版本历史

查看 [CHANGELOG.md](CHANGELOG.md) 了解版本更新历史。

## License

MIT License - 详见 [LICENSE](LICENSE) 文件

## 贡献指南

欢迎贡献代码、报告问题或提出功能建议！

### 贡献流程

1. Fork 本仓库
2. 创建特性分支：`git checkout -b feature/your-feature`
3. 提交更改：`git commit -am 'Add some feature'`
4. 推送到分支：`git push origin feature/your-feature`
5. 创建 Pull Request

### 代码规范

- 遵循 [Effective Go](https://golang.org/doc/effective_go) 指南
- 使用 `gofmt` 格式化代码
- 添加必要的测试
- 更新相关文档

## 联系方式

- 问题反馈：[GitHub Issues](https://github.com/your-org/skills-manager/issues)
- 功能建议：[GitHub Discussions](https://github.com/your-org/skills-manager/discussions)

---

**Skills Manager** - 让 Agent Skills 管理更简单、更高效 🚀