<template>
  <div class="profile">
    <div class="page-header">
      <h1>个人资料</h1>
      <p>管理您的个人信息和账户设置</p>
    </div>
    
    <el-row :gutter="20">
      <el-col :xs="24" :lg="8">
        <el-card class="profile-card">
          <div class="profile-header">
            <div class="avatar-section">
              <el-avatar :size="100" :src="userAvatar">
                {{ userInfo?.username?.charAt(0)?.toUpperCase() }}
              </el-avatar>
              <div class="avatar-actions">
                <el-button type="text" @click="handleAvatarUpload">
                  <el-icon><Camera /></el-icon>
                  更换头像
                </el-button>
              </div>
            </div>
            
            <div class="user-info">
              <h3>{{ userInfo?.username }}</h3>
              <p>
                <el-tag :type="userInfo?.role === 'admin' ? 'danger' : 'info'">
                  {{ userInfo?.role === 'admin' ? '管理员' : '普通用户' }}
                </el-tag>
              </p>
              <p class="user-email">{{ userInfo?.email }}</p>
              <p class="user-login">最后登录：{{ formatDate(userInfo?.last_login) }}</p>
            </div>
          </div>
          
          <div class="profile-stats">
            <div class="stat-item">
              <div class="stat-value">{{ stats?.sensitiveWords || 0 }}</div>
              <div class="stat-label">敏感词数量</div>
            </div>
            <div class="stat-item">
              <div class="stat-value">{{ stats?.apiCalls || 0 }}</div>
              <div class="stat-label">API调用</div>
            </div>
            <div class="stat-item">
              <div class="stat-value">{{ stats?.users || 0 }}</div>
              <div class="stat-label">用户数量</div>
            </div>
          </div>
        </el-card>
      </el-col>
      
      <el-col :xs="24" :lg="16">
        <el-card class="settings-card">
          <el-tabs v-model="activeTab">
            <el-tab-pane label="基本信息" name="info">
              <el-form
                ref="infoFormRef"
                :model="infoForm"
                :rules="infoRules"
                label-width="100px"
              >
                <el-form-item label="用户名" prop="username">
                  <el-input
                    v-model="infoForm.username"
                    placeholder="请输入用户名"
                  />
                </el-form-item>
                
                <el-form-item label="邮箱" prop="email">
                  <el-input
                    v-model="infoForm.email"
                    placeholder="请输入邮箱"
                  />
                </el-form-item>
                
                <el-form-item>
                  <el-button
                    type="primary"
                    @click="handleUpdateInfo"
                    :loading="infoLoading"
                  >
                    保存修改
                  </el-button>
                </el-form-item>
              </el-form>
            </el-tab-pane>
            
            <el-tab-pane label="修改密码" name="password">
              <el-form
                ref="passwordFormRef"
                :model="passwordForm"
                :rules="passwordRules"
                label-width="100px"
              >
                <el-form-item label="当前密码" prop="oldPassword">
                  <el-input
                    v-model="passwordForm.oldPassword"
                    type="password"
                    placeholder="请输入当前密码"
                    show-password
                  />
                </el-form-item>
                
                <el-form-item label="新密码" prop="newPassword">
                  <el-input
                    v-model="passwordForm.newPassword"
                    type="password"
                    placeholder="请输入新密码"
                    show-password
                  />
                </el-form-item>
                
                <el-form-item label="确认密码" prop="confirmPassword">
                  <el-input
                    v-model="passwordForm.confirmPassword"
                    type="password"
                    placeholder="请确认新密码"
                    show-password
                  />
                </el-form-item>
                
                <el-form-item>
                  <el-button
                    type="primary"
                    @click="handleChangePassword"
                    :loading="passwordLoading"
                  >
                    修改密码
                  </el-button>
                </el-form-item>
              </el-form>
            </el-tab-pane>
            
            <el-tab-pane label="账户安全" name="security">
              <div class="security-settings">
                <h4>登录记录</h4>
                <el-table :data="loginHistory" style="width: 100%">
                  <el-table-column prop="time" label="登录时间" width="180" />
                  <el-table-column prop="ip" label="IP地址" width="150" />
                  <el-table-column prop="location" label="位置" />
                  <el-table-column prop="device" label="设备" />
                </el-table>
                
                <div class="security-actions">
                  <el-button type="warning" @click="handleLogoutOther">
                    <el-icon><SwitchButton /></el-icon>
                    退出其他设备
                  </el-button>
                  
                  <el-button type="danger" @click="handleDeleteAccount">
                    <el-icon><Delete /></el-icon>
                    注销账户
                  </el-button>
                </div>
              </div>
            </el-tab-pane>
          </el-tabs>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script>
