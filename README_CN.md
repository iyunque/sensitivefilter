# 敏感词过滤API服务 - 技术架构与使用说明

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
│  └───────────────────────────────────────────────────────┘  │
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

## API接口文档

### 认证相关接口
| 方法 | 路径 | 描述 | 权限 |
|------|------|------|------|
| POST | `/api/v1/auth/register` | 用户注册 | 公开 |
| POST | `/api/v1/auth/login` | 用户登录 | 公开 |
| GET | `/api/v1/auth/profile` | 获取用户信息 | 需要认证 |
| PUT | `/api/v1/auth/profile` | 更新用户信息 | 需要认证 |
| POST | `/api/v1/auth/change-password` | 修改密码 | 需要认证 |
| POST | `/api/v1/auth/upload-avatar` | 上传头像 | 需要认证 |
| POST | `/api/v1/auth/logout` | 用户登出 | 需要认证 |

### 敏感词相关接口
| 方法 | 路径 | 描述 | 权限 |
|------|------|------|------|
| POST | `/api/v1/check` | 检测文本 | 需要认证 |
| POST | `/api/v1/filter` | 过滤文本 | 需要认证 |
| POST | `/api/v1/replace` | 替换文本 | 需要认证 |
| GET | `/api/v1/words` | 获取敏感词列表 | 管理员 |
| POST | `/api/v1/words` | 添加敏感词 | 管理员 |
| PUT | `/api/v1/words/:id` | 更新敏感词 | 管理员 |
| DELETE | `/api/v1/words/:id` | 删除敏感词 | 管理员 |
| POST | `/api/v1/words/batch` | 批量添加敏感词 | 管理员 |
| GET | `/api/v1/categories` | 获取分类列表 | 管理员 |
| GET | `/api/v1/stats` | 获取统计信息 | 管理员 |
| POST | `/api/v1/sync` | 立即同步敏感词 | 管理员 |

### 用户管理接口（管理员）
| 方法 | 路径 | 描述 | 权限 |
|------|------|------|------|
| GET | `/api/v1/users` | 获取用户列表 | 管理员 |
| GET | `/api/v1/users/:id` | 获取指定用户 | 管理员 |
| PUT | `/api/v1/users/:id` | 更新指定用户 | 管理员 |
| DELETE | `/api/v1/users/:id` | 删除指定用户 | 管理员 |

### 系统接口
| 方法 | 路径 | 描述 | 权限 |
|------|------|------|------|
| GET | `/api/v1/health` | 健康检查 | 公开 |
| GET | `/api/v1/dashboard-stats` | 仪表盘统计 | 管理员 |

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

## 安装部署指南

### 环境要求
- Go 1.19+
- 数据库（二选一）：
  - MySQL 8.0+（推荐生产环境）
  - SQLite 3.x（推荐开发环境）
- Node.js 16+ (前端)
- Git

### 后端部署步骤

1. **克隆项目**
```bash
git clone <repository-url>
cd sensitivefilter
```

2. **配置数据库**
```sql
CREATE DATABASE sensitive_filter CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

3. **修改配置文件**
编辑 `config/config.yaml`：
```yaml
server:
  port: 8080
  mode: "release"

database:
  host: "localhost"
  port: 3306
  username: "root"
  password: "your_password"
  database: "sensitive_filter"
  charset: "utf8mb4"
  max_idle_conns: 10
  max_open_conns: 100

filter:
  sync_interval: "*/30 * * * *"  # 每30分钟同步一次
  auto_reload: true

log:
  level: "info"
  format: "json"
  output: "stdout"

api:
  rate_limit: 100
  enable_cors: true

security:
  enable_auth: true
  jwt_secret: "your_jwt_secret_key_here"
```

4. **安装依赖并运行**
```bash
# 安装Go依赖
go mod download

# 编译项目
go build -o sensitivefilter cmd/main.go

