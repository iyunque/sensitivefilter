<template>
  <div class="sensitive-word-form">
    <div class="page-header">
      <h1>{{ isEditMode ? '编辑敏感词' : '添加敏感词' }}</h1>
      <p>{{ isEditMode ? '修改敏感词信息' : '添加新的敏感词到系统' }}</p>
    </div>
    
    <el-card class="form-card">
      <el-form
        ref="formRef"
        :model="form"
        :rules="rules"
        label-width="100px"
      >
        <el-form-item label="敏感词" prop="word">
          <el-input
            v-model="form.word"
            placeholder="请输入敏感词"
            style="width: 300px"
          />
          <div class="form-tips">敏感词内容，支持中文、英文、数字等</div>
        </el-form-item>
        
        <el-form-item label="分类" prop="category_id">
          <el-select
            v-model="form.category_id"
            placeholder="请选择分类"
            style="width: 200px"
            filterable
          >
            <el-option
              v-for="category in categories"
              :key="category.id"
              :label="category.label"
              :value="category.id"
            />
          </el-select>
          <div class="form-tips">敏感词所属分类</div>
        </el-form-item>
        
        <el-form-item label="级别" prop="level">
          <el-select v-model="form.level" style="width: 120px">
            <el-option label="低" :value="1" />
            <el-option label="中" :value="2" />
            <el-option label="高" :value="3" />
          </el-select>
          <div class="form-tips">敏感词严重程度</div>
        </el-form-item>
        
        <el-form-item label="描述" prop="description">
          <el-input
            v-model="form.description"
            type="textarea"
            :rows="4"
            placeholder="请输入敏感词描述"
            style="width: 400px"
          />
          <div class="form-tips">敏感词的详细描述，可选</div>
        </el-form-item>
        
        <el-form-item label="替换词" prop="replacement">
          <el-input
            v-model="form.replacement"
            placeholder="请输入替换词"
            style="width: 300px"
          />
          <div class="form-tips">敏感词的替换词，可选</div>
        </el-form-item>
        
        <el-form-item label="状态" prop="is_active">
          <el-switch
            v-model="form.is_active"
            active-text="启用"
            inactive-text="禁用"
          />
          <div class="form-tips">是否启用该敏感词</div>
        </el-form-item>
        
        <el-form-item>
          <el-button type="primary" @click="handleSubmit" :loading="loading">
            {{ isEditMode ? '保存修改' : '添加敏感词' }}
          </el-button>
          <el-button @click="handleCancel">
            取消
          </el-button>
        </el-form-item>
      </el-form>
    </el-card>
    
    <div class="form-tips-section">
      <h4>填写说明：</h4>
      <ul>
        <li><strong>敏感词</strong>：必填项，支持中文、英文、数字等字符</li>
        <li><strong>分类</strong>：必填项，可选择已有分类或输入新分类</li>
        <li><strong>级别</strong>：必填项，表示敏感词的严重程度
          <ul>
            <li><strong>低</strong>：一般性敏感词，如广告营销</li>
            <li><strong>中</strong>：中等敏感词，如暴力内容</li>
            <li><strong>高</strong>：高度敏感词，如政治、色情内容</li>
          </ul>
        </li>
        <li><strong>描述</strong>：可选项，用于说明敏感词的具体含义</li>
        <li><strong>替换词</strong>：可选项，用于替换敏感词的内容</li>
        <li><strong>状态</strong>：控制敏感词是否生效</li>
      </ul>
    </div>
  </div>
</template>

