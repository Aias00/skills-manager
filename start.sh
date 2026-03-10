#!/bin/bash

# Skills Manager 启动脚本

set -e

PROJECT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$PROJECT_DIR"

# 检查是否已构建
if [ ! -f "bin/skills-manager" ]; then
    echo "🔨 Building skills-manager..."
    GO111MODULE=on go build -o bin/skills-manager ./cmd/server
fi

# 检查配置文件
if [ ! -f "config.yaml" ]; then
    echo "⚠️  config.yaml not found, copying from config.example.yaml"
    cp config.example.yaml config.yaml
fi

# 创建必要的目录
mkdir -p bin

echo "🚀 Starting Skills Manager..."
echo "📍 Project directory: $PROJECT_DIR"
echo "📊 Web UI will be available at: http://localhost:8080"
echo ""

# 启动服务
./bin/skills-manager