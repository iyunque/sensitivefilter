# 敏感词过滤API服务

基于Golang Gin框架的敏感词过滤API服务，支持高效的内存Trie树过滤和数据库存储。

## 功能特性

- ✅ 高性能Trie树敏感词过滤算法
- ✅ 支持数万级别敏感词快速识别
- ✅ 支持MySQL和SQLite数据库存储
- ✅ 启动时自动加载敏感词到内存
- ✅ 定时从数据库同步敏感词
- ✅ RESTful API接口
- ✅ 完整的敏感词管理功能
- ✅ 健康检查和统计信息
- ✅ 配置文件和环境变量支持
- ✅ 优雅关闭和重启

![](home.png)


## 系统要求

- Go 1.18+
- 数据库（二选一）：
  - MySQL 5.7+（推荐生产环境）
  - SQLite 3.x（推荐开发环境）
- Git

## 快速开始

### 1. 克隆项目

```bash
git clone <repository-url>
cd sensitivefilter
```

### 2. 配置数据库

根据您的需求选择数据库类型：

#### 选项一：使用MySQL（推荐生产环境）
创建MySQL数据库：

```sql
CREATE DATABASE sensitive_filter CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

#### 选项二：使用SQLite（推荐开发环境）
无需额外安装，SQLite数据库文件将自动创建。

### 3. 修改配置文件

编辑 `config/config.yaml` 文件，根据您的数据库选择更新配置：

#### MySQL配置示例：
```yaml
database:
  type: "mysql"  # 数据库类型
  host: "localhost"
  port: 3306
  username: "root"
  password: "your_password"
  database: "sensitive_filter"
```

#### SQLite配置示例：
```yaml
database:
  type: "sqlite"  # 数据库类型
  database: "data/sensitive_filter.db"  # SQLite数据库文件路径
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

## 安装部署指南

### 后端服务部署

#### 开发环境
```bash
# 1. 安装Go
# 2. 选择数据库：
#    - 使用MySQL：安装MySQL并配置
#    - 使用SQLite：无需额外安装
# 3. 配置数据库（编辑config/config.yaml）
# 4. 运行服务
go run cmd/main.go
```

#### 生产环境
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

#### Docker部署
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

### 前端管理UI部署

#### 前端技术栈
- **框架**: Vue 3 + Composition API
- **UI组件库**: Element Plus
- **状态管理**: Vuex 4
- **路由**: Vue Router 4
- **HTTP客户端**: Axios
- **构建工具**: Vue CLI

#### 开发环境
```bash
# 1. 进入前端目录
cd web

# 2. 安装Node.js依赖
npm install

# 3. 启动开发服务器
npm run serve
```

开发服务器将在 `http://localhost:3000` 启动，并自动代理API请求到后端服务。

#### 生产环境构建
```bash
# 1. 进入前端目录
cd web

# 2. 安装依赖（如果尚未安装）
npm install

# 3. 构建生产版本
npm run build
```

构建完成后，静态文件将生成在 `web/dist` 目录中。

#### 集成部署方案

##### 方案一：前后端分离部署（推荐）
1. **后端服务**：部署在 `http://api.yourdomain.com:8080`
2. **前端静态文件**：部署在Nginx或CDN，访问地址为 `http://admin.yourdomain.com`
3. **配置前端API代理**：修改 `web/vue.config.js` 中的代理配置：
```javascript
devServer: {
  proxy: {
    '/api': {
      target: 'http://api.yourdomain.com:8080', // 后端API地址
      changeOrigin: true
    }
  }
}
```

##### 方案二：一体化部署
将前端构建的静态文件放在后端服务的静态目录中，通过后端服务提供前端页面：

1. **构建前端**：
```bash
cd web
npm run build
```

2. **配置后端静态文件服务**：
在Go后端代码中添加静态文件服务（如果尚未支持）：
```go
// 在main.go中添加
router.Static("/admin", "./web/dist")
router.StaticFile("/admin", "./web/dist/index.html")
```

3. **访问管理界面**：
通过 `http://yourdomain.com:8080/admin` 访问管理后台

##### 方案三：Docker一体化部署
创建包含前后端的Docker镜像：

```dockerfile
# 构建前端
FROM node:18-alpine AS frontend-builder
WORKDIR /app
COPY web/package*.json ./
RUN npm install
COPY web/ .
RUN npm run build

# 构建后端
FROM golang:1.18-alpine AS backend-builder
WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o sensitivefilter cmd/main.go

# 最终镜像
FROM alpine:latest
WORKDIR /app

# 复制后端二进制文件
COPY --from=backend-builder /app/sensitivefilter .
COPY config/config.yaml ./config/

# 复制前端静态文件
COPY --from=frontend-builder /app/dist ./web/dist

# 暴露端口
EXPOSE 8080

# 启动命令
CMD ["./sensitivefilter"]
```

