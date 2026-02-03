# 敏感词过滤API服务

基于Golang Gin框架的敏感词过滤API服务，支持高效的内存Trie树过滤和数据库存储。

## 功能特性

- ✅ 高性能Trie树敏感词过滤算法
- ✅ 支持数万级别敏感词快速识别
- ✅ MySQL数据库存储敏感词和分类
- ✅ 启动时自动加载敏感词到内存
- ✅ 定时从数据库同步敏感词
- ✅ RESTful API接口
- ✅ 完整的敏感词管理功能
- ✅ 健康检查和统计信息
- ✅ 配置文件和环境变量支持
- ✅ 优雅关闭和重启

## 系统要求

- Go 1.18+
- MySQL 5.7+
- Git

## 快速开始

### 1. 克隆项目

```bash
git clone <repository-url>
cd sensitivefilter
```

### 2. 配置数据库

创建MySQL数据库：

```sql
CREATE DATABASE sensitive_filter CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

### 3. 修改配置文件

编辑 `config/config.yaml` 文件，更新数据库连接信息：

```yaml
database:
  host: "localhost"
  port: 3306
  username: "root"
  password: "your_password"
  database: "sensitive_filter"
```

### 4. 安装依赖

```bash
go mod download
```

### 5. 运行服务

```bash
go run cmd/main.go
```

服务将在 `http://localhost:8080` 启动。

## API接口文档

### 基础信息

- `GET /` - 服务状态
- `GET /api/v1/health` - 健康检查

### 敏感词检查

#### 检查文本是否包含敏感词
```
POST /api/v1/check
Content-Type: application/json

{
  "text": "测试文本包含敏感词"
}
```

响应示例：
```json
{
  "contains_sensitive": true,
  "matches": [
    {
      "word": "敏感词",
      "category": "政治",
      "level": 3,
      "start": 4,
      "end": 7
    }
  ],
  "filtered_text": "测试文本包含***",
  "stats": {
    "memory_word_count": 100,
    "last_sync_time": "2026-01-30 12:30:00"
  }
}
```

#### 过滤文本中的敏感词
```
POST /api/v1/filter
Content-Type: application/json

{
  "text": "测试文本包含敏感词",
  "replace_char": "*"
}
```

#### 替换文本中的敏感词
```
POST /api/v1/replace
Content-Type: application/json

{
  "text": "测试文本包含敏感词"
}
```

### 敏感词管理

#### 获取敏感词列表
```
GET /api/v1/words?page=1&page_size=20&keyword=测试&category=政治
```

#### 添加敏感词
```
POST /api/v1/words
Content-Type: application/json

{
  "word": "测试词",
  "category": "测试",
  "level": 1,
  "remark": "测试备注"
}
```

#### 更新敏感词
```
PUT /api/v1/words/{id}
Content-Type: application/json

{
  "word": "更新词",
  "category": "测试",
  "level": 2,
  "remark": "更新备注",
  "is_active": true
}
```

#### 删除敏感词
```
DELETE /api/v1/words/{id}
```

#### 批量添加敏感词
```
POST /api/v1/words/batch
Content-Type: application/json

{
  "words": ["词1", "词2", "词3"],
  "category": "批量",
  "level": 1
}
```

### 分类管理

#### 获取所有分类
```
GET /api/v1/categories
```

### 系统管理

#### 获取统计信息
```
GET /api/v1/stats
```

#### 立即同步敏感词
```
POST /api/v1/sync
```

## 配置说明

### 配置文件位置
- 主配置文件：`config/config.yaml`
- 环境变量：`SENSITIVE_FILTER_` 前缀

### 主要配置项

```yaml
server:
  port: 8080                    # 服务器端口
  mode: "debug"                 # 运行模式：debug/release/test

database:
  host: "localhost"             # 数据库主机
  port: 3306                    # 数据库端口
  username: "root"              # 数据库用户名
  password: "password"          # 数据库密码
  database: "sensitive_filter"  # 数据库名称

filter:
  sync_interval: "0 */30 * * * *"  # 同步间隔（cron表达式）
  auto_reload: true              # 是否自动重新加载
  replace_char: "*"              # 默认替换字符
```

