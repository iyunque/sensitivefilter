<template>
  <div class="login-logs">
    <div class="page-header">
      <h1>{{ $t('loginLogs.title') }}</h1>
      <p>{{ $t('loginLogs.description') }}</p>
    </div>
    
    <!-- 统计卡片 -->
    <div class="stats-cards">
      <el-row :gutter="20">
        <el-col :span="6">
          <el-card class="stat-card">
            <div class="stat-content">
              <div class="stat-icon total">
                <el-icon><User /></el-icon>
              </div>
              <div class="stat-info">
                <div class="stat-value">{{ stats.total_logins || 0 }}</div>
                <div class="stat-label">{{ $t('loginLogs.totalLogins') }}</div>
              </div>
            </div>
          </el-card>
        </el-col>
        
        <el-col :span="6">
          <el-card class="stat-card">
            <div class="stat-content">
              <div class="stat-icon success">
                <el-icon><SuccessFilled /></el-icon>
              </div>
              <div class="stat-info">
                <div class="stat-value">{{ stats.success_logins || 0 }}</div>
                <div class="stat-label">{{ $t('loginLogs.successLogins') }}</div>
              </div>
            </div>
          </el-card>
        </el-col>
        
        <el-col :span="6">
          <el-card class="stat-card">
            <div class="stat-content">
              <div class="stat-icon failed">
                <el-icon><WarningFilled /></el-icon>
              </div>
              <div class="stat-info">
                <div class="stat-value">{{ stats.failed_logins || 0 }}</div>
                <div class="stat-label">{{ $t('loginLogs.failedLogins') }}</div>
              </div>
            </div>
          </el-card>
        </el-col>
        
        <el-col :span="6">
          <el-card class="stat-card">
            <div class="stat-content">
              <div class="stat-icon today">
                <el-icon><Calendar /></el-icon>
              </div>
              <div class="stat-info">
                <div class="stat-value">{{ stats.today_logins || 0 }}</div>
                <div class="stat-label">{{ $t('loginLogs.todayLogins') }}</div>
              </div>
            </div>
          </el-card>
        </el-col>
      </el-row>
    </div>
    
    <el-card class="search-card">
      <div class="search-form">
        <el-form :inline="true" :model="searchForm">
          <el-form-item :label="$t('loginLogs.userId')">
            <el-input
              v-model="searchForm.user_id"
              :placeholder="$t('loginLogs.userIdPlaceholder')"
              clearable
              style="width: 120px"
            />
          </el-form-item>
          
          <el-form-item :label="$t('loginLogs.username')">
            <el-input
              v-model="searchForm.username"
              :placeholder="$t('loginLogs.usernamePlaceholder')"
              clearable
              style="width: 150px"
            />
          </el-form-item>
          
          <el-form-item :label="$t('loginLogs.status')">
            <el-select
              v-model="searchForm.status"
              :placeholder="$t('common.pleaseSelect')"
              clearable
              style="width: 120px"
            >
              <el-option :label="$t('loginLogs.statusSuccess')" value="success" />
              <el-option :label="$t('loginLogs.statusFailed')" value="failed" />
            </el-select>
          </el-form-item>
          
          <el-form-item :label="$t('loginLogs.startDate')">
            <el-date-picker
              v-model="searchForm.start_at"
              type="date"
              :placeholder="$t('loginLogs.startDatePlaceholder')"
              value-format="YYYY-MM-DD"
              style="width: 150px"
            />
          </el-form-item>
          
          <el-form-item :label="$t('loginLogs.endDate')">
            <el-date-picker
              v-model="searchForm.end_at"
              type="date"
              :placeholder="$t('loginLogs.endDatePlaceholder')"
              value-format="YYYY-MM-DD"
              style="width: 150px"
            />
          </el-form-item>
          
          <el-form-item>
            <el-button type="primary" @click="handleSearch">
              <el-icon><Search /></el-icon>
              {{ $t('common.search') }}
            </el-button>
            <el-button @click="handleReset">
              <el-icon><Refresh /></el-icon>
              {{ $t('common.reset') }}
            </el-button>
          </el-form-item>
        </el-form>
      </div>
    </el-card>
    
    <el-card class="table-card">
      <el-table
        :data="tableData"
        v-loading="loading"
        style="width: 100%"
      >
        <el-table-column prop="id" :label="$t('common.id')" width="80" />
        
        <el-table-column prop="user_id" :label="$t('loginLogs.userId')" width="100" />
        
        <el-table-column prop="username" :label="$t('loginLogs.username')" width="150" />
        
        <el-table-column prop="ip_address" :label="$t('loginLogs.ipAddress')" width="150">
          <template #default="{ row }">
            <el-tag size="small">{{ row.ip_address || '--' }}</el-tag>
          </template>
        </el-table-column>
        
        <el-table-column prop="status" :label="$t('loginLogs.status')" width="100">
          <template #default="{ row }">
            <el-tag :type="row.status === 'success' ? 'success' : 'danger'" size="small">
              {{ row.status === 'success' ? $t('loginLogs.statusSuccess') : $t('loginLogs.statusFailed') }}
            </el-tag>
          </template>
        </el-table-column>
        
        <el-table-column prop="reason" :label="$t('loginLogs.reason')" min-width="150">
          <template #default="{ row }">
            {{ row.reason || '--' }}
          </template>
        </el-table-column>
        
        <el-table-column prop="login_at" :label="$t('loginLogs.loginTime')" width="180">
          <template #default="{ row }">
            {{ formatDateTime(row.login_at) }}
          </template>
        </el-table-column>
        
        <el-table-column prop="created_at" :label="$t('loginLogs.createdAt')" width="180">
          <template #default="{ row }">
            {{ formatDateTime(row.created_at) }}
          </template>
        </el-table-column>
        
        <el-table-column :label="$t('common.actions')" width="120" fixed="right">
          <template #default="{ row }">
            <el-button
              type="primary"
              size="small"
              @click="handleViewDetails(row)"
            >
              {{ $t('common.details') }}
            </el-button>
          </template>
        </el-table-column>
      </el-table>
      
      <div class="pagination">
        <el-pagination
          :current-page="pagination.current"
          :page-size="pagination.size"
          :total="pagination.total"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
        />
      </div>
    </el-card>
    
    <!-- 详情对话框 -->
    <el-dialog
      v-model="detailDialogVisible"
      :title="$t('loginLogs.detailsTitle')"
      width="600px"
    >
      <el-descriptions :column="1" border>
        <el-descriptions-item :label="$t('common.id')">
          {{ currentLog.id }}
        </el-descriptions-item>
        
        <el-descriptions-item :label="$t('loginLogs.userId')">
          {{ currentLog.user_id }}
        </el-descriptions-item>
        
        <el-descriptions-item :label="$t('loginLogs.username')">
          {{ currentLog.username }}
        </el-descriptions-item>
        
        <el-descriptions-item :label="$t('loginLogs.ipAddress')">
          <el-tag>{{ currentLog.ip_address || '--' }}</el-tag>
        </el-descriptions-item>
        
        <el-descriptions-item :label="$t('loginLogs.userAgent')">
          <div class="user-agent">{{ currentLog.user_agent || '--' }}</div>
        </el-descriptions-item>
        
        <el-descriptions-item :label="$t('loginLogs.status')">
          <el-tag :type="currentLog.status === 'success' ? 'success' : 'danger'">
            {{ currentLog.status === 'success' ? $t('loginLogs.statusSuccess') : $t('loginLogs.statusFailed') }}
          </el-tag>
        </el-descriptions-item>
        
        <el-descriptions-item :label="$t('loginLogs.reason')">
          {{ currentLog.reason || '--' }}
        </el-descriptions-item>
        
        <el-descriptions-item :label="$t('loginLogs.loginTime')">
          {{ formatDateTime(currentLog.login_at) }}
        </el-descriptions-item>
        
        <el-descriptions-item :label="$t('loginLogs.createdAt')">
          {{ formatDateTime(currentLog.created_at) }}
        </el-descriptions-item>
      </el-descriptions>
      
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="detailDialogVisible = false">{{ $t('common.close') }}</el-button>
        </span>
      </template>
    </el-dialog>
  </div>
