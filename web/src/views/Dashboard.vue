<template>
  <div class="dashboard">
    <div class="dashboard-header">
      <h1>仪表板</h1>
      <p>欢迎回来，{{ username }}！</p>
    </div>
    
    <div class="stats-cards">
      <el-row :gutter="20">
        <el-col :xs="24" :sm="12" :md="6">
          <el-card class="stat-card">
            <div class="stat-content">
              <div class="stat-icon" style="background: #409eff;">
                <el-icon><Collection /></el-icon>
              </div>
              <div class="stat-info">
                <div class="stat-value">{{ stats.sensitiveWords || 0 }}</div>
                <div class="stat-label">敏感词数量</div>
              </div>
            </div>
          </el-card>
        </el-col>
        
        <el-col :xs="24" :sm="12" :md="6">
          <el-card class="stat-card">
            <div class="stat-content">
              <div class="stat-icon" style="background: #67c23a;">
                <el-icon><User /></el-icon>
              </div>
              <div class="stat-info">
                <div class="stat-value">{{ stats.users || 0 }}</div>
                <div class="stat-label">用户数量</div>
              </div>
            </div>
          </el-card>
        </el-col>
        
        <el-col :xs="24" :sm="12" :md="6">
          <el-card class="stat-card">
            <div class="stat-content">
              <div class="stat-icon" style="background: #e6a23c;">
                <el-icon><CollectionTag /></el-icon>
              </div>
              <div class="stat-info">
                <div class="stat-value">{{ stats.categories || 0 }}</div>
                <div class="stat-label">分类数量</div>
              </div>
            </div>
          </el-card>
        </el-col>
        
        <el-col :xs="24" :sm="12" :md="6">
          <el-card class="stat-card">
            <div class="stat-content">
              <div class="stat-icon" style="background: #f56c6c;">
                <el-icon><Clock /></el-icon>
              </div>
              <div class="stat-info">
                <div class="stat-value">{{ stats.lastSync || '--' }}</div>
                <div class="stat-label">最后同步</div>
              </div>
            </div>
          </el-card>
        </el-col>
      </el-row>
    </div>
    
    <div class="dashboard-content">
      <el-row :gutter="20">
        <el-col :xs="24" :lg="16">
          <el-card class="quick-actions">
            <template #header>
              <div class="card-header">
                <span>快速操作</span>
              </div>
            </template>
            
            <div class="actions-grid">
              <el-button 
                type="primary" 
                :icon="Search" 
                @click="$router.push('/check-text')"
                class="action-button"
              >
                文本检查
              </el-button>
              
              <el-button 
                type="success" 
                :icon="Plus" 
                @click="$router.push('/sensitive-words/add')"
                class="action-button"
                v-if="isAdmin"
              >
                添加敏感词
              </el-button>
              
              <el-button 
                type="info" 
                :icon="List" 
                @click="$router.push('/sensitive-words')"
                class="action-button"
                v-if="isAdmin"
              >
                敏感词列表
              </el-button>
              
              <el-button 
                type="warning" 
                :icon="Setting" 
                @click="$router.push('/settings')"
                class="action-button"
                v-if="isAdmin"
              >
                系统设置
              </el-button>
            </div>
          </el-card>
          
          <el-card class="recent-words" v-if="isAdmin">
            <template #header>
              <div class="card-header">
                <span>最近添加的敏感词</span>
                <el-button type="text" @click="$router.push('/sensitive-words')">
                  查看全部
                </el-button>
              </div>
            </template>
            
            <el-table :data="recentWords" style="width: 100%">
              <el-table-column prop="word" label="敏感词" />
              <el-table-column prop="category" label="分类" />
              <el-table-column prop="level" label="级别">
                <template #default="{ row }">
                  <el-tag :type="getLevelTagType(row.level)">
                    {{ getLevelText(row.level) }}
                  </el-tag>
                </template>
              </el-table-column>
              <el-table-column prop="created_at" label="添加时间" />
            </el-table>
          </el-card>
        </el-col>
        
        <el-col :xs="24" :lg="8">
          <el-card class="system-info">
            <template #header>
              <div class="card-header">
                <span>系统信息</span>
              </div>
            </template>
            
            <div class="info-list">
              <div class="info-item">
                <span class="info-label">系统版本</span>
                <span class="info-value">{{ stats.systemVersion || 'v1.0.0' }}</span>
              </div>
              
              <div class="info-item">
                <span class="info-label">运行状态</span>
                <el-tag :type="stats.systemStatus === '正常' ? 'success' : 'warning'">
                  {{ stats.systemStatus || '正常' }}
                </el-tag>
              </div>
              
              <div class="info-item">
                <span class="info-label">内存使用</span>
                <span class="info-value">{{ stats.memoryUsage || '--' }}</span>
              </div>
              
              <div class="info-item">
                <span class="info-label">服务启动</span>
                <span class="info-value">{{ stats.startTime || '--' }}</span>
              </div>
              
              <div class="info-item">
                <span class="info-label">API调用总数</span>
                <span class="info-value">{{ stats.apiCalls || 0 }} 次</span>
              </div>
              
              <div class="info-item">
                <span class="info-label">发现敏感词API调用</span>
                <span class="info-value">{{ stats.sensitiveFoundCalls || 0 }} 次</span>
              </div>
            </div>
            
            <div class="sync-section">
              <el-button 
                type="primary" 
                :icon="Refresh" 
                :loading="syncing"
                @click="handleSync"
                v-if="isAdmin"
              >
                立即同步敏感词
              </el-button>
              <p class="sync-tips">系统会定时从数据库同步敏感词到内存</p>
            </div>
          </el-card>
          
          <el-card class="user-info">
            <template #header>
              <div class="card-header">
                <span>用户信息</span>
              </div>
            </template>
            
            <div class="user-details">
              <div class="user-avatar">
                <el-avatar :size="80" :src="userAvatar">
                  {{ username?.charAt(0)?.toUpperCase() }}
                </el-avatar>
              </div>
              
              <div class="user-data">
                <h3>{{ username }}</h3>
                <p>
                  <el-tag :type="userRole === 'admin' ? 'danger' : 'info'">
                    {{ userRole === 'admin' ? '管理员' : '普通用户' }}
                  </el-tag>
                </p>
                <p class="user-email">{{ userEmail }}</p>
                <p class="user-login">最后登录：{{ lastLogin }}</p>
              </div>
            </div>
            
            <div class="user-actions">
              <el-button 
                type="primary" 
                :icon="Edit" 
                @click="$router.push('/profile')"
              >
                编辑资料
              </el-button>
              
              <el-button 
                type="warning" 
                :icon="Key" 
                @click="$router.push('/profile?tab=password')"
              >
                修改密码
              </el-button>
            </div>
          </el-card>
        </el-col>
      </el-row>
    </div>
  </div>
