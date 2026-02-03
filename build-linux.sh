#!/bin/bash

echo "敏感词过滤器 Linux 构建工具"
echo "========================================"
echo

# 保存当前目录
CURRENT_DIR=$(pwd)
echo "当前目录: $CURRENT_DIR"
echo

# 检查 Web 目录是否存在
if [ -d "web" ]; then
    echo "找到 web 目录，开始构建 Web 工程..."
    echo
    
    cd web
    
    # 检查 package.json
    if [ ! -f "package.json" ]; then
        echo "错误: web 目录下没有 package.json"
        cd "$CURRENT_DIR"
        exit 1
    fi
    
    # 检查 npm 是否安装
    if ! command -v npm &> /dev/null; then
        echo "错误: 未找到 npm! 请先安装 Node.js"
        cd "$CURRENT_DIR"
        exit 1
    fi
    
    # 显示 npm 和 node 版本
    echo "Node.js 环境:"
    node --version
    npm --version
    echo
    
    # 安装依赖
    echo "安装 npm 依赖..."
    npm install
    
    if [ $? -ne 0 ]; then
        echo "错误: npm install 失败!"
        cd "$CURRENT_DIR"
        exit 1
    fi
    
    echo "安装完成"
    echo
    
    # 构建 Web 工程
    echo "开始构建 Web 工程..."
    echo "运行: npm run build"
    echo
    
    npm run build
    
    if [ $? -ne 0 ]; then
        echo "错误: npm run build 失败!"
        cd "$CURRENT_DIR"
        exit 1
    fi
    
    echo "Web 工程构建成功!"
    echo
    
    # 返回到原目录
    cd "$CURRENT_DIR"
else
    echo "未找到 web 目录，跳过 Web 构建"
    echo
fi

# 检查 Go 编译环境
echo "检查 Go 编译环境..."
echo

echo "Go 环境:"
go version
echo

# 清理
echo "清理旧构建..."
go clean
if [ -f "sensitivefilter" ]; then
    rm -f sensitivefilter
fi
echo

# 设置环境变量
export CGO_ENABLED=0
export GOOS=linux
export GOARCH=amd64

# 构建
echo "正在构建 Linux 版本..."
go build -v -ldflags="-s -w" -o sensitivefilter ./cmd

if [ $? -ne 0 ]; then
    echo
    echo "构建失败! 尝试使用详细模式..."
    echo
    go build -x -v -o sensitivefilter ./cmd
    exit 1
fi

echo
echo "构建成功!"
echo

# 检查文件
echo "检查生成的文件..."
ls -lh sensitivefilter
echo

# 测试文件类型
echo "文件信息:"
file sensitivefilter
echo

# 检查依赖
echo "检查动态库依赖..."
if command -v ldd &> /dev/null; then
    ldd sensitivefilter 2>/dev/null || echo "可能是静态链接"
elif command -v readelf &> /dev/null; then
    readelf -d sensitivefilter | grep NEEDED
else
    echo "无法检查依赖，请确保安装了 ldd 或 readelf"
fi
echo

echo "Linux 构建完成!"
echo "可执行文件: sensitivefilter"
echo "运行方式: ./sensitivefilter"
echo

# 创建启动脚本
echo "创建启动脚本..."
cat > start.sh << 'EOF'
#!/bin/bash

# 敏感词过滤器启动脚本
# 使用方法: ./start.sh [端口]

PORT=${1:-8080}

echo "启动敏感词过滤器服务..."
echo "端口: $PORT"
echo "Web界面: http://localhost:$PORT"
echo "API接口: http://localhost:$PORT/api/v1"
echo

# 设置环境变量
export PORT=$PORT

# 启动服务
./sensitivefilter
EOF

chmod +x start.sh
echo "启动脚本已创建: start.sh"
echo "使用方法: ./start.sh [端口号，默认8080]"
echo