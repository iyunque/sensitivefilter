<template>
  <div class="categories-page">
    <div class="page-header">
      <h1>分类管理</h1>
      <p>管理敏感词分类，支持增删改查操作</p>
    </div>
    
    <el-card class="table-card">
      <div class="table-actions">
        <el-button type="primary" @click="handleAdd">
          <el-icon><Plus /></el-icon>
          添加分类
        </el-button>
        <el-button @click="loadTableData">
          <el-icon><Refresh /></el-icon>
          刷新
        </el-button>
      </div>
      
      <el-table
        :data="tableData"
        v-loading="loading"
        style="width: 100%"
        row-key="id"
      >
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="name" label="分类名称" min-width="120" />
        <el-table-column prop="label" label="显示名称" min-width="120" />
        <el-table-column prop="sort_order" label="排序" width="80" />
        <el-table-column prop="remark" label="备注" min-width="150" show-overflow-tooltip />
        <el-table-column prop="created_at" label="创建时间" width="180">
          <template #default="{ row }">
            {{ formatDate(row.created_at) }}
          </template>
        </el-table-column>
        
        <el-table-column label="操作" width="180" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link size="small" @click="handleEdit(row)">
              编辑
            </el-button>
            <el-button type="danger" link size="small" @click="handleDelete(row)">
              删除
            </el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
    
    <!-- 添加/编辑对话框 -->
    <el-dialog
      v-model="dialogVisible"
      :title="isEditMode ? '编辑分类' : '添加分类'"
      width="500px"
      @closed="handleDialogClosed"
    >
      <el-form
        ref="formRef"
        :model="form"
        :rules="rules"
        label-width="80px"
      >
        <el-form-item label="分类名称" prop="name">
          <el-input v-model="form.name" placeholder="请输入分类标识（英文）" />
        </el-form-item>
        <el-form-item label="显示名称" prop="label">
          <el-input v-model="form.label" placeholder="请输入显示名称（中文）" />
        </el-form-item>
        <el-form-item label="排序" prop="sort_order">
          <el-input-number v-model="form.sort_order" :min="0" :max="999" />
        </el-form-item>
        <el-form-item label="备注" prop="remark">
          <el-input v-model="form.remark" type="textarea" :rows="3" placeholder="请输入备注信息" />
        </el-form-item>
      </el-form>
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="dialogVisible = false">取消</el-button>
          <el-button type="primary" @click="handleSubmit" :loading="submitLoading">
            确定
          </el-button>
        </span>
      </template>
    </el-dialog>
  </div>
</template>

<script>
import { ref, reactive, onMounted } from 'vue'
import { categoryAPI } from '@/api'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus, Refresh, Search } from '@element-plus/icons-vue'

export default {
  name: 'Categories',
  components: { Plus, Refresh, Search },
  setup() {
    const loading = ref(false)
    const tableData = ref([])
    
    const dialogVisible = ref(false)
    const submitLoading = ref(false)
    const isEditMode = ref(false)
    const formRef = ref(null)
    
    const form = reactive({
      id: undefined,
      name: '',
      label: '',
      sort_order: 0,
      remark: ''
    })
    
    const rules = {
      name: [
        { required: true, message: '请输入分类名称', trigger: 'blur' },
        { min: 1, max: 50, message: '长度在 1 到 50 个字符', trigger: 'blur' }
      ],
      label: [
        { required: true, message: '请输入显示名称', trigger: 'blur' },
        { min: 1, max: 50, message: '长度在 1 到 50 个字符', trigger: 'blur' }
      ]
    }
    
    const loadTableData = async () => {
      try {
        loading.value = true
        const response = await categoryAPI.getCategories()
        tableData.value = response || []
      } catch (error) {
        ElMessage.error(error.response?.data?.error || '加载失败')
        console.error(error)
      } finally {
        loading.value = false
      }
    }
    
    const handleAdd = () => {
      isEditMode.value = false
      dialogVisible.value = true
      // form reset handled in closed
    }
    
    const handleEdit = (row) => {
      isEditMode.value = true
      dialogVisible.value = true
      Object.assign(form, {
        id: row.id,
        name: row.name,
        label: row.label,
        sort_order: row.sort_order,
        remark: row.remark
      })
    }
    
    const handleDelete = (row) => {
      ElMessageBox.confirm(
        `确定要删除分类 "${row.label}" 吗？这可能会影响关联的敏感词。`,
        '警告',
        {
          confirmButtonText: '确定',
          cancelButtonText: '取消',
          type: 'warning',
        }
      ).then(async () => {
        try {
          await categoryAPI.deleteCategory(row.id)
          ElMessage.success('删除成功')
          loadTableData()
        } catch (error) {
          ElMessage.error(error.response?.data?.error || '删除失败')
          console.error(error)
        }
      }).catch(() => {})
    }
    
    const handleSubmit = async () => {
      if (!formRef.value) return
      
      try {
        await formRef.value.validate()
        submitLoading.value = true
        
        if (isEditMode.value) {
          await categoryAPI.updateCategory(form.id, form)
          ElMessage.success('更新成功')
        } else {
          await categoryAPI.createCategory(form)
          ElMessage.success('创建成功')
        }
        
        dialogVisible.value = false
        loadTableData()
      } catch (error) {
        console.error(error)
        ElMessage.error(error.response?.data?.error || '操作失败')
      } finally {
        submitLoading.value = false
      }
    }
    
    const handleDialogClosed = () => {
      if (formRef.value) {
        formRef.value.resetFields()
      }
      Object.assign(form, {
        id: undefined,
        name: '',
        label: '',
        sort_order: 0,
        remark: ''
      })
    }
    
    const formatDate = (dateStr) => {
      if (!dateStr) return '-'
      const date = new Date(dateStr)
      return date.toLocaleString()
    }
    
    onMounted(() => {
      loadTableData()
    })
    
    return {
      loading,
      tableData,
      dialogVisible,
      submitLoading,
      isEditMode,
      form,
      rules,
      formRef,
      loadTableData,
      handleAdd,
      handleEdit,
      handleDelete,
      handleSubmit,
      handleDialogClosed,
      formatDate
    }
  }
}
</script>

<style scoped>
.page-header {
  margin-bottom: 20px;
}

.table-card {
  margin-bottom: 20px;
}

.table-actions {
  margin-bottom: 16px;
  display: flex;
  gap: 10px;
}
</style>