</template>

<script>
import { ref, onMounted, computed } from 'vue'
import { useStore } from 'vuex'
import { 
  Search, Plus, List, Setting, Refresh, Edit, Key,
  Collection, User, CollectionTag, Clock
} from '@element-plus/icons-vue'
import { sensitiveWordAPI } from '@/api'
import { ElMessage } from 'element-plus'

export default {
  name: 'Dashboard',
  
  setup() {
    const store = useStore()
    
    const stats = ref({})
    const recentWords = ref([])
    const syncing = ref(false)
    
    const username = computed(() => store.getters.username)
    const userRole = computed(() => store.getters.userRole)
    const isAdmin = computed(() => store.getters.isAdmin)
    const userEmail = computed(() => store.getters.userInfo?.email || '')
    const lastLogin = computed(() => {
      const date = store.getters.userInfo?.last_login
      return date ? new Date(date).toLocaleString() : '--'
    })
    const userAvatar = computed(() => '')
    
    const getLevelTagType = (level) => {
      switch (level) {
        case 1: return 'success'
        case 2: return 'warning'
        case 3: return 'danger'
        default: return 'info'
      }
    }
    
    const getLevelText = (level) => {
      switch (level) {
        case 1: return '低'
        case 2: return '中'
        case 3: return '高'
        default: return '未知'
      }
    }
    
    const loadStats = async () => {
      try {
        const response = await sensitiveWordAPI.getDashboardStats()
        const apiStats = response.stats || {}
        
        // 映射API返回的数据到前端需要的格式
        stats.value = {
          sensitiveWords: apiStats.sensitive_words || 0,
          users: 1, // 暂时固定为1，因为目前只有一个管理员用户
          categories: apiStats.categories || 0,
          lastSync: apiStats.last_sync || '--',
          memoryUsage: apiStats.memory_usage || '正常',
          startTime: apiStats.start_time || '--',
          apiCalls: apiStats.api_calls || 0,
          sensitiveFoundCalls: apiStats.sensitive_found_calls || 0, // 新增：发现敏感词的API调用次数
          systemVersion: apiStats.system_version || 'v1.0.0',
          systemStatus: apiStats.system_status || '正常',
          databaseStats: apiStats.database_stats || {},
          syncInfo: apiStats.sync_info || {}
        }
      } catch (error) {
        console.error('加载统计信息失败:', error)
      }
    }
    
    const loadRecentWords = async () => {
      if (!isAdmin.value) return
      
      try {
        const response = await sensitiveWordAPI.getWords({
          page: 1,
          page_size: 5
        })
        recentWords.value = response.words || []
      } catch (error) {
        console.error('加载最近敏感词失败:', error)
      }
    }
    
    const handleSync = async () => {
      try {
        syncing.value = true
        await sensitiveWordAPI.syncNow()
        ElMessage.success('同步成功')
        await loadStats()
      } catch (error) {
        ElMessage.error(error.response?.data?.error || '同步失败')
      } finally {
        syncing.value = false
      }
    }
    
    onMounted(() => {
      loadStats()
      loadRecentWords()
    })
    
    return {
      stats,
      recentWords,
      syncing,
      username,
      userRole,
      isAdmin,
      userEmail,
      lastLogin,
      userAvatar,
      getLevelTagType,
      getLevelText,
      handleSync,
      Search, Plus, List, Setting, Refresh, Edit, Key,
      Collection, User, CollectionTag, Clock
    }
  }
}
</script>

