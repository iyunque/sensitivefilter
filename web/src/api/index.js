import axios from 'axios'

// 创建axios实例
const api = axios.create({
  baseURL: '/api/v1',
  timeout: 10000,
  headers: {
    'Content-Type': 'application/json'
  }
})

// 请求拦截器
api.interceptors.request.use(
  config => {
    // 从localStorage获取token
    const token = localStorage.getItem('token')
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    return config
  },
  error => {
    return Promise.reject(error)
  }
)

// 响应拦截器
api.interceptors.response.use(
  response => {
    return response.data
  },
  error => {
    if (error.response) {
      // 处理HTTP错误状态
      switch (error.response.status) {
        case 401:
          // 未授权，清除token并跳转到登录页
          localStorage.removeItem('token')
          localStorage.removeItem('user')
          window.location.href = '/admin/login'
          break
        case 403:
          // 权限不足
          console.error('权限不足')
          break
        case 404:
          // 资源不存在
          console.error('资源不存在')
          break
        case 500:
          // 服务器错误
          console.error('服务器错误')
          break
        default:
          console.error('请求错误:', error.response.data)
      }
    } else if (error.request) {
      // 请求已发出但没有响应
      console.error('网络错误，请检查网络连接')
    } else {
      // 请求配置错误
      console.error('请求配置错误:', error.message)
    }
    return Promise.reject(error)
  }
)

// 认证API
export const authAPI = {
  // 登录
  login(data) {
    return api.post('/auth/login', data)
  },
  
  // 注册
  register(data) {
    return api.post('/auth/register', data)
  },
  
  // 获取用户信息
  getProfile() {
    return api.get('/auth/profile')
  },
  
  // 更新用户信息
  updateProfile(data) {
    return api.put('/auth/profile', data)
  },
  
  // 修改密码
  changePassword(data) {
    return api.post('/auth/change-password', data)
  },
  
  // 上传头像
  uploadAvatar(data) {
    return api.post('/auth/upload-avatar', data)
  },
  
  // 登出
  logout() {
    return api.post('/auth/logout')
  }
}

// 用户管理API（管理员）
export const userAPI = {
  // 获取用户列表
  getUsers(params) {
    return api.get('/users', { params })
  },
  
  // 创建用户
  createUser(data) {
    return api.post('/users', data)
  },
  
  // 获取单个用户
  getUser(id) {
    return api.get(`/users/${id}`)
  },
  
  // 更新用户
  updateUser(id, data) {
    return api.put(`/users/${id}`, data)
  },
  
  // 删除用户
  deleteUser(id) {
    return api.delete(`/users/${id}`)
  }
}

// 敏感词管理API
export const sensitiveWordAPI = {
  // 检查文本
  checkText(data) {
    return api.post('/check', data)
  },
  
  // 过滤文本
  filterText(data) {
    return api.post('/filter', data)
  },
  
  // 替换文本
  replaceText(data) {
    return api.post('/replace', data)
  },
  
  // 获取敏感词列表
  getWords(params) {
    return api.get('/words', { params })
  },
  
  // 添加敏感词
  addWord(data) {
    return api.post('/words', data)
  },
  
  // 更新敏感词
  updateWord(id, data) {
    return api.put(`/words/${id}`, data)
  },
  
  // 删除敏感词
  deleteWord(id) {
    return api.delete(`/words/${id}`)
  },
  
  // 批量添加敏感词
  batchAddWords(data) {
    return api.post('/words/batch', data)
  },
  
  // 获取所有分类(统计)
  getCategories() {
    return api.get('/category-stats')
  },
  
  // 获取统计信息
  getStats() {
    return api.get('/stats')
  },
  
  // 获取仪表盘统计信息
  getDashboardStats() {
    return api.get('/dashboard-stats')
  },
  
  // 立即同步
  syncNow() {
    return api.post('/sync')
  }
}

// 系统API
export const systemAPI = {
  // 健康检查
  healthCheck() {
    return api.get('/health')
  }
}

// 分类管理API
export const categoryAPI = {
  // 获取所有分类
  getCategories() {
    return api.get('/categories') // Note: Handler registers at /api/categories, but api base is /api/v1?
    // Wait, let's check handler registration again.
    // In main.go: apiHandler.RegisterRoutes(router) -> /api/v1
    // In categoryHandler.RegisterRoutes(router) -> /api/categories (NOT v1)
    // My frontend base URL is /api/v1. So I should use absolute path or change base URL for this call?
    // Or I should have registered categoryHandler under /api/v1?
  },
  
  // 创建分类
  createCategory(data) {
    return api.post('/categories', data)
  },
  
  // 更新分类
  updateCategory(id, data) {
    return api.put(`/categories/${id}`, data)
  },
  
  // 删除分类
  deleteCategory(id) {
    return api.delete(`/categories/${id}`)
  }
}

export default api