# 运行服务
./sensitivefilter
```

5. **使用Docker部署（可选）**
```bash
# 构建Docker镜像
docker build -t sensitivefilter .

# 运行容器
docker run -d -p 8080:8080 \
  -v ./config:/app/config \
  -e DB_HOST=mysql \
  --name sensitivefilter \
  sensitivefilter
```

### 前端部署步骤

1. **进入前端目录**
```bash
cd web
```

2. **安装依赖**
```bash
npm install
```

3. **配置API地址**
编辑 `web/src/api/index.js`，修改baseURL：
```javascript
const api = axios.create({
  baseURL: 'http://localhost:8080/api/v1',  // 根据实际后端地址修改
  timeout: 10000,
  // ...
});
```

4. **开发环境运行**
```bash
npm run serve
```

5. **生产环境构建**
```bash
npm run build
```

6. **部署到Nginx**
```nginx
server {
    listen 80;
    server_name your-domain.com;
    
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

## SQLite支持

### SQLite优势
- **零配置**：无需安装数据库服务，开箱即用
- **轻量级**：单个文件存储所有数据，资源占用少
- **便携性**：数据库文件易于备份、迁移和共享
- **开发友好**：适合快速开发和测试环境搭建

### 使用场景
- **开发环境**：快速搭建本地开发环境，无需安装MySQL
- **测试环境**：简化测试配置，提高测试效率
- **小型部署**：轻量级应用部署，减少运维复杂度
- **原型验证**：快速验证功能，降低验证成本

### 配置说明
SQLite配置非常简单，只需在配置文件中指定数据库类型和文件路径：

```yaml
database:
  type: "sqlite"
  database: "data/sensitive_filter.db"  # 数据库文件路径
```

系统会自动创建data目录和数据库文件，并初始化所有表结构。数据库文件将存储在项目根目录下的`data`文件夹中。

### 注意事项
1. **文件权限**：确保应用对data目录有读写权限
2. **并发访问**：SQLite在并发写入时性能有限，适合读多写少的场景
3. **备份策略**：定期备份数据库文件到安全位置
4. **迁移方案**：可从SQLite轻松迁移到MySQL，支持数据导出导入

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

## 故障排除

### 常见问题

1. **数据库连接失败**
   - MySQL：
     - 检查数据库配置
     - 验证数据库用户权限
     - 检查网络连接
   - SQLite：
     - 检查数据库文件路径权限
     - 确认data目录是否存在
     - 验证文件路径配置是否正确

2. **敏感词同步失败**
   - 检查数据库连接
   - 验证敏感词表结构
   - 查看日志错误信息

3. **API响应慢**
   - 检查数据库性能
   - 优化敏感词数量
   - 调整连接池配置

4. **前端无法连接后端**
   - 检查CORS配置
   - 验证API地址
   - 检查网络策略

5. **SQLite数据库问题**
   - 数据库文件被占用：检查是否有其他进程在使用数据库文件
   - 磁盘空间不足：检查磁盘剩余空间
   - 文件权限问题：确保应用有读写权限
   - 数据库损坏：尝试备份后重新创建数据库

### 日志查看
```bash
# 查看服务日志
tail -f logs/app.log

# 查看错误日志
grep "ERROR" logs/app.log

# 查看性能日志
grep "latency" logs/app.log
```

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

### v1.0.0 (2026-01-31)
- 初始版本发布
- 基础敏感词过滤功能
- 用户管理系统
- 头像上传功能
- 管理员后台
- 完整的API文档

## 贡献指南

1. Fork项目
2. 创建功能分支
3. 提交代码变更
4. 编写测试用例
5. 提交Pull Request

## 许可证

本项目采用MIT许可证。详见LICENSE文件。

## 联系方式

如有问题或建议，请通过以下方式联系：
- 项目仓库：<repository-url>
- 问题反馈：GitHub Issues
- 文档更新：Pull Request

---

**最后更新**: 2026年1月31日
**版本**: 1.0.0