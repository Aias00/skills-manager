# Skills Manager 监控和运维指南

## 目录

- [1. 监控概述](#1-监控概述)
- [2. 系统指标](#2-系统指标)
  - [2.1 应用指标](#21-应用指标)
  - [2.2 业务指标](#22-业务指标)
  - [2.3 系统资源指标](#23-系统资源指标)
- [3. 日志管理](#3-日志管理)
  - [3.1 日志格式和级别](#31-日志格式和级别)
  - [3.2 日志采集和存储](#32-日志采集和存储)
  - [3.3 日志查询和分析](#33-日志查询和分析)
- [4. Prometheus 配置](#4-prometheus-配置)
  - [4.1 采集配置示例](#41-采集配置示例)
  - [4.2 告警规则建议](#42-告警规则建议)
- [5. Grafana 仪表盘](#5-grafana-仪表盘)
  - [5.1 推荐面板配置](#51-推荐面板配置)
- [6. 运维操作手册](#6-运维操作手册)
  - [6.1 常用运维命令](#61-常用运维命令)
  - [6.2 服务启停和重启](#62-服务启停和重启)
  - [6.3 扩容和缩容](#63-扩容和缩容)
  - [6.4 故障排查流程](#64-故障排查流程)
- [7. 告警策略](#7-告警策略)
  - [7.1 关键告警阈值](#71-关键告警阈值)
  - [7.2 告警通知渠道](#72-告警通知渠道)
- [8. 备份与恢复](#8-备份与恢复)
  - [8.1 数据库备份](#81-数据库备份)
  - [8.2 配置文件备份](#82-配置文件备份)
  - [8.3 恢复流程](#83-恢复流程)

---

## 1. 监控概述

Skills Manager 对外提供关键端点：

- 健康检查：`GET /health`
- 指标采集：`GET /metrics`
- 业务 API：`/api/v1/*`

建议使用"三层监控模型"：

- 应用层：请求量、错误率、响应时间
- 业务层：Skills 总量、刷新/扫描成功率
- 资源层：CPU、内存、磁盘、网络

推荐 SLO（可按实际调整）：

- 可用性：`>= 99.9%`
- 5 分钟错误率：`< 1%`
- P95 响应时间：`< 300ms`

---

## 2. 系统指标

### 2.1 应用指标

当前 `/metrics` 暴露指标（基于项目实现）：

- `http_requests_total`：HTTP 总请求数
- `http_requests_success_total`：成功请求数
- `http_requests_error_total`：失败请求数
- `http_requests_error_rate`：失败率（百分比 Gauge）

常用 PromQL：

```promql
# RPS
rate(http_requests_total[1m])

# 5分钟错误率（建议用 counter 计算）
sum(rate(http_requests_error_total[5m])) / sum(rate(http_requests_total[5m])) * 100
```

响应时间建议：

- 当前未暴露时延直方图指标（Histogram）
- 可先通过日志系统统计 P95/P99
- 后续建议补充 `http_request_duration_seconds_*` 指标

### 2.2 业务指标

关键业务指标建议：

- Skills 数量：`skills_total`（现有实现建议后续修正为真实 skills 数）
- 刷新任务成功率：通过 `POST /api/v1/skills/refresh` + `GET /api/v1/tasks/{task_id}` 统计
- 业务总览：`GET /api/v1/skills/stats`

刷新/扫描成功率公式：

```
成功率 = completed / (completed + failed) * 100%
```

可实施方式：

- 定时任务轮询任务状态并写入时序库
- 或通过日志提取 `status=completed|failed` 形成指标

### 2.3 系统资源指标

建议接入 Node Exporter / cAdvisor：

- CPU：`node_cpu_seconds_total`
- 内存：`node_memory_MemAvailable_bytes`、`container_memory_usage_bytes`
- 磁盘：`node_filesystem_avail_bytes`
- 网络：`node_network_receive_bytes_total`、`node_network_transmit_bytes_total`

推荐阈值：

- CPU 使用率 > 80% 持续 5 分钟
- 可用内存 < 20% 持续 5-10 分钟
- 磁盘剩余 < 15%
- 容器频繁重启（15 分钟内有重启）

---

## 3. 日志管理

### 3.1 日志格式和级别

项目支持配置：

- 格式：`json` / `text`（生产建议 `json`）
- 级别：`debug` / `info` / `warn` / `error`
- 输出：`stdout` / `stderr` / 文件路径

`config.yaml` 示例：

```yaml
logging:
  level: "info"
  format: "json"
  output: "stdout"
```

环境变量示例：

```bash
export SM_LOGGING_LEVEL=info
export SM_LOGGING_FORMAT=json
export SM_LOGGING_OUTPUT=stdout
```

### 3.2 日志采集和存储

推荐链路：

- Docker：`stdout -> Promtail/Fluent Bit -> Loki/Elasticsearch`
- 主机：`文件日志 -> Filebeat/Vector -> Elasticsearch/OpenSearch`

Promtail 示例（容器日志）：

```yaml
scrape_configs:
  - job_name: docker
    static_configs:
      - targets: [localhost]
        labels:
          job: skills-manager
          __path__: /var/lib/docker/containers/*/*.log
```

存储建议：

- 热数据：7-15 天
- 冷数据：30-90 天
- 长期归档：对象存储（S3/OSS）

### 3.3 日志查询和分析

常用查询（Loki）：

```logql
{job="skills-manager"} |= "error"
```

```logql
{job="skills-manager"} |= "failed to scan skills"
```

命令行排查：

```bash
docker logs --since=30m skills-manager | grep -Ei "error|failed|panic|timeout"
journalctl -u skills-manager --since "30 min ago" | grep -Ei "error|failed|panic|timeout"
```

---

## 4. Prometheus 配置

### 4.1 采集配置示例

`prometheus/prometheus.yml` 建议：

```yaml
global:
  scrape_interval: 15s
  evaluation_interval: 15s
  external_labels:
    monitor: "skills-manager-monitor"

scrape_configs:
  - job_name: "skills-manager"
    metrics_path: "/metrics"
    scrape_interval: 15s
    scrape_timeout: 10s
    static_configs:
      - targets: ["skills-manager:8765"]

  - job_name: "node-exporter"
    static_configs:
      - targets: ["node-exporter:9100"]
```

### 4.2 告警规则建议

`prometheus/alerts.yml` 示例：

```yaml
groups:
  - name: skills-manager.rules
    rules:
      - alert: SkillsManagerDown
        expr: up{job="skills-manager"} == 0
        for: 1m
        labels:
          severity: critical
        annotations:
          summary: "Skills Manager 不可用"
          description: "skills-manager 连续 1 分钟抓取失败"

      - alert: SkillsManagerHighErrorRate
        expr: (sum(rate(http_requests_error_total[5m])) / sum(rate(http_requests_total[5m])) * 100) > 5
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "错误率过高"
          description: "5 分钟错误率超过 5%"

      - alert: SkillsManagerNoTraffic
        expr: increase(http_requests_total[10m]) == 0
        for: 10m
        labels:
          severity: warning
        annotations:
          summary: "服务无流量"
          description: "10 分钟无请求，需确认是否异常"

      - alert: HostDiskLow
        expr: (node_filesystem_avail_bytes / node_filesystem_size_bytes * 100) < 15
        for: 10m
        labels:
          severity: critical
        annotations:
          summary: "磁盘空间不足"
          description: "可用磁盘低于 15%"
```

加载规则：

```yaml
rule_files:
  - /etc/prometheus/alerts.yml
```

---

## 5. Grafana 仪表盘

### 5.1 推荐面板配置

推荐 4 组面板：

- 总览
  - `up{job="skills-manager"}`（Stat）
  - `rate(http_requests_total[1m])`（RPS）
  - `skills_total`（Stat）
- 稳定性
  - `sum(rate(http_requests_error_total[5m])) / sum(rate(http_requests_total[5m])) * 100`（错误率）
  - `increase(http_requests_error_total[5m])`（错误增量）
- 资源
  - CPU、内存、磁盘、网络吞吐（Node Exporter）
- 业务
  - 刷新任务成功/失败次数（日志聚合或自定义指标）
  - `skills/stats` 定时采集后的分类分布

最佳实践：

- 默认时间窗：`Last 6h`
- 统一时区
- 阈值颜色分级（绿/黄/红）
- 面板命名统一（中英文可选，但要一致）

---

## 6. 运维操作手册

### 6.1 常用运维命令

```bash
# 服务状态
docker compose ps

# 应用日志
docker compose logs -f skills-manager

# 健康检查
curl -f http://127.0.0.1:8765/health

# 指标检查
curl -s http://127.0.0.1:8765/metrics | head -n 40

# 业务统计（如启用了 API Key）
curl -H "X-API-Key: <API_KEY>" http://127.0.0.1:8765/api/v1/skills/stats
```

### 6.2 服务启停和重启

```bash
# 启动主服务
docker compose up -d skills-manager

# 启动含监控组件
docker compose --profile monitoring up -d

# 重启主服务
docker compose restart skills-manager

# 停止所有服务
docker compose down
```

二进制 + systemd：

```bash
sudo systemctl status skills-manager
sudo systemctl restart skills-manager
sudo journalctl -u skills-manager -f
```

### 6.3 扩容和缩容

注意：当前数据库为 SQLite，写入并发能力有限，优先垂直扩容。

扩容建议：

- CPU/内存垂直扩容
- 提升磁盘 IOPS
- 分离日志与数据盘

缩容建议：

- 先观察 7 天峰值负载
- 分阶段回收资源，避免一步到位

（仅特定场景）临时扩副本：

```bash
docker compose up -d --scale skills-manager=2
```

### 6.4 故障排查流程

1. 检查可用性：`/health`、`up` 指标  
2. 检查错误率：`http_requests_error_total` 增速  
3. 检查日志：`error/failed/panic/timeout`  
4. 检查依赖：数据库文件、权限、磁盘、挂载路径  
5. 回滚变更：镜像版本或配置  
6. 复盘改进：补告警、补脚本、补测试

快速命令：

```bash
docker inspect skills-manager --format '{{.State.Status}} {{.State.RestartCount}}'
docker exec -it skills-manager sh -c "ls -lh /app/data && df -h"
docker compose logs --since=1h skills-manager | grep -Ei "error|failed|panic|timeout"
```

---

## 7. 告警策略

### 7.1 关键告警阈值

建议分级：

- P1（致命）
  - `up == 0` 持续 1 分钟
  - 健康检查连续失败且不可恢复
- P2（严重）
  - 5 分钟错误率 > 5%
  - 磁盘可用空间 < 10%
- P3（一般）
  - CPU > 80% 持续 10 分钟
  - 可用内存 < 20% 持续 10 分钟

降噪建议：

- 分组：`service + instance + severity`
- 设置抑制规则（避免级联告警）
- 开启恢复通知（Resolved）

### 7.2 告警通知渠道

推荐：

- P1：电话/短信 + 飞书/Slack + On-call
- P2：飞书/Slack + 邮件
- P3：群通知汇总

Alertmanager 示例：

```yaml
route:
  receiver: default
  group_by: ["alertname", "service", "severity"]
  group_wait: 30s
  group_interval: 5m
  repeat_interval: 2h

receivers:
  - name: default
    webhook_configs:
      - url: "https://alert-gateway.example.com/webhook"
```

---

## 8. 备份与恢复

### 8.1 数据库备份

数据库路径（容器内）：`/app/data/skills.db`

在线备份（推荐）：

```bash
docker exec -i skills-manager sh -c \
  'sqlite3 /app/data/skills.db ".backup /app/data/backup/skills-$(date +%F-%H%M%S).db"'
```

冷备（停机复制）：

```bash
docker compose stop skills-manager
cp /opt/skills-manager/data/skills.db /opt/skills-manager/backup/skills-$(date +%F-%H%M%S).db
docker compose start skills-manager
```

完整性校验：

```bash
sqlite3 /opt/skills-manager/backup/skills-YYYY-MM-DD-HHMMSS.db "PRAGMA integrity_check;"
```

### 8.2 配置文件备份

建议备份：

- `config.yaml`
- `.env`（脱敏）
- `docker-compose.yml`
- `prometheus/prometheus.yml`
- `grafana/datasources/prometheus.yml`
- 告警规则与 Grafana Dashboard JSON

打包示例：

```bash
tar -czf /opt/skills-manager/backup/config-$(date +%F-%H%M%S).tar.gz \
  /opt/skills-manager/config \
  /path/to/skills-manager/prometheus \
  /path/to/skills-manager/grafana
```

### 8.3 恢复流程

1. 停止服务：

```bash
docker compose stop skills-manager
```

2. 恢复数据库：

```bash
cp /opt/skills-manager/backup/skills-<timestamp>.db /opt/skills-manager/data/skills.db
```

3. 恢复配置并检查权限：

```bash
chown -R $USER:$USER /opt/skills-manager
chmod 640 /opt/skills-manager/config/config.yaml
```

4. 启动并验证：

```bash
docker compose up -d skills-manager
curl -f http://127.0.0.1:8765/health
curl -H "X-API-Key: <API_KEY>" http://127.0.0.1:8765/api/v1/skills/stats
```

5. 观察 15-30 分钟：

- 错误率是否回落
- 日志是否异常
- 关键 API 是否正常

---

## 最佳实践建议（补充）

- 生产环境统一使用 `release + json` 日志
- 监控与告警先于上线，告警必须可执行
- 每周至少一次备份恢复演练
- 每次发布后观察核心看板 30 分钟
- 后续建议补齐 HTTP 延迟直方图指标，提升时延可观测性
- 建议修正 `skills_total` 指标语义，避免误判业务容量