<script>
import { ref, reactive, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { sensitiveWordAPI, categoryAPI } from '@/api'
import { ElMessage } from 'element-plus'

export default {
  name: 'SensitiveWordForm',
  
  setup() {
    const route = useRoute()
    const router = useRouter()
    const formRef = ref(null)
    
    const loading = ref(false)
    const categories = ref([])
    
    const isEditMode = computed(() => route.name === 'EditSensitiveWord')
    const wordId = computed(() => route.params.id)
    
    const form = reactive({
      word: '',
      category: '',
      category_id: undefined,
      level: 2,
      description: '',
      replacement: '',
      is_active: true
    })
    
    const rules = {
      word: [
        { required: true, message: '请输入敏感词', trigger: 'blur' },
        { min: 1, max: 100, message: '敏感词长度在1-100个字符', trigger: 'blur' }
      ],
      category_id: [
        { required: true, message: '请选择分类', trigger: 'change' }
      ],
      level: [
        { required: true, message: '请选择级别', trigger: 'change' }
      ]
    }
    
    const loadCategories = async () => {
      try {
        const response = await categoryAPI.getCategories()
        categories.value = response || []
      } catch (error) {
        console.error('加载分类失败:', error)
      }
    }
    
    const loadWordData = async () => {
      if (!isEditMode.value) return
      
      try {
        loading.value = true
        const response = await sensitiveWordAPI.getWords({ id: wordId.value })
        
        if (response.words && response.words.length > 0) {
          const wordData = response.words[0]
          Object.assign(form, {
            word: wordData.word,
            category: wordData.category,
            category_id: wordData.category_id || undefined, // Make sure backend returns this
            level: wordData.level,
            description: wordData.remark || '', // Note: remark vs description mapping
            replacement: '', // Replacement not stored in DB?
            is_active: wordData.is_active !== false
          })
          
          // If category_id is missing but category name exists, try to find ID from loaded categories
          if (!form.category_id && form.category && categories.value.length > 0) {
             const cat = categories.value.find(c => c.name === form.category || c.label === form.category)
             if (cat) {
                 form.category_id = cat.id
             }
          }
        }
      } catch (error) {
        ElMessage.error(error.response?.data?.error || '加载敏感词数据失败')
        console.error('加载数据失败:', error)
      } finally {
        loading.value = false
      }
    }
    
    const handleSubmit = async () => {
      if (!formRef.value) return
      
      try {
        const valid = await formRef.value.validate()
        if (!valid) return
        
        loading.value = true
        
        const data = {
          word: form.word,
          category_id: form.category_id,
          level: form.level,
          remark: form.description,
          // replacement: form.replacement,
          is_active: form.is_active
        }
        
        // Find category name for compatibility
        const selectedCat = categories.value.find(c => c.id === form.category_id)
        if (selectedCat) {
            data.category = selectedCat.name
        }
        
        if (isEditMode.value) {
          await sensitiveWordAPI.updateWord(wordId.value, data)
          ElMessage.success('更新敏感词成功')
        } else {
          await sensitiveWordAPI.addWord(data)
          ElMessage.success('添加敏感词成功')
        }
        
        router.push('/sensitive-words')
      } catch (error) {
        ElMessage.error(error.response?.data?.error || '操作失败')
      } finally {
        loading.value = false
      }
    }
    
    const handleCancel = () => {
      router.push('/sensitive-words')
    }
    
    onMounted(() => {
      loadCategories()
      if (isEditMode.value) {
        loadWordData()
      }
    })
    
    return {
      formRef,
      loading,
      categories,
      isEditMode,
      form,
      rules,
      handleSubmit,
      handleCancel
    }
  }
}
</script>

<style scoped>
.sensitive-word-form {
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

.form-card {
  margin-bottom: 30px;
}

.form-tips {
  margin-top: 5px;
  margin-left: 10px;
  font-size: 12px;
  color: #999;
}

.form-tips-section {
  padding: 20px;
  background: #f8f9fa;
  border-radius: 4px;
  border: 1px solid #e8e8e8;
}

.form-tips-section h4 {
  margin: 0 0 15px 0;
  font-size: 16px;
  color: #333;
}

.form-tips-section ul {
  margin: 0;
  padding-left: 20px;
  color: #666;
}

.form-tips-section li {
  margin-bottom: 8px;
  line-height: 1.5;
}

.form-tips-section li strong {
  color: #333;
}

.form-tips-section ul ul {
  margin-top: 5px;
  margin-bottom: 10px;
  padding-left: 20px;
  color: #666;
}
</style>