<style scoped>
.dashboard {
  padding: 20px;
}

.dashboard-header {
  margin-bottom: 30px;
}

.dashboard-header h1 {
  margin: 0 0 10px 0;
  font-size: 24px;
  color: #333;
}

.dashboard-header p {
  margin: 0;
  color: #666;
  font-size: 14px;
}

.stats-cards {
  margin-bottom: 30px;
}

.stat-card {
  margin-bottom: 20px;
}

.stat-content {
  display: flex;
  align-items: center;
}

.stat-icon {
  width: 50px;
  height: 50px;
  border-radius: 10px;
  display: flex;
  align-items: center;
  justify-content: center;
  margin-right: 15px;
}

.stat-icon .el-icon {
  font-size: 24px;
  color: white;
}

.stat-info {
  flex: 1;
}

.stat-value {
  font-size: 24px;
  font-weight: bold;
  color: #333;
  margin-bottom: 5px;
}

.stat-label {
  font-size: 14px;
  color: #666;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.quick-actions {
  margin-bottom: 20px;
}

.actions-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
  gap: 15px;
}

.action-button {
  width: 100%;
  height: 80px;
  font-size: 16px;
}

.action-button .el-icon {
  font-size: 24px;
  margin-bottom: 5px;
}

.recent-words {
  margin-bottom: 20px;
}

.system-info {
  margin-bottom: 20px;
}

.info-list {
  margin-bottom: 20px;
}

.info-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 10px 0;
  border-bottom: 1px solid #f0f0f0;
}

.info-item:last-child {
  border-bottom: none;
}

.info-label {
  color: #666;
}

.info-value {
  color: #333;
  font-weight: 500;
}

.sync-section {
  text-align: center;
  padding: 20px 0;
  border-top: 1px solid #f0f0f0;
}

.sync-tips {
  margin-top: 10px;
  font-size: 12px;
  color: #999;
}

.user-info {
  margin-bottom: 20px;
}

.user-details {
  display: flex;
  align-items: center;
  margin-bottom: 20px;
}

.user-avatar {
  margin-right: 20px;
}

.user-data h3 {
  margin: 0 0 10px 0;
  font-size: 18px;
  color: #333;
}

.user-email {
  margin: 5px 0;
  color: #666;
  font-size: 14px;
}

.user-login {
  margin: 5px 0;
  color: #999;
  font-size: 12px;
}

.user-actions {
  display: flex;
  gap: 10px;
}
</style>