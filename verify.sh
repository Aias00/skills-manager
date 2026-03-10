#!/bin/bash

# Skills Manager 验证脚本

set -e

PROJECT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$PROJECT_DIR"

echo "🔍 Skills Manager 验证脚本"
echo "=============================="
echo ""

# 1. 检查二进制文件
echo "1️⃣ 检查二进制文件..."
if [ ! -f "bin/skills-manager" ]; then
    echo "❌ 二进制文件不存在"
    echo "📝 运行以下命令构建: go build -o bin/skills-manager ./cmd/server"
    exit 1
fi
echo "✅ 二进制文件存在: bin/skills-manager"
echo ""

# 2. 检查配置文件
echo "2️⃣ 检查配置文件..."
if [ ! -f "config.yaml" ]; then
    echo "❌ config.yaml 不存在"
    echo "📝 运行以下命令创建: cp config.example.yaml config.yaml"
    exit 1
fi
echo "✅ 配置文件存在: config.yaml"
echo ""

# 3. 检查必要的源文件
echo "3️⃣ 检查关键源文件..."
files=(
    "cmd/server/main.go"
    "internal/config/config.go"
    "internal/api/router.go"
    "internal/api/handlers/skills.go"
    "internal/database/database.go"
    "internal/scanner/scanner.go"
    "internal/utils/skill_parser.go"
    "web/public/index.html"
)

all_exist=true
for file in "${files[@]}"; do
    if [ -f "$file" ]; then
        echo "✅ $file"
    else
        echo "❌ $file - 不存在"
        all_exist=false
    fi
done

if [ "$all_exist" = false ]; then
    exit 1
fi
echo ""

# 4. 检查 Go 模块
echo "4️⃣ 检查 Go 模块..."
if [ ! -f "go.mod" ] || [ ! -f "go.sum" ]; then
    echo "❌ Go 模块文件缺失"
    exit 1
fi
echo "✅ go.mod 和 go.sum 存在"
echo ""

# 5. 检查依赖
echo "5️⃣ 检查关键依赖..."
deps=(
    "github.com/go-chi/chi/v5"
    "github.com/spf13/viper"
    "go.uber.org/zap"
    "gopkg.in/yaml.v3"
)

for dep in "${deps[@]}"; do
    if grep -q "$dep" go.mod; then
        echo "✅ $dep"
    else
        echo "❌ $dep - 依赖缺失"
        exit 1
    fi
done
echo ""

# 6. 验证构建（可选）
echo "6️⃣ 验证可执行性..."
if [ -x "bin/skills-manager" ]; then
    echo "✅ 二进制文件可执行"
else
    echo "⚠️  二进制文件没有执行权限"
    echo "📝 运行: chmod +x bin/skills-manager"
fi
echo ""

# 7. 检查 Web UI
echo "7️⃣ 检查 Web UI..."
if [ -f "web/public/index.html" ]; then
    size=$(wc -c < "web/public/index.html")
    if [ "$size" -gt 1000 ]; then
        echo "✅ Web UI 文件存在且大小合理 ($size bytes)"
    else
        echo "❌ Web UI 文件过小，可能未正确生成"
        exit 1
    fi
else
    echo "❌ Web UI 文件不存在"
    exit 1
fi
echo ""

echo "✅ 所有检查通过！"
echo ""
echo "🚀 你可以运行以下命令启动服务："
echo "   ./start.sh"
echo ""
echo "或者直接运行："
echo "   ./bin/skills-manager"
echo ""
echo "启动后访问："
echo "   Web UI: http://localhost:8080"
echo "   API:    http://localhost:8080/api/v1/skills"
echo ""