#### 环境配置

##### 开发环境配置
1. **API地址配置**：前端开发时默认代理到 `http://localhost:8080`
2. **环境变量**：可通过 `.env` 文件配置：
```env
VUE_APP_API_BASE_URL=http://localhost:8080/api/v1
VUE_APP_TITLE=敏感词过滤系统管理后台
```

##### 生产环境配置
1. **修改API地址**：在构建前设置环境变量：
```bash
export VUE_APP_API_BASE_URL=https://api.yourdomain.com/api/v1
npm run build
```

2. **Nginx配置示例**：
```nginx
server {
    listen 80;
    server_name admin.yourdomain.com;
    
    location / {
        root /path/to/web/dist;
        index index.html;
        try_files $uri $uri/ /index.html;
    }
    
    location /api/ {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }
}
```

#### 常见问题

1. **前端无法连接后端API**
   - 检查后端服务是否运行
   - 验证代理配置是否正确
   - 检查CORS配置

2. **构建失败**
   - 检查Node.js版本（需要Node.js 16+）
   - 清理node_modules重新安装：`rm -rf node_modules && npm install`
   - 检查网络连接

3. **静态资源404错误**
   - 检查publicPath配置
   - 验证Nginx或Web服务器配置
   - 确保dist目录存在且文件完整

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
  type: "mysql"                 # 数据库类型：mysql 或 sqlite
  # MySQL配置（当type为mysql时生效）
  host: "localhost"             # 数据库主机
  port: 3306                    # 数据库端口
  username: "root"              # 数据库用户名
  password: "password"          # 数据库密码
  database: "sensitive_filter"  # 数据库名称
  # SQLite配置（当type为sqlite时生效）
  # database: "data/sensitive_filter.db"  # SQLite数据库文件路径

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

## 使用指南

### 项目结构

```
sensitivefilter/
├── cmd/
│   └── main.go                 # 程序入口
├── config/
│   ├── config.go               # 配置加载器
│   └── config.yaml             # 配置文件
├── internal/
│   ├── models/                 # 数据模型
│   │   ├── sensitive_word.go
│   │   ├── category.go
│   │   ├── user.go
│   │   └── login_log.go
│   ├── service/                # 业务逻辑
│   │   ├── database.go
│   │   ├── filter_service.go
│   │   ├── user_service.go
│   │   └── types.go
│   ├── handler/                # HTTP处理器
│   │   ├── api_handler.go
│   │   ├── category_handler.go
│   │   └── user_handler.go
│   ├── middleware/             # 中间件
│   │   ├── auth.go
│   │   └── i18n.go
│   └── i18n/                   # 国际化
│       └── messages.go
├── pkg/
│   └── trie/                   # Trie树算法
│       └── trie.go
├── web/                        # 前端管理UI
│   ├── src/
│   │   ├── api/               # API接口
│   │   ├── components/        # 公共组件
│   │   ├── router/           # 路由配置
│   │   ├── store/            # Vuex状态管理
│   │   ├── views/            # 页面组件
│   │   ├── i18n/             # 国际化
│   │   ├── App.vue           # 根组件
│   │   └── main.js           # 入口文件
│   ├── package.json          # 依赖配置
│   ├── vue.config.js         # Vue配置
│   └── README.md             # 前端说明文档
├── test/                      # 测试文件
├── go.mod                     # Go模块定义
├── go.sum                     # 依赖校验
└── README.md                  # 项目说明
```

### SQLite支持

#### SQLite优势
- **零配置**：无需安装数据库服务
- **轻量级**：单个文件存储所有数据
- **便携性**：数据库文件易于备份和迁移
- **开发友好**：适合开发和测试环境

#### 使用场景
- **开发环境**：快速搭建开发环境
- **测试环境**：简化测试配置
- **小型部署**：轻量级应用部署
- **原型验证**：快速验证功能

#### 配置说明
SQLite配置非常简单，只需在配置文件中指定数据库类型和文件路径：

```yaml
database:
  type: "sqlite"
  database: "data/sensitive_filter.db"  # 数据库文件路径
```

系统会自动创建data目录和数据库文件，并初始化表结构。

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

## 数据库设计

