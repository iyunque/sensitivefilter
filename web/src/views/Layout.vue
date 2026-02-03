<template>
  <div class="layout-container">
    <!-- 侧边栏 -->
    <el-aside :width="isCollapse ? '64px' : '200px'" class="sidebar">
      <div class="logo">
        <h2 v-if="!isCollapse">敏感词过滤</h2>
        <h2 v-else>SF</h2>
      </div>
      
      <el-menu
        :default-active="activeMenu"
        :collapse="isCollapse"
        :collapse-transition="false"
        router
        class="sidebar-menu"
      >
        <el-menu-item index="/">
          <el-icon><House /></el-icon>
          <span>仪表板</span>
        </el-menu-item>
        
        <el-sub-menu index="sensitive-words" v-if="isAdmin">
          <template #title>
            <el-icon><Collection /></el-icon>
            <span>敏感词管理</span>
          </template>
          <el-menu-item index="/sensitive-words">
            敏感词列表
          </el-menu-item>
          <el-menu-item index="/sensitive-words/add">
            添加敏感词
          </el-menu-item>
          <el-menu-item index="/categories">
            分类管理
          </el-menu-item>
        </el-sub-menu>
        
        <el-menu-item index="/check-text">
          <el-icon><Search /></el-icon>
          <span>文本检查</span>
        </el-menu-item>
        
        <el-sub-menu index="system" v-if="isAdmin">
          <template #title>
            <el-icon><Setting /></el-icon>
            <span>系统管理</span>
          </template>
          <el-menu-item index="/users">
            用户管理
          </el-menu-item>
          <el-menu-item index="/settings">
            系统设置
          </el-menu-item>
        </el-sub-menu>
      </el-menu>
      
      <div class="sidebar-toggle" @click="toggleCollapse">
        <el-icon>
          <Expand v-if="isCollapse" />
          <Fold v-else />
        </el-icon>
      </div>
    </el-aside>
    
    <!-- 主内容区 -->
    <div class="main-container">
      <!-- 顶部导航栏 -->
      <el-header class="header">
        <div class="header-left">
          <div class="breadcrumb">
            <el-breadcrumb separator="/">
              <el-breadcrumb-item :to="{ path: '/' }">首页</el-breadcrumb-item>
              <el-breadcrumb-item v-if="route.meta.title">
                {{ route.meta.title }}
              </el-breadcrumb-item>
            </el-breadcrumb>
          </div>
        </div>
        
        <div class="header-right">
          <el-dropdown @command="handleCommand">
            <div class="user-info">
              <el-avatar :size="32" :src="userAvatar" />
              <span class="username">{{ username }}</span>
              <el-icon><ArrowDown /></el-icon>
            </div>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="profile">
                  <el-icon><User /></el-icon>
                  个人资料
                </el-dropdown-item>
                <el-dropdown-item command="logout" divided>
                  <el-icon><SwitchButton /></el-icon>
                  退出登录
                </el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </el-header>
      
      <!-- 内容区域 -->
      <div class="content">
        <router-view />
      </div>
    </div>
  </div>
</template>

<script>
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useStore } from 'vuex'
import { ElMessageBox } from 'element-plus'

export default {
  name: 'Layout',
  
  setup() {
    const route = useRoute()
    const router = useRouter()
    const store = useStore()
    
    const isCollapse = ref(false)
    
    const activeMenu = computed(() => route.path)
    const username = computed(() => store.getters.username)
    const isAdmin = computed(() => store.getters.isAdmin)
    const userAvatar = computed(() => {
      // 这里可以添加用户头像逻辑
      return ''
    })
    
    const toggleCollapse = () => {
      isCollapse.value = !isCollapse.value
    }
    
    const handleCommand = async (command) => {
      switch (command) {
        case 'profile':
          router.push('/profile')
          break
        case 'logout':
          try {
            await ElMessageBox.confirm('确定要退出登录吗？', '提示', {
              confirmButtonText: '确定',
              cancelButtonText: '取消',
              type: 'warning'
            })
            
            await store.dispatch('logout')
            router.push('/login')
          } catch (error) {
            // 用户取消
          }
          break
      }
    }
    
    return {
      route,
      isCollapse,
      activeMenu,
      username,
      isAdmin,
      userAvatar,
      toggleCollapse,
      handleCommand
    }
  }
}
</script>

<style scoped>
.layout-container {
  display: flex;
  height: 100vh;
  overflow: hidden;
}

.sidebar {
  background: #001529;
  transition: width 0.3s;
  display: flex;
  flex-direction: column;
}

.logo {
  height: 60px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: white;
  font-size: 18px;
  font-weight: bold;
  border-bottom: 1px solid rgba(255, 255, 255, 0.1);
}

.sidebar-menu {
  flex: 1;
  border-right: none;
  background: transparent;
}

.sidebar-menu:not(.el-menu--collapse) {
  width: 200px;
}

/* 优化导航菜单文字颜色 */
.sidebar-menu :deep(.el-menu-item),
.sidebar-menu :deep(.el-sub-menu__title) {
  color: rgba(255, 255, 255, 0.85) !important;
}

.sidebar-menu :deep(.el-menu-item:hover),
.sidebar-menu :deep(.el-sub-menu__title:hover) {
  color: #ffffff !important;
  background-color: rgba(255, 255, 255, 0.1) !important;
}

.sidebar-menu :deep(.el-menu-item.is-active) {
  color: #ffffff !important;
  background-color: #1890ff !important;
}

.sidebar-menu :deep(.el-menu-item .el-icon),
.sidebar-menu :deep(.el-sub-menu__title .el-icon) {
  color: rgba(255, 255, 255, 0.85) !important;
}

.sidebar-menu :deep(.el-menu-item.is-active .el-icon) {
  color: #ffffff !important;
}

.sidebar-menu :deep(.el-menu-item:hover .el-icon),
.sidebar-menu :deep(.el-sub-menu__title:hover .el-icon) {
  color: #ffffff !important;
}

/* 优化子菜单文字颜色 */
.sidebar-menu :deep(.el-menu--inline .el-menu-item) {
  color: rgba(255, 255, 255, 0.75) !important;
  background-color: #000c17 !important;
}

.sidebar-menu :deep(.el-menu--inline .el-menu-item:hover) {
  color: #ffffff !important;
  background-color: #1890ff !important; /* 使用蓝色背景，提高对比度 */
}

.sidebar-menu :deep(.el-menu--inline .el-menu-item.is-active) {
  color: #ffffff !important;
  background-color: #1890ff !important;
}

.sidebar-toggle {
  height: 50px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: white;
  cursor: pointer;
  border-top: 1px solid rgba(255, 255, 255, 0.1);
  transition: all 0.3s;
}

.sidebar-toggle:hover {
  background: rgba(255, 255, 255, 0.1);
}

.main-container {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.header {
  height: 60px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 20px;
  background: white;
  border-bottom: 1px solid #e8e8e8;
  box-shadow: 0 1px 4px rgba(0, 21, 41, 0.08);
}

.header-left {
  flex: 1;
}

.breadcrumb {
  display: inline-block;
}

.header-right {
  display: flex;
  align-items: center;
}

.user-info {
  display: flex;
  align-items: center;
  cursor: pointer;
  padding: 5px 10px;
  border-radius: 4px;
  transition: background 0.3s;
}

.user-info:hover {
  background: #f5f5f5;
}

.username {
  margin: 0 8px;
  font-size: 14px;
}

.content {
  flex: 1;
  padding: 20px;
  overflow: auto;
  background: #f0f2f5;
}
</style>