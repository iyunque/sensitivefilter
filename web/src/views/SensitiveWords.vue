<template>
  <div class="sensitive-words">
    <div class="page-header">
      <h1>敏感词管理</h1>
      <p>管理系统的敏感词库，支持增删改查操作</p>
    </div>
    
    <el-card class="search-card">
      <div class="search-form">
        <el-form :inline="true" :model="searchForm">
          <el-form-item label="关键词">
            <el-input
              v-model="searchForm.keyword"
              placeholder="请输入敏感词或分类"
              clearable
              @keyup.enter="handleSearch"
            />
          </el-form-item>
          
          <el-form-item label="分类">
            <el-select
              v-model="searchForm.category"
              placeholder="请选择分类"
              clearable
              style="width: 150px"
            >
              <el-option
                v-for="category in categories"
                :key="category.name"
                :label="category.label"
                :value="category.name"
              />
            </el-select>
          </el-form-item>
          
          <el-form-item label="级别">
            <el-select
              v-model="searchForm.level"
              placeholder="请选择级别"
              clearable
              style="width: 120px"
            >
              <el-option label="低" :value="1" />
              <el-option label="中" :value="2" />
              <el-option label="高" :value="3" />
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
          添加敏感词
        </el-button>
        
        <el-button type="success" @click="handleBatchAdd">
          <el-icon><Upload /></el-icon>
          批量添加
        </el-button>
        
        <el-button type="warning" @click="handleExport">
          <el-icon><Download /></el-icon>
          导出数据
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
        <el-table-column prop="word" label="敏感词" min-width="150">
          <template #default="{ row }">
            <span class="word-text">{{ row.word }}</span>
          </template>
        </el-table-column>
        
        <el-table-column prop="category" label="分类" width="120">
          <template #default="{ row }">
            <el-tag>{{ row.category_rel ? row.category_rel.label : row.category }}</el-tag>
          </template>
        </el-table-column>
        
        <el-table-column prop="level" label="级别" width="100">
          <template #default="{ row }">
            <el-tag :type="getLevelTagType(row.level)">
              {{ getLevelText(row.level) }}
            </el-tag>
          </template>
        </el-table-column>
        
        <el-table-column prop="description" label="描述" min-width="200">
          <template #default="{ row }">
            <span class="description">{{ row.description || '--' }}</span>
          </template>
        </el-table-column>
        
        <el-table-column prop="created_at" label="创建时间" width="180" />
        
        <el-table-column prop="updated_at" label="更新时间" width="180" />
        
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <el-button
              type="primary"
              size="small"
              @click="handleEdit(row)"
            >
              编辑
            </el-button>
            
            <el-button
              type="danger"
              size="small"
              @click="handleDelete(row)"
            >
              删除
            </el-button>
          </template>
        </el-table-column>
      </el-table>
      
      <div class="pagination">
        <el-pagination
          v-model:current-page="pagination.current"
          v-model:page-size="pagination.size"
          :total="pagination.total"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
        />
      </div>
    </el-card>
    
    <!-- 批量添加对话框 -->
    <el-dialog
      v-model="batchDialogVisible"
      title="批量添加敏感词"
      width="600px"
    >
      <el-form :model="batchForm" label-width="80px">
        <el-form-item label="格式说明">
          <div class="format-tips">
            <p>每行一个敏感词，格式：敏感词|分类|级别|描述</p>
            <p>示例：</p>
            <pre>政治敏感|政治|3|涉及政治内容
色情内容|色情|3|涉及色情内容
广告营销|广告|2|涉及广告营销</pre>
            <p>说明：级别1=低，2=中，3=高</p>
          </div>
        </el-form-item>
        
        <el-form-item label="敏感词列表">
          <el-input
            v-model="batchForm.content"
            type="textarea"
            :rows="10"
            placeholder="请输入敏感词列表..."
          />
        </el-form-item>
      </el-form>
      
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="batchDialogVisible = false">取消</el-button>
          <el-button type="primary" @click="handleBatchSubmit" :loading="batchLoading">
            确认添加
          </el-button>
        </span>
      </template>
    </el-dialog>
  </div>
</template>

<script>
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { sensitiveWordAPI, categoryAPI } from '@/api'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Search, Refresh, Plus, Upload, Download, Edit, Delete } from '@element-plus/icons-vue'

