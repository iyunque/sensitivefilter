<template>
  <div class="settings">
    <div class="page-header">
      <h1>系统设置</h1>
      <p>管理系统配置和参数设置</p>
    </div>
    
    <el-card class="settings-card">
      <el-tabs v-model="activeTab">
        <el-tab-pane label="基本设置" name="basic">
          <el-form
            ref="basicFormRef"
            :model="basicForm"
            :rules="basicRules"
            label-width="120px"
          >
            <el-form-item label="系统名称" prop="systemName">
              <el-input
                v-model="basicForm.systemName"
                placeholder="请输入系统名称"
                style="width: 300px"
              />
            </el-form-item>
            
            <el-form-item label="同步间隔" prop="syncInterval">
              <el-input-number
                v-model="basicForm.syncInterval"
                :min="1"
                :max="60"
                controls-position="right"
              />
              <span class="unit">分钟</span>
              <div class="form-tips">敏感词从数据库同步到内存的间隔时间</div>
            </el-form-item>
            
            <el-form-item label="自动重载" prop="autoReload">
              <el-switch v-model="basicForm.autoReload" />
              <div class="form-tips">是否在敏感词更新后自动重新加载</div>
            </el-form-item>
            
            <el-form-item label="默认分类" prop="defaultCategory">
              <el-input
                v-model="basicForm.defaultCategory"
                placeholder="请输入默认分类"
                style="width: 200px"
              />
              <div class="form-tips">添加敏感词时的默认分类</div>
            </el-form-item>
            
            <el-form-item label="默认级别" prop="defaultLevel">
              <el-select v-model="basicForm.defaultLevel" style="width: 120px">
                <el-option label="低" :value="1" />
                <el-option label="中" :value="2" />
                <el-option label="高" :value="3" />
              </el-select>
            </el-form-item>
            
            <el-form-item>
              <el-button type="primary" @click="handleSaveBasic" :loading="basicLoading">
                保存设置
              </el-button>
              <el-button @click="handleResetBasic">
                恢复默认
              </el-button>
            </el-form-item>
          </el-form>
        </el-tab-pane>
        
        <el-tab-pane label="安全设置" name="security">
          <el-form
            ref="securityFormRef"
            :model="securityForm"
            :rules="securityRules"
            label-width="120px"
          >
            <el-form-item label="JWT密钥" prop="jwtSecret">
              <el-input
                v-model="securityForm.jwtSecret"
                type="password"
                placeholder="请输入JWT密钥"
                show-password
                style="width: 400px"
              />
              <div class="form-tips">用于生成和验证JWT令牌的密钥</div>
            </el-form-item>
            
            <el-form-item label="Token有效期" prop="tokenExpire">
              <el-input-number
                v-model="securityForm.tokenExpire"
                :min="1"
                :max="720"
                controls-position="right"
              />
              <span class="unit">小时</span>
              <div class="form-tips">用户登录令牌的有效期</div>
            </el-form-item>
            
            <el-form-item label="密码强度" prop="passwordStrength">
              <el-select v-model="securityForm.passwordStrength" style="width: 200px">
                <el-option label="低强度（6位以上）" :value="1" />
                <el-option label="中强度（8位以上，包含字母数字）" :value="2" />
                <el-option label="高强度（10位以上，包含大小写字母、数字、特殊字符）" :value="3" />
              </el-select>
            </el-form-item>
            
            <el-form-item label="登录失败限制" prop="loginFailLimit">
              <el-input-number
                v-model="securityForm.loginFailLimit"
                :min="1"
                :max="10"
                controls-position="right"
              />
              <span class="unit">次</span>
              <div class="form-tips">连续登录失败次数限制</div>
            </el-form-item>
            
            <el-form-item label="锁定时间" prop="lockTime">
              <el-input-number
                v-model="securityForm.lockTime"
                :min="1"
                :max="60"
                controls-position="right"
              />
              <span class="unit">分钟</span>
              <div class="form-tips">登录失败后的锁定时间</div>
            </el-form-item>
            
            <el-form-item>
              <el-button type="primary" @click="handleSaveSecurity" :loading="securityLoading">
                保存设置
              </el-button>
            </el-form-item>
          </el-form>
        </el-tab-pane>
        
        <el-tab-pane label="API设置" name="api">
          <el-form
            ref="apiFormRef"
            :model="apiForm"
            :rules="apiRules"
            label-width="120px"
          >
            <el-form-item label="API前缀" prop="apiPrefix">
              <el-input
                v-model="apiForm.apiPrefix"
                placeholder="请输入API前缀"
                style="width: 300px"
              />
              <div class="form-tips">API接口的前缀路径</div>
            </el-form-item>
            
            <el-form-item label="启用CORS" prop="enableCORS">
              <el-switch v-model="apiForm.enableCORS" />
              <div class="form-tips">是否启用跨域资源共享</div>
            </el-form-item>
            
            <el-form-item label="速率限制" prop="rateLimit">
              <el-input-number
                v-model="apiForm.rateLimit"
                :min="0"
                :max="1000"
                controls-position="right"
              />
              <span class="unit">请求/秒</span>
              <div class="form-tips">0表示不限制</div>
            </el-form-item>
            
            <el-form-item label="请求超时" prop="requestTimeout">
              <el-input-number
                v-model="apiForm.requestTimeout"
                :min="1"
                :max="60"
                controls-position="right"
              />
              <span class="unit">秒</span>
              <div class="form-tips">API请求超时时间</div>
            </el-form-item>
            
            <el-form-item label="启用日志" prop="enableLog">
              <el-switch v-model="apiForm.enableLog" />
              <div class="form-tips">是否记录API访问日志</div>
            </el-form-item>
            
            <el-form-item>
              <el-button type="primary" @click="handleSaveApi" :loading="apiLoading">
                保存设置
              </el-button>
            </el-form-item>
          </el-form>
        </el-tab-pane>
        
        <el-tab-pane label="系统维护" name="maintenance">
          <div class="maintenance-content">
            <h4>数据备份</h4>
            <div class="backup-section">
              <el-button type="primary" @click="handleBackup">
                <el-icon><Download /></el-icon>
                备份数据
              </el-button>
              <el-button type="success" @click="handleRestore">
                <el-icon><Upload /></el-icon>
                恢复数据
              </el-button>
              <div class="backup-tips">
                <p>备份文件将包含：敏感词数据、用户数据、系统配置</p>
                <p>备份文件格式：JSON</p>
              </div>
            </div>
            
            <h4>系统日志</h4>
            <div class="log-section">
              <el-button type="info" @click="handleViewLogs">
                <el-icon><Document /></el-icon>
                查看日志
              </el-button>
              <el-button type="warning" @click="handleClearLogs">
                <el-icon><Delete /></el-icon>
                清空日志
              </el-button>
            </div>
            
            <h4>系统状态</h4>
            <div class="status-section">
              <el-descriptions :column="2" border>
                <el-descriptions-item label="系统版本">v1.0.0</el-descriptions-item>
                <el-descriptions-item label="运行时间">{{ systemStatus.uptime }}</el-descriptions-item>
                <el-descriptions-item label="内存使用">{{ systemStatus.memory }}</el-descriptions-item>
                <el-descriptions-item label="CPU使用率">{{ systemStatus.cpu }}</el-descriptions-item>
                <el-descriptions-item label="数据库连接">{{ systemStatus.dbConnection }}</el-descriptions-item>
                <el-descriptions-item label="敏感词数量">{{ systemStatus.sensitiveWords }}</el-descriptions-item>
              </el-descriptions>
            </div>
            
            <h4>危险操作</h4>
            <div class="danger-section">
              <el-button type="danger" @click="handleClearAllData">
                <el-icon><Warning /></el-icon>
                清空所有数据
              </el-button>
              <el-button type="danger" @click="handleResetSystem">
                <el-icon><Refresh /></el-icon>
                重置系统
              </el-button>
              <div class="danger-tips">
                <p class="danger-text">⚠️ 警告：这些操作不可恢复，请谨慎操作！</p>
              </div>
            </div>
          </div>
        </el-tab-pane>
      </el-tabs>
    </el-card>
  </div>
