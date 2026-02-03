<template>
  <div class="users">
    <div class="page-header">
      <h1>用户管理</h1>
      <p>管理系统用户，支持用户增删改查和权限管理</p>
    </div>
    
    <el-card class="search-card">
      <div class="search-form">
        <el-form :inline="true" :model="searchForm">
          <el-form-item label="关键词">
            <el-input
              v-model="searchForm.keyword"
              placeholder="请输入用户名或邮箱"
              clearable
              @keyup.enter="handleSearch"
              style="width: 200px"
            />
          </el-form-item>
          
          <el-form-item label="角色">
            <el-select
              v-model="searchForm.role"
              placeholder="请选择角色"
              clearable
              style="width: 120px"
            >
              <el-option label="管理员" value="admin" />
              <el-option label="普通用户" value="user" />
            </el-select>
          </el-form-item>
          
          <el-form-item label="状态">
            <el-select
              v-model="searchForm.is_active"
              placeholder="请选择状态"
              clearable
              style="width: 120px"
            >
              <el-option label="启用" :value="true" />
              <el-option label="禁用" :value="false" />
            </el-select>
          </el-form-item>
          
          <el-form-item>
            <el-button type="primary" @click="handleSearch">
              <el-icon><Search /></el-icon>
              搜索
            </el-button>
            <el-button @click="handleReset">
              <el-icon><Refresh /></el-icon>
              重置
            </el-button>
          </el-form-item>
        </el-form>
      </div>
      
      <div class="table-actions">
        <el-button type="primary" @click="handleAdd">
          <el-icon><Plus /></el-icon>
          添加用户
        </el-button>
      </div>
    </el-card>
    
    <el-card class="table-card">
      <el-table
        :data="tableData"
        v-loading="loading"
        style="width: 100%"
      >
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="username" label="用户名" width="150" />
        <el-table-column prop="email" label="邮箱" min-width="200" />
        
        <el-table-column prop="role" label="角色" width="100">
          <template #default="{ row }">
            <el-tag :type="row.role === 'admin' ? 'danger' : 'info'">
              {{ row.role === 'admin' ? '管理员' : '普通用户' }}
            </el-tag>
          </template>
        </el-table-column>
        
        <el-table-column prop="is_active" label="状态" width="100">
          <template #default="{ row }">
            <el-switch
              v-model="row.is_active"
              :disabled="row.id === currentUserId"
              @change="handleStatusChange(row)"
            />
          </template>
        </el-table-column>
        
        <el-table-column prop="last_login" label="最后登录" width="180">
          <template #default="{ row }">
            {{ formatDate(row.last_login) }}
          </template>
        </el-table-column>
        
        <el-table-column prop="created_at" label="创建时间" width="180" />
        
        <el-table-column label="操作" width="250" fixed="right">
          <template #default="{ row }">
            <el-button
              type="primary"
              size="small"
              @click="handleEdit(row)"
              :disabled="row.id === currentUserId"
            >
              编辑
            </el-button>
            
            <el-button
              type="warning"
              size="small"
              @click="handleResetPassword(row)"
              :disabled="row.id === currentUserId"
            >
              重置密码
            </el-button>
            
            <el-button
              type="danger"
              size="small"
              @click="handleDelete(row)"
              :disabled="row.id === currentUserId"
            >
              删除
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
    
    <!-- 添加/编辑用户对话框 -->
    <el-dialog
      v-model="userDialogVisible"
      :title="dialogTitle"
      width="500px"
    >
      <el-form
        ref="userFormRef"
        :model="userForm"
        :rules="userRules"
        label-width="80px"
      >
        <el-form-item label="用户名" prop="username">
          <el-input
            v-model="userForm.username"
            placeholder="请输入用户名"
          />
        </el-form-item>
        
        <el-form-item label="邮箱" prop="email">
          <el-input
            v-model="userForm.email"
            placeholder="请输入邮箱"
          />
        </el-form-item>
        
        <el-form-item label="角色" prop="role">
          <el-select
            v-model="userForm.role"
            placeholder="请选择角色"
            style="width: 100%"
          >
            <el-option label="管理员" value="admin" />
            <el-option label="普通用户" value="user" />
          </el-select>
        </el-form-item>
        
        <el-form-item label="状态" prop="is_active">
          <el-switch
            v-model="userForm.is_active"
            active-text="启用"
            inactive-text="禁用"
          />
        </el-form-item>
        
        <el-form-item label="密码" prop="password" v-if="isAddMode">
          <el-input
            v-model="userForm.password"
            type="password"
            placeholder="请输入密码"
            show-password
          />
        </el-form-item>
        
        <el-form-item label="确认密码" prop="confirmPassword" v-if="isAddMode">
          <el-input
            v-model="userForm.confirmPassword"
            type="password"
            placeholder="请确认密码"
            show-password
          />
        </el-form-item>
      </el-form>
      
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="userDialogVisible = false">取消</el-button>
          <el-button type="primary" @click="handleUserSubmit" :loading="userLoading">
            确认
          </el-button>
        </span>
      </template>
    </el-dialog>
    
    <!-- 重置密码对话框 -->
    <el-dialog
      v-model="passwordDialogVisible"
      title="重置密码"
      width="400px"
    >
      <el-form
        ref="passwordFormRef"
        :model="passwordForm"
        :rules="passwordRules"
        label-width="80px"
      >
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
      </el-form>
      
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="passwordDialogVisible = false">取消</el-button>
          <el-button type="primary" @click="handlePasswordSubmit" :loading="passwordLoading">
            确认重置
          </el-button>
        </span>
      </template>
    </el-dialog>
  </div>
