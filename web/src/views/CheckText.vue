<template>
  <div class="check-text">
    <div class="page-header">
      <h1>文本检查工具</h1>
      <p>检查文本中是否包含敏感词，支持过滤和替换功能</p>
    </div>
    
    <el-row :gutter="20">
      <el-col :xs="24" :lg="16">
        <el-card class="input-card">
          <template #header>
            <div class="card-header">
              <span>输入文本</span>
              <div class="header-actions">
                <el-button type="text" @click="handleClear">
                  <el-icon><Delete /></el-icon>
                  清空
                </el-button>
                
                <el-button type="text" @click="handleExample">
                  <el-icon><MagicStick /></el-icon>
                  示例
                </el-button>
              </div>
            </div>
          </template>
          
          <el-input
            v-model="inputText"
            type="textarea"
            :rows="12"
            placeholder="请输入要检查的文本..."
            resize="none"
            class="text-input"
          />
          
          <div class="input-stats">
            <span>字数：{{ wordCount }} 字</span>
            <span>字符数：{{ charCount }} 字符</span>
            <span>行数：{{ lineCount }} 行</span>
          </div>
        </el-card>
      </el-col>
      
      <el-col :xs="24" :lg="8">
        <el-card class="options-card">
          <template #header>
            <div class="card-header">
              <span>检查选项</span>
            </div>
          </template>
          
          <el-form :model="options" label-width="80px">
            <el-form-item label="检查模式">
              <el-radio-group v-model="options.mode">
                <el-radio label="check">仅检查</el-radio>
                <el-radio label="filter">过滤敏感词</el-radio>
                <el-radio label="replace">替换为*号</el-radio>
              </el-radio-group>
            </el-form-item>
            
            <el-form-item label="替换字符" v-if="options.mode === 'replace'">
              <el-input
                v-model="options.replaceChar"
                placeholder="请输入替换字符"
                style="width: 100px"
              />
            </el-form-item>
            
            <el-form-item label="分类过滤">
              <el-select
                v-model="options.categories"
                multiple
                placeholder="选择要检查的分类"
                style="width: 100%"
              >
                <el-option
                  v-for="category in categories"
                  :key="category"
                  :label="category"
                  :value="category"
                />
              </el-select>
            </el-form-item>
            
            <el-form-item label="级别过滤">
              <el-select
                v-model="options.levels"
                multiple
                placeholder="选择要检查的级别"
                style="width: 100%"
              >
                <el-option label="低" :value="1" />
                <el-option label="中" :value="2" />
                <el-option label="高" :value="3" />
              </el-select>
            </el-form-item>
          </el-form>
          
          <div class="check-actions">
            <el-button
              type="primary"
              :icon="Search"
              @click="handleCheck"
              :loading="checking"
              size="large"
              class="check-button"
            >
              开始检查
            </el-button>
          </div>
        </el-card>
      </el-col>
    </el-row>
    
    <el-card class="result-card" v-if="showResult">
      <template #header>
        <div class="card-header">
          <span>检查结果</span>
          <div class="result-stats">
            <el-tag :type="result.hasSensitive ? 'danger' : 'success'">
              {{ result.hasSensitive ? '包含敏感词' : '无敏感词' }}
            </el-tag>
            <span class="match-count">命中：{{ result.matches?.length || 0 }} 个</span>
            <span class="processing-time" v-if="result.processing_time">
              处理时间：{{ result.processing_time }}
            </span>
          </div>
        </div>
      </template>
      
      <div class="result-content">
        <div class="result-text" v-if="options.mode === 'check'">
          <div class="original-text">
            <h4>原始文本：</h4>
            <div class="text-display" v-html="highlightedText"></div>
          </div>
        </div>
        
        <div class="result-text" v-else-if="options.mode === 'filter'">
          <div class="filtered-text">
            <h4>过滤后文本：</h4>
            <div class="text-display">{{ result.filteredText || inputText }}</div>
          </div>
        </div>
        
        <div class="result-text" v-else-if="options.mode === 'replace'">
          <div class="replaced-text">
            <h4>替换后文本：</h4>
            <div class="text-display">{{ result.replacedText || inputText }}</div>
          </div>
        </div>
        
        <div class="match-list" v-if="result.matches?.length">
          <h4>命中敏感词：</h4>
          <el-table :data="result.matches" style="width: 100%">
            <el-table-column prop="word" label="敏感词" width="150">
              <template #default="{ row }">
                <span class="sensitive-word">{{ row.word }}</span>
              </template>
            </el-table-column>
            
            <el-table-column prop="category" label="分类" width="120">
              <template #default="{ row }">
                <el-tag>{{ row.category }}</el-tag>
              </template>
            </el-table-column>
            
            <el-table-column prop="level" label="级别" width="100">
              <template #default="{ row }">
                <el-tag :type="getLevelTagType(row.level)">
                  {{ getLevelText(row.level) }}
                </el-tag>
              </template>
            </el-table-column>
            
            <el-table-column prop="start" label="位置" width="120">
              <template #default="{ row }">
                第{{ row.start + 1 }}个字符
              </template>
            </el-table-column>
            
            <el-table-column prop="description" label="描述">
              <template #default="{ row }">
                {{ row.description || '--' }}
              </template>
            </el-table-column>
          </el-table>
        </div>
        
        <div class="no-match" v-else-if="showResult && !result.hasSensitive">
          <el-empty description="未检测到敏感词" />
        </div>
      </div>
      
      <div class="result-actions">
        <el-button
          type="primary"
          :icon="CopyDocument"
          @click="handleCopyResult"
        >
          复制结果
        </el-button>
        
        <el-button
          type="success"
          :icon="Download"
          @click="handleExportResult"
        >
          导出结果
        </el-button>
        
        <el-button
          type="info"
          :icon="Refresh"
          @click="handleResetResult"
        >
          重新检查
        </el-button>
      </div>
    </el-card>
  </div>
