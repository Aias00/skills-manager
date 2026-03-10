# Skills Manager 生产环境部署指南

## 目录

- [1. 部署概述](#1-部署概述)
- [2. 系统要求](#2-系统要求)
- [3. 部署架构（拓扑图）](#3-部署架构拓扑图)
- [4. 部署准备（环境检查、依赖安装）](#4-部署准备环境检查依赖安装)
- [5. 部署方式](#5-部署方式)
  - [5.1 Docker Compose 部署（推荐）](#51-docker-compose-部署推荐)
  - [5.2 Docker 独立部署](#52-docker-独立部署)
  - [5.3 二进制部署](#53-二进制部署)
- [6. 配置管理](#6-配置管理)
  - [6.1 生产环境配置指南](#61-生产环境配置指南)
  - [6.2 环境变量设置](#62-环境变量设置)
  - [6.3 敏感信息管理](#63-敏感信息管理)
- [7. 安全配置](#7-安全配置)
  - [7.1 CORS 设置](#71-cors-设置)
  - [7.2 API Key 认证](#72-api-key-认证)
  - [7.3 反向代理配置（Nginx、Traefik）](#73-反向代理配置nginxtraefik)
- [8. 数据库管理](#8-数据库管理)
  - [8.1 数据目录规划](#81-数据目录规划)
  - [8.2 初始迁移](#82-初始迁移)
- [9. 部署验证（清单）](#9-部署验证清单)
- [10. 常见部署问题排查](#10-常见部署问题排查)
- [11. 回滚策略](#11-回滚策略)

---

## 1. 部署概述

Skills Manager 是基于 Go + SQLite 的 Web/API 服务，提供：

- Web UI：`/`
- REST API：`/api/v1`
- 健康检查：`/health`
- 指标：`/metrics`

生产环境推荐优先级：

1. `Docker Compose`（最易维护，支持监控可选组件）
2. `Docker run`（轻量场景）
3. `二进制部署`（对系统控制更细）

默认服务端口：`8765`

---

## 2. 系统要求

### 最低配置

- CPU：1 Core
- 内存：512MB（建议 1GB+）
- 磁盘：5GB（含数据、日志、镜像缓存）
- 操作系统：Linux x86_64 / arm64

### 软件依赖

- Docker 24+（Docker 部署必需）
- Docker Compose v2+
- 或 Go 1.24+（二进制部署构建时）
- 可选：Nginx / Traefik（反向代理 + TLS）

### 网络要求

- 应用端口：`8765/tcp`
- 可选监控端口：`9090`（Prometheus）、`3000`（Grafana）

---

## 3. 部署架构（拓扑图）

```
                        +------------------------+
                        |      Internet / LAN    |
                        +-----------+------------+
                                    |
                              80/443| (TLS)
                                    v
                    +-------------------------------+
                    | Reverse Proxy (Nginx/Traefik) |
                    +---------------+---------------+
                                    |
                                    | HTTP
                                    v
                     +------------------------------+
                     |      skills-manager          |
                     |      :8765                  |
                     |  /health /api/v1 /metrics   |
                     +---------------+--------------+
                                     |
                                     | sqlite file
                                     v
                        +-------------------------+
                        | /app/data/skills.db     |
                        +-------------------------+

     (可选监控)
     +--------------------+        scrape /metrics
     | Prometheus :9090   | <----------------------+
     +---------+----------+
               |
               | datasource
               v
     +--------------------+
     | Grafana :3000      |
     +--------------------+
```

---

## 4. 部署准备（环境检查、依赖安装）

### 4.1 环境检查

```bash
# 系统信息
uname -a

# Docker / Compose
docker --version
docker compose version

# 端口占用检查
lsof -i :8765
lsof -i :80
lsof -i :443

# 磁盘空间
df -h
```

### 4.2 代码与目录准备

```bash
# 进入项目目录
cd /path/to/skills-manager

# 建议创建生产目录
sudo mkdir -p /opt/skills-manager/{data,logs,config,skills}
sudo chown -R $USER:$USER /opt/skills-manager
```

### 4.3 生产配置文件准备

```bash
cp config.example.yaml /opt/skills-manager/config/config.yaml
cp .env.example /opt/skills-manager/config/.env
```

---

## 5. 部署方式

## 5.1 Docker Compose 部署（推荐）

### 步骤 1：准备配置

编辑 `/opt/skills-manager/config/config.yaml`（示例见后文）。

根据实际路径修改 `docker-compose.yml` 中挂载项，推荐使用绝对路径：

```yaml
services:
  skills-manager:
    ports:
      - "8765:8765"
    volumes:
      - /opt/skills-manager/data:/app/data
      - /opt/skills-manager/logs:/app/logs
      - /opt/skills-manager/config/config.yaml:/app/config.yaml:ro
      - /opt/skills-manager/skills:/app/skills:ro
```

### 步骤 2：启动服务

```bash
cd /path/to/skills-manager

docker compose --env-file /opt/skills-manager/config/.env up -d
```

### 步骤 3：查看状态

```bash
docker compose ps
docker compose logs -f skills-manager
curl -f http://127.0.0.1:8765/health
```

### 可选：启用监控组件

```bash
docker compose --profile monitoring up -d
```

---

## 5.2 Docker 独立部署

### 构建镜像

```bash
cd /path/to/skills-manager
docker build -t skills-manager:1.0.0 .
```

### 运行容器

```bash
docker run -d \
  --name skills-manager \
  --restart unless-stopped \
  -p 8765:8765 \
  -e SM_SERVER_MODE=release \
  -e SM_DATABASE_PATH=/app/data/skills.db \
  -e SM_LOGGING_LEVEL=info \
  -e SM_LOGGING_FORMAT=json \
  -v /opt/skills-manager/data:/app/data \
  -v /opt/skills-manager/logs:/app/logs \
  -v /opt/skills-manager/config/config.yaml:/app/config.yaml:ro \
  -v /opt/skills-manager/skills:/app/skills:ro \
  skills-manager:1.0.0
```

### 运维命令

```bash
docker ps
docker logs -f skills-manager
docker restart skills-manager
docker stop skills-manager
```

---

## 5.3 二进制部署

### 步骤 1：构建

```bash
cd /path/to/skills-manager
GO111MODULE=on go build -o bin/skills-manager ./cmd/server
```

### 步骤 2：安装目录

```bash
sudo mkdir -p /opt/skills-manager/{bin,data,logs,config,skills}
sudo cp bin/skills-manager /opt/skills-manager/bin/
sudo cp config.example.yaml /opt/skills-manager/config/config.yaml
sudo chown -R $USER:$USER /opt/skills-manager
```

### 步骤 3：systemd 管理（推荐）

创建 `/etc/systemd/system/skills-manager.service`：

```ini
[Unit]
Description=Skills Manager Service
After=network.target

[Service]
Type=simple
User=www-data
WorkingDirectory=/opt/skills-manager
ExecStart=/opt/skills-manager/bin/skills-manager --config /opt/skills-manager/config/config.yaml
Restart=always
RestartSec=5
LimitNOFILE=65535
Environment=SM_SERVER_MODE=release
Environment=SM_LOGGING_LEVEL=info
Environment=SM_LOGGING_FORMAT=json

[Install]
WantedBy=multi-user.target
```

启动：

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now skills-manager
sudo systemctl status skills-manager
journalctl -u skills-manager -f
```

---

## 6. 配置管理

## 6.1 生产环境配置指南

示例 `config.yaml`：

```yaml
server:
  host: "0.0.0.0"
  port: 8765
  mode: "release"

api:
  key: "REPLACE_WITH_STRONG_RANDOM_API_KEY"

database:
  path: "/app/data/skills.db"

skills:
  directories:
    - "/app/skills"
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
    - name: "generic"
      enabled: true
      priority: 99

cors:
  allowed_origins:
    - "https://skills.example.com"

logging:
  level: "info"
  format: "json"
  output: "stdout"
```

最佳实践：

- `server.mode` 使用 `release`
- `cors.allowed_origins` 使用明确域名白名单
- `api.key` 必须设置强随机值
- 数据库路径放在持久化目录
- 日志使用 `json` 便于接入 ELK/Loki

## 6.2 环境变量设置

项目支持 `SM_` 前缀环境变量（常见用法）：

```bash
export SM_SERVER_MODE=release
export SM_SERVER_PORT=8765
export SM_DATABASE_PATH=/app/data/skills.db
export SM_LOGGING_LEVEL=info
export SM_LOGGING_FORMAT=json
export SM_API_KEY='your-strong-api-key'
```

建议：

- 生产环境以 `config.yaml` 为主，环境变量用于覆盖少量运行时参数
- 将环境变量交给 systemd `EnvironmentFile` 或容器编排平台 Secret 管理

## 6.3 敏感信息管理

敏感信息包括：

- `api.key`
- 反向代理证书私钥
- 监控系统管理员密码

建议：

- 不要提交到 Git
- 使用 `.env` + 严格权限（`chmod 600`）
- 优先使用 Docker Secret / K8s Secret / Vault
- 定期轮换 API Key（建议 90 天）

---

## 7. 安全配置

## 7.1 CORS 设置

生产环境禁止 `*`，使用精确白名单：

```yaml
cors:
  allowed_origins:
    - "https://skills.example.com"
    - "https://admin.skills.example.com"
```

## 7.2 API Key 认证

API 路由 `/api/v1/*` 支持 `X-API-Key` 认证。

请求示例：

```bash
curl -H 'X-API-Key: your-strong-api-key' \
  http://127.0.0.1:8765/api/v1/skills
```

建议：

- API Key 长度 >= 32 字符
- 区分环境（dev/staging/prod 不复用）
- 配合反向代理限流与 IP 白名单

## 7.3 反向代理配置（Nginx、Traefik）

### Nginx 示例

```nginx
server {
    listen 80;
    server_name skills.example.com;
    return 301 https://$host$request_uri;
}

server {
    listen 443 ssl http2;
    server_name skills.example.com;

    ssl_certificate     /etc/letsencrypt/live/skills.example.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/skills.example.com/privkey.pem;

    add_header X-Frame-Options SAMEORIGIN;
    add_header X-Content-Type-Options nosniff;
    add_header Referrer-Policy no-referrer-when-downgrade;

    location / {
        proxy_pass http://127.0.0.1:8765;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_connect_timeout 5s;
        proxy_read_timeout 60s;
    }
}
```

### Traefik（Docker Labels）示例

```yaml
services:
  skills-manager:
    image: skills-manager:1.0.0
    labels:
      - "traefik.enable=true"
      - "traefik.http.routers.skills.rule=Host(`skills.example.com`)"
      - "traefik.http.routers.skills.entrypoints=websecure"
      - "traefik.http.routers.skills.tls.certresolver=letsencrypt"
      - "traefik.http.services.skills.loadbalancer.server.port=8765"
```

---

## 8. 数据库管理

## 8.1 数据目录规划

推荐目录：

```
/opt/skills-manager/
├── data/
│   ├── skills.db
│   ├── skills.db-shm
│   └── skills.db-wal
├── logs/
├── config/
│   ├── config.yaml
│   └── .env
└── backup/
```

最佳实践：

- `data` 与应用代码分离
- 数据盘启用定期快照或备份
- 开启 WAL 后注意备份 `*.db*` 全套文件

## 8.2 初始迁移

应用启动会自动执行：

- `schema.sql` 初始化
- `internal/database/migrations/*.sql` 增量迁移

手动验证迁移结果：

```bash
# 进入容器检查（Docker 场景）
docker exec -it skills-manager sh
sqlite3 /app/data/skills.db '.tables'
sqlite3 /app/data/skills.db 'SELECT * FROM schema_migrations ORDER BY version;'
```

备份示例：

```bash
# 在线热备份
sqlite3 /opt/skills-manager/data/skills.db ".backup '/opt/skills-manager/backup/skills-$(date +%F-%H%M%S).db'"
```

---

## 9. 部署验证（清单）

上线后按清单逐项检查：

- [ ] 容器/进程状态正常（`running`）
- [ ] `GET /health` 返回 200
- [ ] Web UI 可访问（`/`）
- [ ] API 在无 Key 时返回 401（已开启鉴权场景）
- [ ] API 在正确 `X-API-Key` 下可访问
- [ ] CORS 仅允许白名单域名
- [ ] 日志无持续 `error` 级别异常
- [ ] `skills.db` 成功创建并可查询
- [ ] 反向代理 TLS 证书有效
- [ ] 监控指标 `/metrics` 可被采集（如启用）

快速验证命令：

```bash
curl -i http://127.0.0.1:8765/health
curl -i http://127.0.0.1:8765/api/v1/skills
curl -i -H 'X-API-Key: your-strong-api-key' http://127.0.0.1:8765/api/v1/skills
```

---

## 10. 常见部署问题排查

### 问题 1：容器不断重启

排查：

```bash
docker logs --tail 200 skills-manager
docker inspect skills-manager --format '{{.State.ExitCode}}'
```

常见原因：

- `config.yaml` 挂载路径错误
- 数据目录无写权限
- 配置项格式错误（YAML 缩进）

### 问题 2：健康检查失败

排查：

```bash
curl -v http://127.0.0.1:8765/health
docker exec -it skills-manager sh -c 'netstat -tunlp | grep 8765'
```

### 问题 3：API 全部 401

排查：

- 确认 `api.key` 是否已设置
- 确认请求头是否为 `X-API-Key`
- 确认代理层未丢弃请求头

Nginx 显式透传（通常默认透传，可明确设置）：

```nginx
proxy_set_header X-API-Key $http_x_api_key;
```

### 问题 4：CORS 报错

排查：

- 前端 Origin 是否在 `cors.allowed_origins` 白名单
- 是否误用 `*` + 凭据模式（浏览器会拒绝）

### 问题 5：数据库锁冲突或损坏风险

建议：

- 单实例写入（SQLite 适合单节点主写）
- 避免将 SQLite 放在不可靠网络文件系统
- 定期备份并做恢复演练

---

## 11. 回滚策略

建议始终保留最近 2 个稳定版本镜像/二进制。

### 11.1 Docker Compose 回滚

```bash
# 切换到旧版本镜像标签
# 例如：skills-manager:1.0.0 -> 0.9.3
docker compose pull
docker compose up -d
```

如果使用本地构建镜像，建议在发布时打版本标签：

```bash
docker build -t skills-manager:1.0.0 .
docker tag skills-manager:1.0.0 skills-manager:stable
```

回滚到 `stable`：

```bash
# 修改 compose 使用 skills-manager:stable
# 然后重启
docker compose up -d
```

### 11.2 Docker run 回滚

```bash
docker stop skills-manager
docker rm skills-manager

docker run -d --name skills-manager ... skills-manager:0.9.3
```

### 11.3 二进制回滚

```bash
# 假设已保留历史二进制
ls -l /opt/skills-manager/bin/
cp /opt/skills-manager/bin/skills-manager-0.9.3 /opt/skills-manager/bin/skills-manager
sudo systemctl restart skills-manager
```

### 11.4 数据回滚（谨慎）

```bash
# 停服务后恢复备份
sudo systemctl stop skills-manager
cp /opt/skills-manager/backup/skills-YYYY-MM-DD-HHMMSS.db /opt/skills-manager/data/skills.db
sudo systemctl start skills-manager
```

回滚最佳实践：

- 回滚前先备份当前数据库
- 代码回滚与数据回滚分开评估
- 每次发布前做一次"可验证回滚演练"

---

## 附：生产发布最小流程（推荐）

```
1) 备份数据库
2) 拉取新镜像/新二进制
3) 小流量或灰度验证 /health + 核心 API
4) 全量切换
5) 观察日志与指标 15~30 分钟
6) 异常即按回滚策略执行
```