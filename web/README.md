# 敏感词过滤系统 - 前端管理界面

基于Vue 3 + Element Plus的前端管理界面，用于管理敏感词过滤系统。

## 功能特性

- ✅ 用户登录/登出
- ✅ 仪表板统计信息
- ✅ 敏感词管理（增删改查）
- ✅ 文本检查工具
- ✅ 用户管理（管理员）
- ✅ 响应式布局
- ✅ 权限控制

## 技术栈

- **Vue 3** - 前端框架
- **Vue Router** - 路由管理
- **Vuex** - 状态管理
- **Element Plus** - UI组件库
- **Axios** - HTTP客户端
- **Sass** - CSS预处理器

## 项目结构

```
web/
├── src/
│   ├── api/           # API接口
│   ├── components/    # 公共组件
│   ├── router/        # 路由配置
│   ├── store/         # Vuex状态管理
│   ├── styles/        # 样式文件
│   ├── utils/         # 工具函数
│   ├── views/         # 页面组件
│   ├── App.vue        # 根组件
│   └── main.js        # 入口文件
├── public/            # 静态资源
├── package.json       # 依赖配置
├── vue.config.js      # Vue配置
└── README.md          # 说明文档
```

## 快速开始

### 1. 安装依赖

```bash
cd web
npm install
```

### 2. 开发环境运行

```bash
npm run serve
```

前端将在 `http://localhost:3000` 启动，并代理到后端API `http://localhost:8080`

### 3. 生产环境构建

```bash
npm run build
```

构建后的文件将输出到 `../web/dist` 目录，Go后端会自动嵌入这些文件。

### 4. 代码检查

```bash
npm run lint
```

## 与后端集成

### 开发环境

1. 启动Go后端服务：
   ```bash
   go run cmd/main.go
   ```

2. 启动前端开发服务器：
   ```bash
   cd web
   npm run serve
   ```

3. 访问 `http://localhost:3000` 进行开发

### 生产环境

1. 构建前端：
   ```bash
   cd web
   npm run build
   ```

2. 构建Go后端（自动嵌入前端资源）：
   ```bash
   go build -o sensitivefilter.exe cmd/main.go
   ```

3. 运行编译后的二进制文件：
   ```bash
   ./sensitivefilter.exe
   ```

4. 访问 `http://localhost:8080/admin` 使用完整系统

## API接口

前端通过以下API与后端通信：

### 认证相关
- `POST /api/v1/auth/login` - 用户登录
- `POST /api/v1/auth/logout` - 用户登出
- `GET /api/v1/auth/profile` - 获取用户信息

### 敏感词管理
- `GET /api/v1/words` - 获取敏感词列表
- `POST /api/v1/words` - 添加敏感词
- `PUT /api/v1/words/:id` - 更新敏感词
- `DELETE /api/v1/words/:id` - 删除敏感词
- `POST /api/v1/words/batch` - 批量添加敏感词

### 文本检查
- `POST /api/v1/check` - 检查文本是否包含敏感词
- `POST /api/v1/filter` - 过滤文本中的敏感词
- `POST /api/v1/replace` - 替换文本中的敏感词

### 系统管理
- `GET /api/v1/users` - 获取用户列表（管理员）
- `GET /api/v1/stats` - 获取系统统计信息
- `POST /api/v1/sync` - 立即同步敏感词

## 权限控制

- **普通用户**：可以查看仪表板、检查文本、查看个人资料
- **管理员**：拥有所有权限，包括敏感词管理、用户管理、系统设置

## 默认账号

- **管理员**：`admin` / `admin123`
- **普通用户**：需要管理员创建

## 开发说明

### 添加新页面

1. 在 `src/views/` 目录下创建新的Vue组件
2. 在 `src/router/index.js` 中添加路由配置
3. 在 `src/api/index.js` 中添加对应的API接口
4. 在侧边栏菜单中添加导航项（如果需要）

### 样式规范

- 使用Element Plus组件库
- 使用Sass编写样式
- 遵循BEM命名规范
- 响应式设计支持移动端

### 状态管理

- 用户认证状态使用Vuex管理
- 页面级状态使用组件内部状态
- 跨组件共享状态使用Vuex

## 部署说明

### 独立部署

1. 构建前端：
   ```bash
   npm run build
   ```

2. 将 `dist` 目录部署到Web服务器（如Nginx）

3. 配置API代理：
   ```nginx
   location /api {
       proxy_pass http://localhost:8080;
   }
   ```

### 嵌入式部署（推荐）

1. 构建前端：
   ```bash
   npm run build
   ```

2. Go后端会自动嵌入前端资源，无需额外部署

## 常见问题

### 1. 前端无法连接到后端API

检查：
- 后端服务是否运行在 `http://localhost:8080`
- 开发环境代理配置是否正确
- 生产环境API路径配置是否正确

### 2. 页面样式错乱

检查：
- Element Plus样式是否正确引入
- 浏览器控制台是否有CSS加载错误
- 是否使用了正确的组件导入方式

### 3. 权限控制不生效

检查：
- 用户角色是否正确设置
- 路由守卫逻辑是否正确
- API接口权限配置是否正确

## 更新日志

### v1.0.0 (2024-01-31)
- 初始版本发布
- 实现基本的前端管理界面
- 集成Vue 3 + Element Plus
- 支持用户认证和权限控制
- 实现敏感词管理功能
- 集成文本检查工具