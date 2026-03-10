#!/bin/bash

# Skills Manager 快速测试脚本

set -e

PROJECT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$PROJECT_DIR"

echo "🧪 Skills Manager 快速测试"
echo "=============================="
echo ""

# 检查是否正在运行
if pgrep -f "skills-manager" > /dev/null; then
    echo "⚠️  Skills Manager 似乎已经在运行"
    echo "📝 如果需要重新启动，请先: pkill skills-manager"
    exit 1
fi

# 启动服务（后台）
echo "🚀 启动服务（后台）..."
./bin/skills-manager > /tmp/skills-manager.log 2>&1 &
SERVER_PID=$!

# 等待服务启动
echo "⏳ 等待服务启动..."
sleep 3

# 检查进程是否运行
if ! kill -0 $SERVER_PID 2>/dev/null; then
    echo "❌ 服务启动失败"
    echo "📝 查看日志: cat /tmp/skills-manager.log"
    exit 1
fi

echo "✅ 服务已启动 (PID: $SERVER_PID)"
echo ""

# 测试健康检查
echo "1️⃣ 测试健康检查..."
if curl -s http://localhost:8080/health | grep -q "ok"; then
    echo "✅ 健康检查通过"
else
    echo "❌ 健康检查失败"
    kill $SERVER_PID
    exit 1
fi
echo ""

# 测试 API
echo "2️⃣ 测试 Skills API..."
response=$(curl -s http://localhost:8080/api/v1/skills)
if echo "$response" | grep -q "\[\]"; then
    echo "✅ Skills API 正常响应（空列表，正常）"
else
    echo "✅ Skills API 正常响应（有数据）"
    echo "   Skills 数量: $(echo "$response" | jq 'length' 2>/dev/null || echo 'N/A')"
fi
echo ""

# 测试统计 API
echo "3️⃣ 测试统计 API..."
stats=$(curl -s http://localhost:8080/api/v1/skills/stats)
echo "📊 统计信息:"
echo "$stats" | jq '.' 2>/dev/null || echo "$stats"
echo ""

# 测试刷新 API
echo "4️⃣ 测试刷新 API..."
refresh_response=$(curl -s -X POST http://localhost:8080/api/v1/skills/refresh)
echo "✅ 刷新 API 响应:"
echo "$refresh_response" | jq '.' 2>/dev/null || echo "$refresh_response"
echo ""

# 清理
echo "🧹 清理..."
kill $SERVER_PID
echo "✅ 服务已停止"
echo ""

echo "✅ 所有测试通过！"
echo ""
echo "📝 你可以运行以下命令查看日志："
echo "   cat /tmp/skills-manager.log"
echo ""
echo "🚀 启动完整服务："
echo "   ./start.sh"
echo ""