</template>

<script>
import { ref, reactive, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { 
  Search, 
  Refresh, 
  User, 
  SuccessFilled, 
  WarningFilled, 
  Calendar 
} from '@element-plus/icons-vue'
import { userAPI } from '@/api'
import { ElMessage } from 'element-plus'

export default {
  name: 'LoginLogs',
  
  setup() {
    const { t } = useI18n()
    
    const searchForm = reactive({
      user_id: '',
      username: '',
      status: '',
      start_at: '',
      end_at: ''
    })
    
    const tableData = ref([])
    const loading = ref(false)
    const stats = ref({})
    
    const pagination = reactive({
      current: 1,
      size: 20,
      total: 0
    })
    
    const detailDialogVisible = ref(false)
    const currentLog = ref({})
    
    const formatDateTime = (date) => {
      if (!date) return '--'
      return new Date(date).toLocaleString()
    }
    
    const loadStats = async () => {
      try {
        const response = await userAPI.getLoginLogStats()
        stats.value = response.stats || {}
      } catch (error) {
        console.error('Failed to load stats:', error)
      }
    }
    
    const loadTableData = async () => {
      try {
        loading.value = true
        
        const params = {
          page: pagination.current,
          page_size: pagination.size
        }
        
        if (searchForm.user_id) {
          params.user_id = searchForm.user_id
        }
        
        if (searchForm.username) {
          params.username = searchForm.username
        }
        
        if (searchForm.status) {
          params.status = searchForm.status
        }
        
        if (searchForm.start_at) {
          params.start_at = searchForm.start_at
        }
        
        if (searchForm.end_at) {
          params.end_at = searchForm.end_at
        }
        
        const response = await userAPI.getLoginLogs(params)
        tableData.value = response.logs || []
        pagination.total = response.total || 0
      } catch (error) {
        ElMessage.error(t('loginLogs.loadDataFailed'))
        console.error('Failed to load data:', error)
      } finally {
        loading.value = false
      }
    }
    
    const handleSearch = () => {
      pagination.current = 1
      loadTableData()
    }
    
    const handleReset = () => {
      searchForm.user_id = ''
      searchForm.username = ''
      searchForm.status = ''
      searchForm.start_at = ''
      searchForm.end_at = ''
      pagination.current = 1
      loadTableData()
    }
    
    const handleViewDetails = (row) => {
      currentLog.value = { ...row }
      detailDialogVisible.value = true
    }
    
    const handleSizeChange = (size) => {
      pagination.size = size
      pagination.current = 1
      loadTableData()
    }
    
    const handleCurrentChange = (page) => {
      pagination.current = page
      loadTableData()
    }
    
    onMounted(() => {
      loadStats()
      loadTableData()
    })
    
    return {
      searchForm,
      tableData,
      loading,
      stats,
      pagination,
      detailDialogVisible,
      currentLog,
      formatDateTime,
      handleSearch,
      handleReset,
      handleViewDetails,
      handleSizeChange,
      handleCurrentChange,
      Search,
      Refresh,
      User,
      SuccessFilled,
      WarningFilled,
      Calendar
    }
  }
}
</script>

<style scoped>
.login-logs {
  padding: 20px;
}

.page-header {
  margin-bottom: 30px;
}

.page-header h1 {
  margin: 0 0 10px 0;
  font-size: 24px;
  color: #333;
}

.page-header p {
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
  width: 60px;
  height: 60px;
  border-radius: 8px;
  display: flex;
  align-items: center;
  justify-content: center;
  margin-right: 15px;
  font-size: 28px;
  color: white;
}

.stat-icon.total {
  background-color: #409eff;
}

.stat-icon.success {
  background-color: #67c23a;
}

.stat-icon.failed {
  background-color: #f56c6c;
}

.stat-icon.today {
  background-color: #e6a23c;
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

.search-card {
  margin-bottom: 20px;
}

.search-form {
  margin-bottom: 20px;
}

.table-card {
  margin-bottom: 20px;
}

.pagination {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

.user-agent {
  max-width: 300px;
  word-break: break-all;
  font-family: monospace;
  font-size: 12px;
  color: #666;
}
</style>