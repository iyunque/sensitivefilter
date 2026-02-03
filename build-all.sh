#!/bin/bash

echo "敏感词过滤器 跨平台构建工具"
echo "========================================"
echo

# 保存当前目录
CURRENT_DIR=$(pwd)
echo "当前目录: $CURRENT_DIR"
echo

# 检查 Go 编译环境
echo "检查 Go 编译环境..."
if ! command -v go &> /dev/null; then
    echo "错误: 未找到 Go! 请先安装 Go"
    exit 1
fi

go version
echo

# 创建构建目录
BUILD_DIR="bin"
mkdir -p "$BUILD_DIR/linux"
mkdir -p "$BUILD_DIR/windows"
mkdir -p "$BUILD_DIR/darwin"

echo "构建目录结构已创建: $BUILD_DIR/"
echo

# 清理旧构建
echo "清理旧构建..."
go clean
echo

# 构建 Linux 版本
echo "构建 Linux 版本 (amd64)..."
export CGO_ENABLED=0
export GOOS=linux
export GOARCH=amd64
go build -v -ldflags="-s -w" -o "$BUILD_DIR/linux/sensitivefilter" ./cmd

if [ $? -eq 0 ]; then
    echo "✓ Linux 版本构建成功: $BUILD_DIR/linux/sensitivefilter"
    # 复制配置文件
    if [ -f "config/config.yaml" ]; then
        cp "config/config.yaml" "$BUILD_DIR/linux/"
        echo "✓ 配置文件已复制"
    fi
else
    echo "✗ Linux 版本构建失败"
fi
echo

# 构建 Windows 版本
echo "构建 Windows 版本 (amd64)..."
export CGO_ENABLED=0
export GOOS=windows
export GOARCH=amd64
go build -v -ldflags="-s -w" -o "$BUILD_DIR/windows/sensitivefilter.exe" ./cmd

if [ $? -eq 0 ]; then
    echo "✓ Windows 版本构建成功: $BUILD_DIR/windows/sensitivefilter.exe"
    # 复制配置文件
    if [ -f "config/config.yaml" ]; then
        cp "config/config.yaml" "$BUILD_DIR/windows/"
        echo "✓ 配置文件已复制"
    fi
else
    echo "✗ Windows 版本构建失败"
fi
echo

# 构建 macOS 版本
echo "构建 macOS 版本 (amd64)..."
export CGO_ENABLED=0
export GOOS=darwin
export GOARCH=amd64
go build -v -ldflags="-s -w" -o "$BUILD_DIR/darwin/sensitivefilter" ./cmd

if [ $? -eq 0 ]; then
    echo "✓ macOS 版本构建成功: $BUILD_DIR/darwin/sensitivefilter"
    # 复制配置文件
    if [ -f "config/config.yaml" ]; then
        cp "config/config.yaml" "$BUILD_DIR/darwin/"
        echo "✓ 配置文件已复制"
    fi
else
    echo "✗ macOS 版本构建失败"
fi
echo

# 显示构建结果
echo "构建完成!"
echo "========================================"
echo "构建结果:"
echo

# 检查文件大小
echo "Linux 版本:"
if [ -f "$BUILD_DIR/linux/sensitivefilter" ]; then
    ls -lh "$BUILD_DIR/linux/sensitivefilter"
fi
echo

echo "Windows 版本:"
if [ -f "$BUILD_DIR/windows/sensitivefilter.exe" ]; then
    ls -lh "$BUILD_DIR/windows/sensitivefilter.exe"
fi
echo

echo "macOS 版本:"
if [ -f "$BUILD_DIR/darwin/sensitivefilter" ]; then
    ls -lh "$BUILD_DIR/darwin/sensitivefilter"
fi
echo

# 创建 README 文件
cat > "$BUILD_DIR/README.md" << 'EOF'
# 敏感词过滤器 构建版本

## 目录结构
- linux/ - Linux 版本 (amd64)
- windows/ - Windows 版本 (amd64)
- darwin/ - macOS 版本 (amd64)

## 使用方法

### Linux
```bash
# 1. 给予执行权限
chmod +x sensitivefilter

# 2. 运行服务
./sensitivefilter

# 3. 访问 Web 界面
# 打开浏览器访问: http://localhost:8080
# 默认管理员账号: admin / admin123
```

### Windows
```bash
# 1. 运行服务
sensitivefilter.exe

# 2. 访问 Web 界面
# 打开浏览器访问: http://localhost:8080
# 默认管理员账号: admin / admin123
```

### macOS
```bash
# 1. 给予执行权限
chmod +x sensitivefilter

# 2. 运行服务
./sensitivefilter

# 3. 访问 Web 界面
# 打开浏览器访问: http://localhost:8080
# 默认管理员账号: admin / admin123
```

## 配置文件
每个目录下都包含 config.yaml 配置文件，可以根据需要修改：
- 数据库连接信息
- 服务器端口
- 敏感词同步间隔
- 日志配置等

## 注意事项
1. 首次运行会自动创建数据库和表结构
2. 默认使用 MySQL 数据库，请确保MySQL服务已启动
3. 服务启动后会自动加载敏感词到内存
4. 配置文件中的数据库连接信息需要根据实际情况修改

## API 接口
- 文本检查: POST /api/v1/check
- 文本过滤: POST /api/v1/filter
- 文本替换: POST /api/v1/replace
- 敏感词管理: GET/POST/PUT/DELETE /api/v1/words
- 用户认证: POST /api/v1/auth/login

详细 API 文档请参考项目文档。
EOF

echo "使用说明已创建: $BUILD_DIR/README.md"
echo
echo "所有构建已完成!"
echo "========================================"