</template>

<script>
import { ref, reactive, onMounted } from 'vue'
import { Download, Upload, Document, Delete, Warning, Refresh } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'

export default {
  name: 'Settings',
  
  setup() {
    const activeTab = ref('basic')
    const basicFormRef = ref(null)
    const securityFormRef = ref(null)
    const apiFormRef = ref(null)
    
    const basicLoading = ref(false)
    const securityLoading = ref(false)
    const apiLoading = ref(false)
    
    const basicForm = reactive({
      systemName: '敏感词过滤系统',
      syncInterval: 5,
      autoReload: true,
      defaultCategory: '其他',
      defaultLevel: 2
    })
    
    const securityForm = reactive({
      jwtSecret: 'sensitive-filter-secret-key',
      tokenExpire: 24,
      passwordStrength: 2,
      loginFailLimit: 5,
      lockTime: 30
    })
    
    const apiForm = reactive({
      apiPrefix: '/api/v1',
      enableCORS: true,
      rateLimit: 100,
      requestTimeout: 30,
      enableLog: true
    })
    
    const systemStatus = reactive({
      uptime: '3天2小时',
      memory: '256MB/1GB',
      cpu: '15%',
      dbConnection: '正常',
      sensitiveWords: '1,234'
    })
    
    const basicRules = {
      systemName: [
        { required: true, message: '请输入系统名称', trigger: 'blur' }
      ],
      syncInterval: [
        { required: true, message: '请输入同步间隔', trigger: 'blur' }
      ]
    }
    
    const securityRules = {
      jwtSecret: [
        { required: true, message: '请输入JWT密钥', trigger: 'blur' },
        { min: 16, message: '密钥长度不能少于16位', trigger: 'blur' }
      ]
    }
    
    const apiRules = {
      apiPrefix: [
        { required: true, message: '请输入API前缀', trigger: 'blur' }
      ]
    }
    
    const handleSaveBasic = async () => {
      if (!basicFormRef.value) return
      
      try {
        const valid = await basicFormRef.value.validate()
        if (!valid) return
        
        basicLoading.value = true
        
        // 模拟API调用
        await new Promise(resolve => setTimeout(resolve, 1000))
        
        ElMessage.success('基本设置保存成功')
      } catch (error) {
        ElMessage.error('保存失败')
      } finally {
        basicLoading.value = false
      }
    }
    
    const handleResetBasic = () => {
      Object.assign(basicForm, {
        systemName: '敏感词过滤系统',
        syncInterval: 5,
        autoReload: true,
        defaultCategory: '其他',
        defaultLevel: 2
      })
      ElMessage.success('已恢复默认设置')
    }
    
    const handleSaveSecurity = async () => {
      if (!securityFormRef.value) return
      
      try {
        const valid = await securityFormRef.value.validate()
        if (!valid) return
        
        securityLoading.value = true
        
        // 模拟API调用
        await new Promise(resolve => setTimeout(resolve, 1000))
        
        ElMessage.success('安全设置保存成功')
      } catch (error) {
        ElMessage.error('保存失败')
      } finally {
        securityLoading.value = false
      }
    }
    
    const handleSaveApi = async () => {
      if (!apiFormRef.value) return
      
      try {
        const valid = await apiFormRef.value.validate()
        if (!valid) return
        
        apiLoading.value = true
        
        // 模拟API调用
        await new Promise(resolve => setTimeout(resolve, 1000))
        
        ElMessage.success('API设置保存成功')
      } catch (error) {
        ElMessage.error('保存失败')
      } finally {
        apiLoading.value = false
      }
    }
    
    const handleBackup = async () => {
      try {
        await ElMessageBox.confirm(
          '确定要备份系统数据吗？',
          '确认备份',
          {
            confirmButtonText: '确定',
            cancelButtonText: '取消',
            type: 'info'
          }
        )
        
        // 模拟备份操作
        ElMessage.success('数据备份成功')
      } catch (error) {
        // 用户取消
      }
    }
    
    const handleRestore = async () => {
      try {
        await ElMessageBox.confirm(
          '确定要恢复系统数据吗？此操作会覆盖现有数据！',
          '确认恢复',
          {
            confirmButtonText: '确定',
            cancelButtonText: '取消',
            type: 'warning'
          }
        )
        
        // 模拟恢复操作
        ElMessage.success('数据恢复成功')
      } catch (error) {
        // 用户取消
      }
    }
    
    const handleViewLogs = () => {
      ElMessage.info('日志查看功能开发中...')
    }
    
    const handleClearLogs = async () => {
      try {
        await ElMessageBox.confirm(
          '确定要清空系统日志吗？',
          '确认清空',
          {
            confirmButtonText: '确定',
            cancelButtonText: '取消',
            type: 'warning'
          }
        )
        
        ElMessage.success('日志已清空')
      } catch (error) {
        // 用户取消
      }
    }
    
    const handleClearAllData = async () => {
      try {
        await ElMessageBox.confirm(
          '确定要清空所有数据吗？此操作不可恢复！',
          '确认清空',
          {
            confirmButtonText: '确定',
            cancelButtonText: '取消',
            type: 'error'
          }
        )
        
        ElMessage.success('数据已清空')
      } catch (error) {
        // 用户取消
      }
    }
    
    const handleResetSystem = async () => {
      try {
        await ElMessageBox.confirm(
          '确定要重置系统吗？此操作会恢复所有设置为默认值！',
          '确认重置',
          {
            confirmButtonText: '确定',
            cancelButtonText: '取消',
            type: 'error'
          }
        )
        
        ElMessage.success('系统已重置')
      } catch (error) {
        // 用户取消
      }
    }
    
    onMounted(() => {
      // 可以在这里加载设置数据
    })
    
    return {
      activeTab,
      basicFormRef,
      securityFormRef,
      apiFormRef,
      basicLoading,
      securityLoading,
      apiLoading,
      basicForm,
      securityForm,
      apiForm,
      systemStatus,
      basicRules,
      securityRules,
      apiRules,
      handleSaveBasic,
      handleResetBasic,
      handleSaveSecurity,
      handleSaveApi,
      handleBackup,
      handleRestore,
      handleViewLogs,
      handleClearLogs,
      handleClearAllData,
      handleResetSystem,
      Download, Upload, Document, Delete, Warning, Refresh
    }
  }
}
</script>

<style scoped>
.settings {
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

.settings-card {
  margin-bottom: 20px;
}

.unit {
  margin-left: 10px;
  color: #666;
}

.form-tips {
  margin-top: 5px;
  font-size: 12px;
  color: #999;
}

.maintenance-content {
  padding: 20px 0;
}

.maintenance-content h4 {
  margin: 20px 0 15px 0;
  font-size: 16px;
  color: #333;
  border-bottom: 1px solid #f0f0f0;
  padding-bottom: 10px;
}

.backup-section,
.log-section,
.status-section,
.danger-section {
  margin-bottom: 30px;
  padding: 20px;
  background: #f8f9fa;
  border-radius: 4px;
  border: 1px solid #e8e8e8;
}

.backup-tips {
  margin-top: 15px;
  font-size: 12px;
  color: #666;
}

.backup-tips p {
  margin: 5px 0;
}

.danger-tips {
  margin-top: 15px;
  padding: 10px;
  background: #fff2f0;
  border-radius: 4px;
  border: 1px solid #ffccc7;
}

.danger-text {
  color: #f5222d;
  font-weight: bold;
  margin: 0;
}
</style>