### 用户表 (users)
```sql
CREATE TABLE users (
    id INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    username VARCHAR(50) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL,
    email VARCHAR(100) UNIQUE,
    avatar VARCHAR(500),
    role VARCHAR(20) DEFAULT 'user',
    is_active BOOLEAN DEFAULT TRUE,
    last_login TIMESTAMP NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_users_username (username),
    INDEX idx_users_email (email)
);
```

### 敏感词表 (sensitive_words)
```sql
CREATE TABLE sensitive_words (
    id INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    word VARCHAR(100) NOT NULL UNIQUE,
    category VARCHAR(50) NOT NULL,  -- 兼容旧字段
    category_id INT UNSIGNED,
    level TINYINT DEFAULT 1,
    is_active BOOLEAN DEFAULT TRUE,
    remark TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_sensitive_words_word (word),
    INDEX idx_sensitive_words_category (category),
    INDEX idx_sensitive_words_category_id (category_id),
    FOREIGN KEY (category_id) REFERENCES categories(id) ON DELETE SET NULL
);
```

### 分类表 (categories)
```sql
CREATE TABLE categories (
    id INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(50) NOT NULL UNIQUE,
    label VARCHAR(50) NOT NULL,
    sort_order INT DEFAULT 0,
    remark VARCHAR(500),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_categories_name (name)
);
```

### 登录日志表 (login_logs)
```sql
CREATE TABLE login_logs (
    id INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    user_id INT UNSIGNED NOT NULL,
    username VARCHAR(50) NOT NULL,
    ip_address VARCHAR(45),
    user_agent TEXT,
    login_time TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    success BOOLEAN DEFAULT TRUE,
    INDEX idx_login_logs_user_id (user_id),
    INDEX idx_login_logs_login_time (login_time),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);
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
   - MySQL：
     - 检查数据库配置
     - 确认MySQL服务运行状态
     - 验证用户名和密码
   - SQLite：
     - 检查数据库文件路径权限
     - 确认文件路径是否正确
     - 确保data目录存在

2. **服务启动失败**
   - 检查端口是否被占用
   - 查看日志输出
   - 验证配置文件格式

3. **敏感词未生效**
   - 检查数据库是否有数据
   - 查看同步日志
   - 确认敏感词是否启用

4. **SQLite数据库文件问题**
   - 确保data目录存在且有写入权限
   - 检查数据库文件是否被其他进程占用
   - 确认数据库文件路径配置正确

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

---

# 技术架构与使用说明

## 项目概述

这是一个基于Go语言Gin框架开发的敏感词过滤API服务，采用前后端分离架构。系统支持敏感词的快速检测、过滤和替换，同时提供用户管理、头像上传等完整功能。

## 技术架构

### 后端技术栈
- **语言**: Go 1.19+
- **Web框架**: Gin
- **数据库**: MySQL 8.0+ 或 SQLite 3.x
- **ORM**: GORM
- **认证**: JWT (JSON Web Token)
- **配置管理**: YAML配置文件
- **定时任务**: Cron表达式
- **数据结构**: Trie树（前缀树）用于高效敏感词匹配

### 前端技术栈
- **框架**: Vue 3 + Composition API
- **UI组件库**: Element Plus
- **状态管理**: Vuex 4
- **路由**: Vue Router 4
- **HTTP客户端**: Axios
- **构建工具**: Vue CLI

### 系统架构图
```
┌─────────────────────────────────────────────────────────────┐
│                        客户端 (浏览器)                        │
└─────────────────────────────┬───────────────────────────────┘
                              │ HTTP/HTTPS
┌─────────────────────────────▼───────────────────────────────┐
│                    Nginx (反向代理/负载均衡)                   │
└─────────────────────────────┬───────────────────────────────┘
                              │
┌─────────────────────────────▼───────────────────────────────┐
│                    Gin Web服务器 (Go)                         │
│  ┌───────────────────────────────────────────────────────┐  │
│  │  API层: RESTful接口                                    │  │
│  │  ├── 敏感词检测/过滤/替换                               │  │
│  │  ├── 用户认证/管理                                      │  │
│  │  └── 头像上传                                          │  │
│  └───────────────────────────────────────────────────────┘  │
│  ┌───────────────────────────────────────────────────────┐  │
│  │  业务逻辑层: Service                                   │  │
│  │  ├── 敏感词过滤服务 (Trie树算法)                        │  │
│  │  ├── 用户服务                                          │  │
│  │  └── 定时同步服务                                      │  │
│  └───────────────────────────────────────────────────────┘  │
│  ┌───────────────────────────────────────────────────────┐  │
│  │  数据访问层: Repository                               │  │
│  │  ├── 数据库操作 (GORM)                                 │  │
│  │  ├── 内存缓存                                          │  │
│  │  └── 文件存储                                          │  │
│  └───────────────────────────────────────────────────────┘  │
└─────────────────────────────┬───────────────────────────────┘
                              │