export default {
  name: 'SensitiveWords',
  
  setup() {
    const router = useRouter()
    
    const searchForm = reactive({
      keyword: '',
      category: '',
      level: ''
    })
    
    const tableData = ref([])
    const categories = ref([])
    const loading = ref(false)
    
    const pagination = reactive({
      current: 1,
      size: 20,
      total: 0
    })
    
    const batchDialogVisible = ref(false)
    const batchLoading = ref(false)
    const batchForm = reactive({
      content: ''
    })
    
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
    
    const loadCategories = async () => {
      try {
        // 调用 categoryAPI.getCategories() 获取统计信息 (包含 category, label, count)
        // 或者是 categoryAPI.getCategories() (CRUD list)
        // 根据之前的 api/index.js 修改，这里调用的是 /category-stats
        // 现在的 /category-stats 返回 [{category, label, count}]
        const response = await categoryAPI.getCategories()
        // 这里的 categories 是 stats 对象数组
        // 如果我们使用的是 CRUD 列表接口 (/categories)，则返回 [{id, name, label, ...}]
        // 无论哪种，只要包含 name (或 category) 和 label 即可。
        // 为了安全起见，我们映射一下
        
        // 注意：categoryAPI.getCategories() 在 index.js 中实际上被改成了调用 /category-stats
        // 后端 GetCategories(stats) 返回 SensitiveWordCategory{Category, Label, Count}
        // 所以 response 应该是 SensitiveWordCategory 数组
        
        // 如果这里直接赋值，模板中已经在用 category.name 和 category.label
        // SensitiveWordCategory 中的字段是 Category 和 Label (对应 json: category, label)
        // 所以 response item 有 category 和 label 属性
        
        // 但是模板中之前写的是:
        // :key="category.name"
        // :value="category.name"
        // :label="category.label"
        
        // SensitiveWordCategory 的 JSON 字段是 "category" (对应 Name) 和 "label"
        // 所以模板应该用 category.category 和 category.label
        // 或者我们在这里转换一下
        
        categories.value = (response || []).map(item => ({
            name: item.category || item.name, // 兼容 stats (category) 和 CRUD (name)
            label: item.label || item.category || item.name // 如果 label 为空，回退到 category/name
        }))
      } catch (error) {
        console.error('加载分类失败:', error)
      }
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
        
        if (searchForm.category) {
          params.category = searchForm.category
        }
        
        if (searchForm.level) {
          params.level = searchForm.level
        }
        
        const response = await sensitiveWordAPI.getWords(params)
        tableData.value = response.words || []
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
      searchForm.category = ''
      searchForm.level = ''
      pagination.current = 1
      loadTableData()
    }
    
    const handleAdd = () => {
      router.push('/sensitive-words/add')
    }
    
    const handleEdit = (row) => {
      router.push(`/sensitive-words/edit/${row.id}`)
    }
    
    const handleDelete = async (row) => {
      try {
        await ElMessageBox.confirm(
          `确定要删除敏感词 "${row.word}" 吗？`,
          '确认删除',
          {
            confirmButtonText: '确定',
            cancelButtonText: '取消',
            type: 'warning'
          }
        )
        
        await sensitiveWordAPI.deleteWord(row.id)
        ElMessage.success('删除成功')
        loadTableData()
      } catch (error) {
        if (error !== 'cancel') {
          ElMessage.error(error.response?.data?.error || '删除失败')
        }
      }
    }
    
    const handleBatchAdd = () => {
      batchForm.content = ''
      batchDialogVisible.value = true
    }
    
    const handleBatchSubmit = async () => {
      if (!batchForm.content.trim()) {
        ElMessage.warning('请输入敏感词内容')
        return
      }
      
      try {
        batchLoading.value = true
        
        const words = batchForm.content
          .split('\n')
          .filter(line => line.trim())
          .map(line => {
            const parts = line.split('|')
            return {
              word: parts[0]?.trim() || '',
              category: parts[1]?.trim() || '其他',
              level: parseInt(parts[2]?.trim()) || 2,
              description: parts[3]?.trim() || ''
            }
          })
        
        await sensitiveWordAPI.batchAddWords({ words })
        
        ElMessage.success(`成功添加 ${words.length} 个敏感词`)
        batchDialogVisible.value = false
        loadTableData()
      } catch (error) {
        ElMessage.error(error.response?.data?.error || '批量添加失败')
      } finally {
        batchLoading.value = false
      }
    }
    
    const handleExport = () => {
      // 这里可以实现导出功能
      ElMessage.info('导出功能开发中...')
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
      loadCategories()
      loadTableData()
    })
    
    return {
      searchForm,
      tableData,
      categories,
      loading,
      pagination,
      batchDialogVisible,
      batchLoading,
      batchForm,
      getLevelTagType,
      getLevelText,
      handleSearch,
      handleReset,
      handleAdd,
      handleEdit,
      handleDelete,
      handleBatchAdd,
      handleBatchSubmit,
      handleExport,
      handleSizeChange,
      handleCurrentChange,
      Search, Plus, Upload, Download, Refresh
    }
  }
}
</script>

<style scoped>
.sensitive-words {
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

.word-text {
  font-weight: 500;
  color: #333;
}

.description {
  color: #666;
  font-size: 14px;
  line-height: 1.4;
}

.pagination {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

.format-tips {
  background: #f8f9fa;
  padding: 15px;
  border-radius: 4px;
  font-size: 14px;
  color: #666;
}

.format-tips p {
  margin: 5px 0;
}

.format-tips pre {
  background: #f1f3f4;
  padding: 10px;
  border-radius: 4px;
  margin: 10px 0;
  font-family: 'Courier New', monospace;
  font-size: 12px;
  overflow-x: auto;
}
</style>