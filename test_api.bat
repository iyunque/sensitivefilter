@echo off
chcp 65001 >nul
setlocal enabledelayedexpansion

REM 敏感词过滤API测试脚本（Windows版本）
REM 使用方法：test_api.bat

set API_URL=http://localhost:8080/api/v1

echo 开始敏感词过滤API测试
echo ======================

REM 检查服务是否运行
echo 检查服务状态...
curl -s "%API_URL%/health"
echo.

REM 测试敏感词检查
echo 测试敏感词检查...
echo.

echo 测试1：包含敏感词的文本
curl -s -X POST "%API_URL%/check" ^
    -H "Content-Type: application/json" ^
    -d "{\"text\": \"这是一个包含习近平和共产党的测试文本\"}"
echo.
echo.

echo 测试2：不包含敏感词的文本
curl -s -X POST "%API_URL%/check" ^
    -H "Content-Type: application/json" ^
    -d "{\"text\": \"这是一个正常的测试文本\"}"
echo.
echo.

REM 测试敏感词过滤
echo 测试敏感词过滤...
echo.

echo 测试1：默认替换字符
curl -s -X POST "%API_URL%/filter" ^
    -H "Content-Type: application/json" ^
    -d "{\"text\": \"这是一个包含色情和赌博的测试文本\"}"
echo.
echo.

echo 测试2：自定义替换字符
curl -s -X POST "%API_URL%/filter" ^
    -H "Content-Type: application/json" ^
    -d "{\"text\": \"这是一个包含色情和赌博的测试文本\", \"replace_char\": \"#\"}"
echo.
echo.

REM 测试敏感词管理
echo 测试敏感词管理...
echo.

echo 获取敏感词列表
curl -s "%API_URL%/words?page=1&page_size=5"
echo.
echo.

echo 获取分类
curl -s "%API_URL%/categories"
echo.
echo.

REM 测试统计信息
echo 测试统计信息...
curl -s "%API_URL%/stats"
echo.
echo.

REM 测试同步功能
echo 测试同步功能...
curl -s -X POST "%API_URL%/sync"
echo.
echo.

echo 测试完成！
pause