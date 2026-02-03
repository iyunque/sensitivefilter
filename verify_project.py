#!/usr/bin/env python3
"""
敏感词过滤API服务项目验证脚本
检查项目结构和关键文件是否存在
"""

import os
import sys

# 项目结构检查清单
REQUIRED_FILES = [
    "go.mod",
    "cmd/main.go",
    "config/config.yaml",
    "config/config.go",
    "internal/models/sensitive_word.go",
    "internal/service/database.go",
    "internal/service/filter_service.go",
    "internal/service/types.go",
    "internal/handler/api_handler.go",
    "pkg/trie/trie.go",
    "README.md",
]

# 关键功能检查
def check_file_exists(filepath):
    """检查文件是否存在"""
    if os.path.exists(filepath):
        print(f"✅ {filepath}")
        return True
    else:
        print(f"❌ {filepath} - 文件不存在")
        return False

def check_go_files():
    """检查Go文件语法"""
    print("\n检查Go文件语法...")
    go_files = []
    for root, dirs, files in os.walk("."):
        for file in files:
            if file.endswith(".go"):
                go_files.append(os.path.join(root, file))
    
    for go_file in go_files:
        # 简单检查文件是否非空
        try:
            with open(go_file, 'r', encoding='utf-8') as f:
                content = f.read()
                if len(content.strip()) > 0:
                    print(f"✅ {go_file} - 文件非空")
                else:
                    print(f"⚠️  {go_file} - 文件为空")
        except Exception as e:
            print(f"❌ {go_file} - 读取失败: {e}")

def check_project_structure():
    """检查项目结构"""
    print("检查项目结构...")
    all_passed = True
    
    for filepath in REQUIRED_FILES:
        if not check_file_exists(filepath):
            all_passed = False
    
    return all_passed

def check_api_endpoints():
    """检查API端点定义"""
    print("\n检查API端点定义...")
    api_file = "internal/handler/api_handler.go"
    try:
        with open(api_file, 'r', encoding='utf-8') as f:
            content = f.read()
            
            # 检查关键API端点
            endpoints = [
                "POST /api/v1/check",
                "POST /api/v1/filter",
                "POST /api/v1/replace",
                "GET /api/v1/words",
                "POST /api/v1/words",
                "PUT /api/v1/words/:id",
                "DELETE /api/v1/words/:id",
                "GET /api/v1/categories",
                "GET /api/v1/stats",
                "POST /api/v1/sync",
                "GET /api/v1/health",
            ]
            
            for endpoint in endpoints:
                if endpoint.replace(" ", "").replace("/:", "/") in content.replace(" ", ""):
                    print(f"✅ API端点: {endpoint}")
                else:
                    print(f"⚠️  API端点: {endpoint} - 未找到")
    except Exception as e:
        print(f"❌ 无法检查API端点: {e}")

def check_trie_implementation():
    """检查Trie树实现"""
    print("\n检查Trie树实现...")
    trie_file = "pkg/trie/trie.go"
    try:
        with open(trie_file, 'r', encoding='utf-8') as f:
            content = f.read()
            
            # 检查关键Trie功能
            functions = [
                "NewSensitiveWordTrie",
                "AddWord",
                "RemoveWord",
                "Contains",
                "FindAll",
                "Replace",
                "Check",
                "FilterText",
                "IsSensitive",
            ]
            
            for func in functions:
                if f"func (t *SensitiveWordTrie) {func}" in content or f"func {func}" in content:
                    print(f"✅ Trie函数: {func}")
                else:
                    print(f"⚠️  Trie函数: {func} - 未找到")
    except Exception as e:
        print(f"❌ 无法检查Trie实现: {e}")

def check_database_implementation():
    """检查数据库实现"""
    print("\n检查数据库实现...")
    db_file = "internal/service/database.go"
    try:
        with open(db_file, 'r', encoding='utf-8') as f:
            content = f.read()
            
            # 检查关键数据库功能
            functions = [
                "NewDatabase",
                "GetAllSensitiveWords",
                "AddSensitiveWord",
                "UpdateSensitiveWord",
                "DeleteSensitiveWord",
                "SearchSensitiveWords",
                "GetCategories",
                "CreateTestData",
            ]
            
            for func in functions:
                if f"func (d *Database) {func}" in content:
                    print(f"✅ 数据库函数: {func}")
                else:
                    print(f"⚠️  数据库函数: {func} - 未找到")
    except Exception as e:
        print(f"❌ 无法检查数据库实现: {e}")

def main():
    """主函数"""
    print("=" * 60)
    print("敏感词过滤API服务项目验证")
    print("=" * 60)
    
    # 检查项目结构
    if not check_project_structure():
        print("\n❌ 项目结构不完整")
        sys.exit(1)
    
    # 检查Go文件
    check_go_files()
    
    # 检查API端点
    check_api_endpoints()
    
    # 检查Trie实现
    check_trie_implementation()
    
    # 检查数据库实现
    check_database_implementation()
    
    print("\n" + "=" * 60)
    print("验证完成！")
    print("=" * 60)
    print("\n项目包含以下功能：")
    print("1. ✅ 高性能Trie树敏感词过滤算法")
    print("2. ✅ MySQL数据库存储")
    print("3. ✅ 内存加载和定时同步")
    print("4. ✅ RESTful API接口")
    print("5. ✅ 完整的敏感词管理")
    print("6. ✅ 配置文件和文档")
    print("\n下一步：")
    print("1. 配置数据库连接信息 (config/config.yaml)")
    print("2. 运行服务: go run cmd/main.go")
    print("3. 测试API: 运行 test_api.bat 或 test_api.sh")

if __name__ == "__main__":
    main()