</template>

<script>
import { ref, reactive, computed, onMounted } from 'vue'
import { 
  Search, Delete, MagicStick, CopyDocument, Download, Refresh 
} from '@element-plus/icons-vue'
import { sensitiveWordAPI } from '@/api'
import { ElMessage } from 'element-plus'

export default {
  name: 'CheckText',
  
  setup() {
    const inputText = ref('')
    const categories = ref([])
    const checking = ref(false)
    const showResult = ref(false)
    
    const options = reactive({
      mode: 'check',
      replaceChar: '*',
      categories: [],
      levels: []
    })
    
    const result = reactive({
      hasSensitive: false,
      matches: [],
      filteredText: '',
      replacedText: '',
      processing_time: ''
    })
    
    const wordCount = computed(() => {
      return inputText.value.trim() ? inputText.value.trim().length : 0
    })
    
    const charCount = computed(() => {
      return inputText.value.length
    })
    
    const lineCount = computed(() => {
      return inputText.value.split('\n').length
    })
    
    const highlightedText = computed(() => {
      if (!result.matches?.length) return inputText.value
      
      let text = inputText.value
      const matches = [...result.matches].sort((a, b) => b.start - a.start)
      
      matches.forEach(match => {
        const start = match.start
        const end = start + match.word.length
        const before = text.slice(0, start)
        const word = text.slice(start, end)
        const after = text.slice(end)
        text = `${before}<span class="highlight">${word}</span>${after}`
      })
      
      return text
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
        const response = await sensitiveWordAPI.getCategories()
        // 后端返回的是对象数组 [{category: "政治", count: 2}, ...]
        // 我们需要转换为字符串数组 ["政治", "广告", ...]
        const categoryObjects = response.categories || []
        categories.value = categoryObjects.map(item => item.category)
      } catch (error) {
        console.error('加载分类失败:', error)
      }
    }
    
    const handleCheck = async () => {
      if (!inputText.value.trim()) {
        ElMessage.warning('请输入要检查的文本')
        return
      }
      
      try {
        checking.value = true
        showResult.value = true
        
        const data = {
          text: inputText.value,
          mode: options.mode,
          replace_char: options.replaceChar
        }
        
        if (options.categories.length > 0) {
          data.categories = options.categories
        }
        
        if (options.levels.length > 0) {
          data.levels = options.levels
        }
        
        let response
        switch (options.mode) {
          case 'check':
            response = await sensitiveWordAPI.checkText(data)
            break
          case 'filter':
            response = await sensitiveWordAPI.filterText(data)
            break
          case 'replace':
            response = await sensitiveWordAPI.replaceText(data)
            break
        }
        
        Object.assign(result, response)
      } catch (error) {
        ElMessage.error(error.response?.data?.error || '检查失败')
        console.error('检查失败:', error)
      } finally {
        checking.value = false
      }
    }
    
    const handleClear = () => {
      inputText.value = ''
      showResult.value = false
      Object.assign(result, {
        hasSensitive: false,
        matches: [],
        filteredText: '',
        replacedText: '',
        processing_time: ''
      })
    }
    
    const handleExample = () => {
      inputText.value = `这是一个测试文本，包含一些需要检查的内容。
比如：政治敏感词汇、色情内容、广告营销等。
系统应该能够检测到这些敏感词并进行处理。
测试敏感词：赌博、毒品、暴力等。`
    }
    
    const handleCopyResult = async () => {
      try {
        let textToCopy = ''
        
        if (options.mode === 'check') {
          textToCopy = inputText.value
        } else if (options.mode === 'filter') {
          textToCopy = result.filteredText || inputText.value
        } else if (options.mode === 'replace') {
          textToCopy = result.replacedText || inputText.value
        }
        
        await navigator.clipboard.writeText(textToCopy)
        ElMessage.success('已复制到剪贴板')
      } catch (error) {
        ElMessage.error('复制失败')
      }
    }
    
    const handleExportResult = () => {
      ElMessage.info('导出功能开发中...')
    }
    
    const handleResetResult = () => {
      showResult.value = false
      Object.assign(result, {
        hasSensitive: false,
        matches: [],
        filteredText: '',
        replacedText: '',
        processing_time: ''
      })
    }
    
    onMounted(() => {
      loadCategories()
    })
    
    return {
      inputText,
      categories,
      checking,
      showResult,
      options,
      result,
      wordCount,
      charCount,
      lineCount,
      highlightedText,
      getLevelTagType,
      getLevelText,
      handleCheck,
      handleClear,
      handleExample,
      handleCopyResult,
      handleExportResult,
      handleResetResult,
      Search, Delete, MagicStick, CopyDocument, Download, Refresh
    }
  }
}
</script>

