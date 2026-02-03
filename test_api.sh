#!/bin/bash

# 敏感词过滤API测试脚本
# 使用方法：./test_api.sh

API_URL="http://localhost:8080/api/v1"

# 检查服务是否运行
check_service() {
    echo "检查服务状态..."
    curl -s "$API_URL/health" | jq .
    echo ""
}

# 测试敏感词检查
test_check() {
    echo "测试敏感词检查..."
    
    # 测试1：包含敏感词的文本
    echo "测试1：包含敏感词的文本"
    curl -s -X POST "$API_URL/check" \
        -H "Content-Type: application/json" \
        -d '{"text": "这是一个包含习近平和共产党的测试文本"}' | jq .
    echo ""
    
    # 测试2：不包含敏感词的文本
    echo "测试2：不包含敏感词的文本"
    curl -s -X POST "$API_URL/check" \
        -H "Content-Type: application/json" \
        -d '{"text": "这是一个正常的测试文本"}' | jq .
    echo ""
}

# 测试敏感词过滤
test_filter() {
    echo "测试敏感词过滤..."
    
    # 测试1：默认替换字符
    echo "测试1：默认替换字符"
    curl -s -X POST "$API_URL/filter" \
        -H "Content-Type: application/json" \
        -d '{"text": "这是一个包含色情和赌博的测试文本"}' | jq .
    echo ""
    
    # 测试2：自定义替换字符
    echo "测试2：自定义替换字符"
    curl -s -X POST "$API_URL/filter" \
        -H "Content-Type: application/json" \
        -d '{"text": "这是一个包含色情和赌博的测试文本", "replace_char": "#"}' | jq .
    echo ""
}

# 测试敏感词管理
test_word_management() {
    echo "测试敏感词管理..."
    
    # 获取敏感词列表
    echo "获取敏感词列表"
    curl -s "$API_URL/words?page=1&page_size=5" | jq .
    echo ""
    
    # 获取分类
    echo "获取分类"
    curl -s "$API_URL/categories" | jq .
    echo ""
}

# 测试统计信息
test_stats() {
    echo "测试统计信息..."
    curl -s "$API_URL/stats" | jq .
    echo ""
}

# 测试同步功能
test_sync() {
    echo "测试同步功能..."
    curl -s -X POST "$API_URL/sync" | jq .
    echo ""
}

# 主测试流程
main() {
    echo "开始敏感词过滤API测试"
    echo "======================"
    
    # 检查服务状态
    check_service
    
    # 测试敏感词检查
    test_check
    
    # 测试敏感词过滤
    test_filter
    
    # 测试敏感词管理
    test_word_management
    
    # 测试统计信息
    test_stats
    
    # 测试同步功能
    test_sync
    
    echo "测试完成！"
}

# 检查jq是否安装
if ! command -v jq &> /dev/null; then
    echo "错误：jq未安装，请先安装jq"
    echo "Ubuntu/Debian: sudo apt-get install jq"
    echo "macOS: brew install jq"
    echo "Windows: 下载 https://stedolan.github.io/jq/download/"
    exit 1
fi

# 运行主测试
main