import { ref, reactive, computed, onMounted } from 'vue'
import { useStore } from 'vuex'
import { Camera, SwitchButton, Delete } from '@element-plus/icons-vue'
import { authAPI, sensitiveWordAPI } from '@/api'
import { ElMessage, ElMessageBox } from 'element-plus'

export default {
  name: 'Profile',
  
  setup() {
    const store = useStore()
    const infoFormRef = ref(null)
    const passwordFormRef = ref(null)
    
    const activeTab = ref('info')
    const infoLoading = ref(false)
    const passwordLoading = ref(false)
    const stats = ref({})
    const loginHistory = ref([])
    
    const userInfo = computed(() => store.getters.userInfo)
    const userAvatar = computed(() => {
      if (userInfo.value?.avatar) {
        // 如果头像字段是Base64字符串，直接使用
        if (userInfo.value.avatar.startsWith('data:image')) {
          return userInfo.value.avatar
        }
        // 如果是URL，直接使用
        return userInfo.value.avatar
      }
      return ''
    })
    
    const infoForm = reactive({
      username: '',
      email: ''
    })
    
    const passwordForm = reactive({
      oldPassword: '',
      newPassword: '',
      confirmPassword: ''
    })
    
    const infoRules = {
      username: [
        { required: true, message: '请输入用户名', trigger: 'blur' },
        { min: 3, max: 50, message: '用户名长度在3-50个字符', trigger: 'blur' }
      ],
      email: [
        { required: true, message: '请输入邮箱', trigger: 'blur' },
        { type: 'email', message: '请输入正确的邮箱地址', trigger: 'blur' }
      ]
    }
    
    const passwordRules = {
      oldPassword: [
        { required: true, message: '请输入当前密码', trigger: 'blur' }
      ],
      newPassword: [
        { required: true, message: '请输入新密码', trigger: 'blur' },
        { min: 6, message: '密码长度不能少于6位', trigger: 'blur' }
      ],
      confirmPassword: [
        { required: true, message: '请确认新密码', trigger: 'blur' },
        {
          validator: (rule, value, callback) => {
            if (value !== passwordForm.newPassword) {
              callback(new Error('两次输入密码不一致'))
            } else {
              callback()
            }
          },
          trigger: 'blur'
        }
      ]
    }
    
    const formatDate = (date) => {
      if (!date) return '--'
      return new Date(date).toLocaleString()
    }
    
    const loadUserInfo = () => {
      if (userInfo.value) {
        infoForm.username = userInfo.value.username
        infoForm.email = userInfo.value.email
      }
    }
    
    const loadStats = async () => {
      try {
        const response = await sensitiveWordAPI.getStats()
        stats.value = response.stats || {}
      } catch (error) {
        console.error('加载统计信息失败:', error)
      }
    }
    
    const loadLoginHistory = async () => {
      // 这里可以加载登录历史记录
      loginHistory.value = [
        {
          time: new Date().toLocaleString(),
          ip: '192.168.1.100',
          location: '中国 北京',
          device: 'Chrome/Windows'
        },
        {
          time: new Date(Date.now() - 86400000).toLocaleString(),
          ip: '192.168.1.101',
          location: '中国 上海',
          device: 'Firefox/Windows'
        }
      ]
    }
    
    const handleUpdateInfo = async () => {
      if (!infoFormRef.value) return
      
      try {
        const valid = await infoFormRef.value.validate()
        if (!valid) return
        
        infoLoading.value = true
        
        await store.dispatch('updateProfile', {
          username: infoForm.username,
          email: infoForm.email
        })
        
        ElMessage.success('个人信息更新成功')
      } catch (error) {
        ElMessage.error(error.response?.data?.error || '更新失败')
      } finally {
        infoLoading.value = false
      }
    }
    
    const handleChangePassword = async () => {
      if (!passwordFormRef.value) return
      
      try {
        const valid = await passwordFormRef.value.validate()
        if (!valid) return
        
        passwordLoading.value = true
        
        await store.dispatch('changePassword', {
          oldPassword: passwordForm.oldPassword,
          newPassword: passwordForm.newPassword
        })
        
        ElMessage.success('密码修改成功')
        
        // 清空表单
        passwordForm.oldPassword = ''
        passwordForm.newPassword = ''
        passwordForm.confirmPassword = ''
        
        if (passwordFormRef.value) {
          passwordFormRef.value.resetFields()
        }
      } catch (error) {
        ElMessage.error(error.response?.data?.error || '密码修改失败')
      } finally {
        passwordLoading.value = false
      }
    }
    
    const handleAvatarUpload = () => {
      // 创建隐藏的文件输入元素
      const input = document.createElement('input')
      input.type = 'file'
      input.accept = 'image/*'
      input.style.display = 'none'
      
      input.onchange = async (e) => {
        const file = e.target.files[0]
        if (!file) return
        
        // 验证文件类型
        if (!file.type.startsWith('image/')) {
          ElMessage.error('请选择图片文件')
          return
        }
        
        // 验证文件大小（限制为2MB）
        if (file.size > 2 * 1024 * 1024) {
          ElMessage.error('图片大小不能超过2MB')
          return
        }
        
        try {
          // 读取文件为Base64
          const reader = new FileReader()
          
          reader.onload = async (event) => {
            try {
              const base64String = event.target.result
              
              // 发送到服务器
              const response = await authAPI.uploadAvatar({
                avatar: base64String
              })
              
              // 更新用户信息
              if (response.user) {
                store.commit('SET_USER', response.user)
                ElMessage.success('头像上传成功')
              }
            } catch (error) {
              ElMessage.error(error.response?.data?.error || '头像上传失败')
            }
          }
          
          reader.onerror = () => {
            ElMessage.error('读取文件失败')
          }
          
          reader.readAsDataURL(file)
        } catch (error) {
          ElMessage.error('处理文件失败')
        }
      }
      
      // 触发文件选择
      document.body.appendChild(input)
      input.click()
      document.body.removeChild(input)
    }
    
    const handleLogoutOther = async () => {
      try {
        await ElMessageBox.confirm(
          '确定要退出其他设备的登录吗？',
          '确认操作',
          {
            confirmButtonText: '确定',
            cancelButtonText: '取消',
            type: 'warning'
          }
        )
        
        // 这里可以调用API退出其他设备
        ElMessage.success('已退出其他设备')
      } catch (error) {
        // 用户取消
      }
    }
    
    const handleDeleteAccount = async () => {
      try {
        await ElMessageBox.confirm(
          '确定要注销账户吗？此操作不可恢复！',
          '确认注销',
          {
            confirmButtonText: '确定',
            cancelButtonText: '取消',
            type: 'error'
          }
        )
        
        // 这里可以调用API删除账户
        ElMessage.success('账户注销成功')
        await store.dispatch('logout')
      } catch (error) {
        // 用户取消
      }
    }
    
    onMounted(() => {
      loadUserInfo()
      loadStats()
      loadLoginHistory()
    })
    
    return {
      activeTab,
      infoLoading,
      passwordLoading,
      stats,
      loginHistory,
      userInfo,
      userAvatar,
      infoForm,
      passwordForm,
      infoFormRef,
      passwordFormRef,
      infoRules,
      passwordRules,
      formatDate,
      handleUpdateInfo,
      handleChangePassword,
      handleAvatarUpload,
      handleLogoutOther,
      handleDeleteAccount,
      Camera, SwitchButton, Delete
    }
  }
}
</script>

<style scoped>
.profile {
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

.profile-card,
.settings-card {
  margin-bottom: 20px;
}

.profile-header {
  text-align: center;
  margin-bottom: 30px;
}

.avatar-section {
  margin-bottom: 20px;
}

.avatar-actions {
  margin-top: 10px;
}

.user-info h3 {
  margin: 0 0 10px 0;
  font-size: 20px;
  color: #333;
}

.user-email {
  margin: 10px 0;
  color: #666;
  font-size: 14px;
}

.user-login {
  margin: 5px 0;
  color: #999;
  font-size: 12px;
}

.profile-stats {
  display: flex;
  justify-content: space-around;
  padding: 20px 0;
  border-top: 1px solid #f0f0f0;
}

.stat-item {
  text-align: center;
}

.stat-value {
  font-size: 24px;
  font-weight: bold;
  color: #409eff;
  margin-bottom: 5px;
}

.stat-label {
  font-size: 14px;
  color: #666;
}

.security-settings {
  padding: 20px 0;
}

.security-settings h4 {
  margin: 0 0 15px 0;
  font-size: 16px;
  color: #333;
}

.security-actions {
  margin-top: 30px;
  display: flex;
  gap: 15px;
}
</style>