</template>

<script>
import { ref, reactive, computed, onMounted } from 'vue'
import { useStore } from 'vuex'
import { Search, Refresh, Plus } from '@element-plus/icons-vue'
import { userAPI } from '@/api'
import { ElMessage, ElMessageBox } from 'element-plus'

export default {
  name: 'Users',
  
  setup() {
    const store = useStore()
    const userFormRef = ref(null)
    const passwordFormRef = ref(null)
    
    const searchForm = reactive({
      keyword: '',
      role: '',
      is_active: ''
    })
    
    const tableData = ref([])
    const loading = ref(false)
    
    const pagination = reactive({
      current: 1,
      size: 20,
      total: 0
    })
    
    const userDialogVisible = ref(false)
    const userLoading = ref(false)
    const isAddMode = ref(true)
    const dialogTitle = computed(() => isAddMode.value ? '添加用户' : '编辑用户')
    
    const userForm = reactive({
      id: 0,
      username: '',
      email: '',
      role: 'user',
      is_active: true,
      password: '',
      confirmPassword: ''
    })
    
    const passwordDialogVisible = ref(false)
    const passwordLoading = ref(false)
    const editingUserId = ref(0)
    
    const passwordForm = reactive({
      newPassword: '',
      confirmPassword: ''
    })
    
    const currentUserId = computed(() => store.getters.userId)
    
    const userRules = {
      username: [
        { required: true, message: '请输入用户名', trigger: 'blur' },
        { min: 3, max: 50, message: '用户名长度在3-50个字符', trigger: 'blur' }
      ],
      email: [
        { required: true, message: '请输入邮箱', trigger: 'blur' },
        { type: 'email', message: '请输入正确的邮箱地址', trigger: 'blur' }
      ],
      role: [
        { required: true, message: '请选择角色', trigger: 'change' }
      ],
      password: [
        { required: true, message: '请输入密码', trigger: 'blur' },
        { min: 6, message: '密码长度不能少于6位', trigger: 'blur' }
      ],
      confirmPassword: [
        { required: true, message: '请确认密码', trigger: 'blur' },
        {
          validator: (rule, value, callback) => {
            if (value !== userForm.password) {
              callback(new Error('两次输入密码不一致'))
            } else {
              callback()
            }
          },
          trigger: 'blur'
        }
      ]
    }
    
    const passwordRules = {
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
    
    const loadTableData = async () => {
      try {
        loading.value = true
        
        const params = {
          page: pagination.current,
          page_size: pagination.size
        }
        
        if (searchForm.keyword) {
          params.keyword = searchForm.keyword
        }
        
        if (searchForm.role) {
          params.role = searchForm.role
        }
        
        if (searchForm.is_active !== '') {
          params.is_active = searchForm.is_active
        }
        
        const response = await userAPI.getUsers(params)
        tableData.value = response.users || []
        pagination.total = response.total || 0
      } catch (error) {
        ElMessage.error('加载数据失败')
        console.error('加载数据失败:', error)
      } finally {
        loading.value = false
      }
    }
    
    const handleSearch = () => {
      pagination.current = 1
      loadTableData()
    }
    
    const handleReset = () => {
      searchForm.keyword = ''
      searchForm.role = ''
      searchForm.is_active = ''
      pagination.current = 1
      loadTableData()
    }
    
    const handleAdd = () => {
      isAddMode.value = true
      resetUserForm()
      userDialogVisible.value = true
    }
    
    const handleEdit = (row) => {
      isAddMode.value = false
      Object.assign(userForm, {
        id: row.id,
        username: row.username,
        email: row.email,
        role: row.role,
        is_active: row.is_active,
        password: '',
        confirmPassword: ''
      })
      userDialogVisible.value = true
    }
    
    const handleDelete = async (row) => {
      try {
        await ElMessageBox.confirm(
          `确定要删除用户 "${row.username}" 吗？`,
          '确认删除',
          {
            confirmButtonText: '确定',
            cancelButtonText: '取消',
            type: 'warning'
          }
        )
        
        await userAPI.deleteUser(row.id)
        ElMessage.success('删除成功')
        loadTableData()
      } catch (error) {
        if (error !== 'cancel') {
          ElMessage.error(error.response?.data?.error || '删除失败')
        }
      }
    }
    
    const handleStatusChange = async (row) => {
      try {
        await userAPI.updateUser(row.id, {
          is_active: row.is_active
        })
        ElMessage.success('状态更新成功')
      } catch (error) {
        ElMessage.error(error.response?.data?.error || '状态更新失败')
        // 恢复原状态
        row.is_active = !row.is_active
      }
    }
    
    const handleResetPassword = (row) => {
      editingUserId.value = row.id
      passwordForm.newPassword = ''
      passwordForm.confirmPassword = ''
      passwordDialogVisible.value = true
    }
    
    const handleUserSubmit = async () => {
      if (!userFormRef.value) return
      
      try {
        const valid = await userFormRef.value.validate()
        if (!valid) return
        
        userLoading.value = true
        
        const userData = {
          username: userForm.username,
          email: userForm.email,
          role: userForm.role,
          is_active: userForm.is_active
        }
        
        if (isAddMode.value) {
          userData.password = userForm.password
          await userAPI.createUser(userData)
          ElMessage.success('用户添加成功')
        } else {
          await userAPI.updateUser(userForm.id, userData)
          ElMessage.success('用户更新成功')
        }
        
        userDialogVisible.value = false
        loadTableData()
      } catch (error) {
        ElMessage.error(error.response?.data?.error || '操作失败')
      } finally {
        userLoading.value = false
      }
    }
    
    const handlePasswordSubmit = async () => {
      if (!passwordFormRef.value) return
      
      try {
        const valid = await passwordFormRef.value.validate()
        if (!valid) return
        
        passwordLoading.value = true
        
        // 这里需要调用重置密码的API
        // 由于API没有直接的重置密码接口，我们可以通过更新用户信息来实现
        await userAPI.updateUser(editingUserId.value, {
          password: passwordForm.newPassword
        })
        
        ElMessage.success('密码重置成功')
        passwordDialogVisible.value = false
      } catch (error) {
        ElMessage.error(error.response?.data?.error || '密码重置失败')
      } finally {
        passwordLoading.value = false
      }
    }
    
    const resetUserForm = () => {
      Object.assign(userForm, {
        id: 0,
        username: '',
        email: '',
        role: 'user',
        is_active: true,
        password: '',
        confirmPassword: ''
      })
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
      loadTableData()
    })
    
    return {
      searchForm,
      tableData,
      loading,
      pagination,
      userDialogVisible,
      userLoading,
      isAddMode,
      dialogTitle,
      userForm,
      passwordDialogVisible,
      passwordLoading,
      currentUserId,
      passwordForm,
      userFormRef,
      passwordFormRef,
      userRules,
      passwordRules,
      formatDate,
      handleSearch,
      handleReset,
      handleAdd,
      handleEdit,
      handleDelete,
      handleStatusChange,
      handleResetPassword,
      handleUserSubmit,
      handlePasswordSubmit,
      handleSizeChange,
      handleCurrentChange,
      Search, Refresh, Plus
    }
  }
}
</script>

<style scoped>
.users {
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

.search-card {
  margin-bottom: 20px;
}

.search-form {
  margin-bottom: 20px;
}

.table-actions {
  display: flex;
  gap: 10px;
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
</style>