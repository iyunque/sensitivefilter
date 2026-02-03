<template>
  <el-dropdown @command="handleLanguageChange" trigger="click">
    <div class="language-switcher">
      <el-icon><MapLocation /></el-icon>
      <span class="language-name">{{ currentLanguageName }}</span>
      <el-icon><ArrowDown /></el-icon>
    </div>
    
    <template #dropdown>
      <el-dropdown-menu>
        <el-dropdown-item
          v-for="locale in supportedLocales"
          :key="locale.code"
          :command="locale.code"
          :class="{ active: currentLocale === locale.code }"
        >
          <span class="locale-item">
            <span class="flag">{{ locale.flag }}</span>
            <span class="name">{{ locale.name }}</span>
            <span class="native-name">({{ locale.nativeName }})</span>
          </span>
        </el-dropdown-item>
      </el-dropdown-menu>
    </template>
  </el-dropdown>
</template>

<script>
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { MapLocation, ArrowDown } from '@element-plus/icons-vue'
import { getSupportedLocales, setLocale } from '@/i18n'

export default {
  name: 'LanguageSwitcher',
  
  components: {
    MapLocation,
    ArrowDown
  },
  
  setup() {
    const { locale } = useI18n()
    
    const supportedLocales = getSupportedLocales()
    const currentLocale = computed(() => locale.value)
    
    const currentLanguageName = computed(() => {
      const current = supportedLocales.find(l => l.code === locale.value)
      return current ? current.nativeName : '中文'
    })
    
    const handleLanguageChange = (newLocale) => {
      if (newLocale !== locale.value) {
        setLocale(newLocale)
        // 刷新页面以应用语言更改
        window.location.reload()
      }
    }
    
    return {
      supportedLocales,
      currentLocale,
      currentLanguageName,
      handleLanguageChange
    }
  }
}
</script>

<style scoped>
.language-switcher {
  display: flex;
  align-items: center;
  cursor: pointer;
  padding: 8px 12px;
  border-radius: 4px;
  transition: background-color 0.3s;
}

.language-switcher:hover {
  background-color: #f5f5f5;
}

.language-switcher .el-icon {
  margin-right: 6px;
  font-size: 16px;
}

.language-name {
  margin: 0 6px;
  font-size: 14px;
  font-weight: 500;
}

.locale-item {
  display: flex;
  align-items: center;
  padding: 4px 0;
}

.flag {
  margin-right: 8px;
  font-size: 16px;
}

.name {
  flex: 1;
  font-weight: 500;
}

.native-name {
  margin-left: 8px;
  color: #999;
  font-size: 12px;
}

.el-dropdown-item.active {
  background-color: #f0f9ff;
  color: #409eff;
}
</style>