### 环境变量示例

```bash
export SENSITIVE_FILTER_SERVER_PORT=8080
export SENSITIVE_FILTER_DATABASE_HOST=localhost
export SENSITIVE_FILTER_DATABASE_USERNAME=root
export SENSITIVE_FILTER_DATABASE_PASSWORD=your_password
```

## 项目结构

```
sensitivefilter/
├── cmd/
│   └── main.go                 # 程序入口
├── config/
│   ├── config.go               # 配置加载器
│   └── config.yaml             # 配置文件
├── internal/
│   ├── models/                 # 数据模型
│   │   └── sensitive_word.go
│   ├── service/                # 业务逻辑
│   │   ├── database.go
│   │   ├── filter_service.go
│   │   └── types.go
│   ├── handler/                # HTTP处理器
│   │   └── api_handler.go
│   └── middleware/             # 中间件
├── pkg/
│   └── trie/                   # Trie树算法
│       └── trie.go
├── go.mod                      # Go模块定义
├── go.sum                      # 依赖校验
└── README.md                   # 项目说明
```

## 性能特点

### Trie树算法优势
- **高效匹配**：O(n)时间复杂度，n为文本长度
- **内存优化**：共享前缀，减少内存占用
- **快速查找**：支持快速查找和替换
- **批量操作**：支持批量添加和删除

### 内存管理
- 启动时加载所有敏感词到内存
- 定时同步数据库更新
- 支持手动立即同步
- 内存使用统计和监控

### 数据库设计
- 支持敏感词分类和级别
- 软删除机制
- 分页查询优化
- 索引优化查询性能

## 部署指南

### 开发环境
```bash
# 1. 安装Go
# 2. 安装MySQL
# 3. 配置数据库
# 4. 运行服务
go run cmd/main.go
```

### 生产环境
```bash
# 1. 编译项目
go build -o sensitivefilter cmd/main.go

# 2. 创建服务配置文件
cp config/config.yaml config/production.yaml

# 3. 使用systemd管理服务
sudo cp sensitivefilter.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable sensitivefilter
sudo systemctl start sensitivefilter
```

### Docker部署
```dockerfile
FROM golang:1.18-alpine AS builder
WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o sensitivefilter cmd/main.go

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/sensitivefilter .
COPY config/config.yaml ./config/
EXPOSE 8080
CMD ["./sensitivefilter"]
```

## 测试

### 单元测试
```bash
go test ./...
```

### API测试
使用curl测试API：

```bash
# 检查文本
curl -X POST http://localhost:8080/api/v1/check \
  -H "Content-Type: application/json" \
  -d '{"text": "测试文本"}'

# 过滤文本
curl -X POST http://localhost:8080/api/v1/filter \
  -H "Content-Type: application/json" \
  -d '{"text": "测试文本包含敏感词"}'

# 获取统计信息
curl http://localhost:8080/api/v1/stats
```

## 故障排除

### 常见问题

1. **数据库连接失败**
   - 检查数据库配置
   - 确认MySQL服务运行状态
   - 验证用户名和密码

2. **服务启动失败**
   - 检查端口是否被占用
   - 查看日志输出
   - 验证配置文件格式

3. **敏感词未生效**
   - 检查数据库是否有数据
   - 查看同步日志
   - 确认敏感词是否启用

### 日志查看
```bash
# 查看服务日志
journalctl -u sensitivefilter -f

# 查看数据库日志
tail -f /var/log/mysql/error.log
```

## 贡献指南

1. Fork项目
2. 创建功能分支
3. 提交更改
4. 推送到分支
5. 创建Pull Request

## 许可证

MIT License

## 联系方式

如有问题或建议，请提交Issue或联系维护者。