┌─────────────────────────────▼───────────────────────────────┐
│                         MySQL数据库                          │
│  ┌───────────────────────────────────────────────────────┐  │
│  │  sensitive_words表: 敏感词数据                          │  │
│  │  users表: 用户信息                                      │  │
└─────────────────────────────────────────────────────────────┘
```

## 核心功能

### 1. 敏感词过滤功能
- **文本检测**: 检测文本中是否包含敏感词
- **文本过滤**: 过滤文本中的敏感词
- **文本替换**: 将敏感词替换为指定字符
- **批量操作**: 支持批量添加敏感词
- **分类管理**: 敏感词按分类管理
- **实时同步**: 定时从数据库同步敏感词到内存

### 2. 用户管理功能
- **用户注册/登录**: JWT认证
- **权限控制**: 管理员/普通用户角色
- **个人资料管理**: 用户名、邮箱修改
- **密码修改**: 安全密码修改机制
- **头像上传**: 支持Base64格式图片上传
- **用户列表**: 管理员可查看所有用户

### 3. 系统管理功能
- **健康检查**: 系统状态监控
- **统计信息**: 敏感词数量、API调用统计
- **定时任务**: 自动同步敏感词
- **配置管理**: 灵活的配置文件

## 数据库配置

### 配置示例

#### MySQL配置（推荐生产环境）
```yaml
database:
  type: "mysql"  # 数据库类型
  host: "localhost"
  port: 3306
  username: "root"
  password: "your_password"
  database: "sensitive_filter"
  charset: "utf8mb4"
  max_idle_conns: 10
  max_open_conns: 100
```

#### SQLite配置（推荐开发环境）
```yaml
database:
  type: "sqlite"  # 数据库类型
  database: "data/sensitive_filter.db"  # SQLite数据库文件路径
```

### 编译说明
```bash
# 编译项目
go build -o sensitivefilter cmd/main.go

# 或者直接运行
go run cmd/main.go
```

## 安全特性

### 1. 认证与授权
- JWT令牌认证
- 角色权限控制
- Token过期机制
- 密码哈希存储（bcrypt）

### 2. 输入验证
- 请求参数验证
- SQL注入防护
- XSS攻击防护
- 文件上传限制

### 3. 数据安全
- 敏感信息脱敏
- 日志脱敏
- HTTPS支持

## 监控与日志

### 日志配置
- 支持JSON格式日志
- 多级别日志输出（debug, info, warn, error）
- 结构化日志字段

### 健康检查
- 数据库连接检查
- 内存使用监控
- 服务状态报告

### 性能监控
- API响应时间
- 请求成功率
- 错误率统计

## 性能优化

### 1. 敏感词匹配算法
- 使用Trie树（前缀树）数据结构
- 支持数万级别敏感词的快速匹配
- 时间复杂度：O(n)，n为文本长度
- 内存优化：压缩存储，共享前缀

### 2. 缓存策略
- 启动时加载所有敏感词到内存
- 定时从数据库同步更新
- 支持手动触发同步

### 3. 数据库优化
- 敏感词表建立唯一索引
- 用户表建立复合索引
- 连接池配置优化

### 4. API性能
- 请求限流保护
- 响应压缩
- 异步处理

## 扩展开发

### 添加新功能
1. 在`internal/models`中添加数据模型
2. 在`internal/service`中实现业务逻辑
3. 在`internal/handler`中实现API接口
4. 在`web/src/api`中添加前端API调用
5. 在`web/src/views`中添加前端页面

### 自定义敏感词算法
修改`pkg/trie/trie.go`中的Trie树实现，支持：
- 多模式匹配
- 模糊匹配
- 同义词匹配
- 正则表达式匹配

### 集成第三方服务
- 短信验证码服务
- 邮件通知服务
- 文件存储服务（OSS、S3）
- 消息队列服务

## 版本历史

### v1.1.0 (2026-02-03)
- 新增前端管理UI（Vue 3 + Element Plus）
- 完善SQLite数据库支持
- 更新README文档，增加前端部署说明
- 优化项目结构说明

### v1.0.0 (2026-01-31)
- 初始版本发布
- 基础敏感词过滤功能
- 用户管理系统
- 头像上传功能
- 管理员后台
- 完整的API文档

---

**最后更新**: 2026年2月3日
**版本**: 1.1.0