<style scoped>
.check-text {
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

.input-card,
.options-card,
.result-card {
  margin-bottom: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.header-actions {
  display: flex;
  gap: 10px;
}

.text-input {
  margin-bottom: 15px;
}

.input-stats {
  display: flex;
  gap: 20px;
  font-size: 14px;
  color: #666;
}

.check-actions {
  text-align: center;
  margin-top: 20px;
}

.check-button {
  width: 100%;
  height: 50px;
  font-size: 16px;
}

.result-stats {
  display: flex;
  align-items: center;
  gap: 15px;
}

.match-count {
  font-size: 14px;
  color: #666;
}

.processing-time {
  font-size: 14px;
  color: #409eff;
  font-weight: 500;
}

.result-content {
  margin-bottom: 20px;
}

.result-text {
  margin-bottom: 30px;
}

.result-text h4 {
  margin: 0 0 10px 0;
  font-size: 16px;
  color: #333;
}

.text-display {
  padding: 15px;
  background: #f8f9fa;
  border-radius: 4px;
  border: 1px solid #e8e8e8;
  line-height: 1.6;
  white-space: pre-wrap;
  font-family: 'Microsoft YaHei', sans-serif;
}

.text-display .highlight {
  background: #ffd6d6;
  color: #f56c6c;
  padding: 2px 4px;
  border-radius: 2px;
  font-weight: bold;
}

.match-list {
  margin-top: 30px;
}

.match-list h4 {
  margin: 0 0 15px 0;
  font-size: 16px;
  color: #333;
}

.sensitive-word {
  color: #f56c6c;
  font-weight: bold;
}

.no-match {
  text-align: center;
  padding: 40px 0;
}

.result-actions {
  display: flex;
  justify-content: center;
  gap: 15px;
  padding-top: 20px;
  border-top: 1px solid #f0f0f0;
}
</style>