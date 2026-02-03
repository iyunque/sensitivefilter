import { createRouter, createWebHistory } from 'vue-router'
import store from '@/store'

// 懒加载组件
const Login = () => import('@/views/Login.vue')
const Layout = () => import('@/views/Layout.vue')
const Dashboard = () => import('@/views/Dashboard.vue')
const SensitiveWords = () => import('@/views/SensitiveWords.vue')
const SensitiveWordForm = () => import('@/views/SensitiveWordForm.vue')
const Categories = () => import('@/views/Categories.vue')
const CheckText = () => import('@/views/CheckText.vue')
const Users = () => import('@/views/Users.vue')
const Profile = () => import('@/views/Profile.vue')
const Settings = () => import('@/views/Settings.vue')

const routes = [
  {
    path: '/login',
    name: 'Login',
    component: Login,
    meta: { requiresAuth: false }
  },
  {
    path: '/',
    component: Layout,
    meta: { requiresAuth: true },
    children: [
      {
        path: '',
        name: 'Dashboard',
        component: Dashboard,
        meta: { title: '仪表板' }
      },
      {
        path: 'sensitive-words',
        name: 'SensitiveWords',
        component: SensitiveWords,
        meta: { title: '敏感词管理', requiresAdmin: true }
      },
      {
        path: 'sensitive-words/add',
        name: 'AddSensitiveWord',
        component: SensitiveWordForm,
        meta: { title: '添加敏感词', requiresAdmin: true }
      },
      {
        path: 'sensitive-words/edit/:id',
        name: 'EditSensitiveWord',
        component: SensitiveWordForm,
        meta: { title: '编辑敏感词', requiresAdmin: true }
      },
      {
        path: 'categories',
        name: 'Categories',
        component: Categories,
        meta: { title: '分类管理', requiresAdmin: true }
      },
      {
        path: 'check-text',
        name: 'CheckText',
        component: CheckText,
        meta: { title: '文本检查' }
      },
      {
        path: 'users',
        name: 'Users',
        component: Users,
        meta: { title: '用户管理', requiresAdmin: true }
      },
      {
        path: 'profile',
        name: 'Profile',
        component: Profile,
        meta: { title: '个人资料' }
      },
      {
        path: 'settings',
        name: 'Settings',
        component: Settings,
        meta: { title: '系统设置', requiresAdmin: true }
      }
    ]
  },
  {
    path: '/:pathMatch(.*)*',
    redirect: '/'
  }
]

const router = createRouter({
  history: createWebHistory('/admin'),
  routes
})

// 路由守卫
router.beforeEach((to, from, next) => {
  // 检查认证状态
  const isAuthenticated = store.getters.isAuthenticated
  const isAdmin = store.getters.isAdmin
  
  // 如果需要认证但未登录，重定向到登录页
  if (to.meta.requiresAuth && !isAuthenticated) {
    next('/login')
    return
  }
  
  // 如果已登录但访问登录页，重定向到首页
  if (to.path === '/login' && isAuthenticated) {
    next('/')
    return
  }
  
  // 检查管理员权限
  if (to.meta.requiresAdmin && !isAdmin) {
    next('/')
    return
  }
  
  // 设置页面标题
  if (to.meta.title) {
    document.title = `${to.meta.title} - 敏感词过滤系统`
  }
  
  next()
})

export default router