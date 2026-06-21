<template>
  <div id="app" class="app-container">
    <el-header class="header">
      <div class="header-left">
        <h2>
          <el-icon><Monitor /></el-icon> {{ typeof config.app.title === 'object' ? config.app.title[selectedLanguage] : config.app.title }}
        </h2>
      </div>
      <div class="header-center">
        <el-select v-model="selectedDevice" :placeholder="t('label.selectDevice')" :disabled="isSending" style="width: 250px" size="small">
          <el-option v-for="device in devices" :key="device" :label="device" :value="device">
            <div style="display: flex; flex-direction: column; gap: 4px;">
              <span style="font-weight: 600; font-size: 13px; margin-left: 5px;">{{ device }}</span>
            </div>
          </el-option>
        </el-select>
        <div class="control-buttons">
          <el-button type="primary" :icon="VideoPlay" @click="startSending" :disabled="isSending || !selectedDevice" size="small">{{ t('button.send') }}</el-button>
          <el-button type="warning" :icon="VideoPause" @click="stopSending" :disabled="!isSending" size="small">{{ t('button.stop') }}</el-button>
        </div>
      </div>
      <div class="header-right">
        <el-select v-model="selectedLanguage" size="small" @change="handleLanguageChange" style="width: 80px; margin-right: 15px">
          <el-option v-for="lang in languages" :key="lang.value" :label="lang.label" :value="lang.value">
            <div style="display: flex; flex-direction: column; gap: 4px;">
              <span style="font-weight: 600; font-size: 13px; margin-left: 5px;">{{ lang.label }}</span>
            </div>
          </el-option>
        </el-select>
        <el-switch v-model="isDarkMode" inline-prompt :active-text="t('label.darkMode')" :inactive-text="t('label.lightMode')" @change="handleThemeChange" size="small" style="margin-right: 15px" />
      </div>
    </el-header>
    <el-main class="container">
      <!-- 文件选择 -->
      <div class="section">
        <h3>{{ t('title.fileList') }}</h3>
        <div class="file-actions">
          <el-button 
            size="small"
            type="primary" 
            :icon="Document" 
            @click="addFile" 
            :disabled="isSending"
            plain
          >{{ t('button.addFile') }}</el-button>
          <el-button 
            size="small"
            type="primary" 
            :icon="Folder" 
            @click="addFolder" 
            :disabled="isSending"
            plain
          >{{ t('button.addFolder') }}</el-button>
          <el-button 
            size="small"
            type="danger" 
            :icon="Delete" 
            @click="clearFiles" 
            :disabled="isSending"
            plain
          >{{ t('button.clearFiles') }}</el-button>
        </div>
        <div class="file-section">
          <el-table 
            :data="selectedFiles" 
            class="file-table"
            :empty-text="t('other.emptyFileList')"
            show-header="true"
          >
            <el-table-column type="index" width="60" :label="t('table.index')" />
            <el-table-column flex-grow="1" :label="t('table.filePath')">
              <template #default="{row}">
                <div class="file-item-content">
                  <el-icon v-if="row.isFolder" class="file-icon"><Folder /></el-icon>
                  <el-icon v-else class="file-icon"><Document /></el-icon>
                  <span class="file-name" :title="row.path">{{ row.path }}</span>
                </div>
              </template>
            </el-table-column>
            <el-table-column width="100" :label="t('table.operation')">
              <template #default="{ $index }">
                <el-button 
                  circle 
                  size="small" 
                  type="danger" 
                  :icon="Delete"
                  @click="removeFile($index)"
                  :disabled="isSending"
                  style="background-color: #f56c6c; border-color: #f56c6c;"
                  :title="t('button.delete')"
                >
                </el-button>
              </template>
            </el-table-column>
          </el-table>
        </div>
      </div>

      <!-- 发送和循环配置 -->
      <div class="section">
        <h3>{{ t('title.sendConfig') }}</h3>
        <div class="config-grid">
          <div class="config-item full-width">
            <div class="radio-group">
              <el-radio-group v-model="speedControlMode" size="medium" :disabled="isSending">
                <el-radio label="topspeed" class="radio-item">{{ t('speedMode.topspeed') }}</el-radio>
                <el-radio label="multiplier" class="radio-item">{{ t('speedMode.multiplier') }}</el-radio>
                <el-radio label="pps" class="radio-item">{{ t('speedMode.pps') }}</el-radio>
                <el-radio label="mbps" class="radio-item">{{ t('speedMode.mbps') }}</el-radio>
              </el-radio-group>
            </div>
          </div>
          
            <!-- 倍速设置 -->
            <div class="config-item" v-if="speedControlMode === 'multiplier'">
              <div class="config-row">
                <span class="config-label indent-label">{{ t('label.multiplier') }}</span>
                <el-input-number 
                  v-model="config.sender.speed" 
                  :min="0.1" 
                  :max="1000" 
                  :step="multiplierStep" 
                  size="small" 
                  :disabled="isSending"
                ></el-input-number>
                <span class="speed-unit">{{ t('other.unit.x') }}</span>
              </div>
            </div>
            
            <!-- 数据包/秒设置 -->
            <div class="config-item" v-if="speedControlMode === 'pps'">
              <div class="config-row">
                <span class="config-label indent-label">{{ t('label.pps') }}</span>
                <el-input-number 
                  v-model="config.sender.pps" 
                  :min="1" 
                  :max="100000" 
                  :step="ppsStep" 
                  size="small" 
                  :disabled="isSending"
                ></el-input-number>
                <span class="speed-unit">{{ t('other.unit.pps') }}</span>
              </div>
            </div>
            
            <!-- 带宽速率设置 -->
            <div class="config-item" v-if="speedControlMode === 'mbps'">
              <div class="config-row">
                <span class="config-label indent-label">{{ t('label.mbps') }}</span>
                <el-input-number 
                  v-model="config.sender.mbps" 
                  :min="0.1" 
                  :max="10000" 
                  :step="mbpsStep" 
                  size="small" 
                  :disabled="isSending"
                ></el-input-number>
                <span class="speed-unit">{{ t('other.unit.mbps') }}</span>
              </div>
            </div>
          
            <!-- 截断MTU配置 -->
            <div class="config-item full-width">
              <el-checkbox v-model="config.sender.truncate_mtu" :disabled="isSending">{{ t('label.truncateMTU') }}</el-checkbox>
            </div>
            
            <!-- 循环配置 -->
            <div class="config-item full-width">
              <el-checkbox v-model="enableLoop" :disabled="isSending">{{ t('label.enableLoop') }}</el-checkbox>
            </div>
            <div class="config-item full-width" v-if="enableLoop">
              <div class="config-row">
                <span class="config-label indent-label">{{ t('label.loopCount') }}</span>
                <el-input-number 
                  v-model="config.sender.loop_count" 
                  :min="0" 
                  :max="1000" 
                  :step="loopCountStep" 
                  size="small" 
                  :disabled="isSending"
                ></el-input-number>
                <span class="speed-unit">{{ t('other.infiniteLoop') }}</span>
              </div>
            </div>
            <div class="config-item full-width" v-if="enableLoop">
              <div class="config-row">
                <span class="config-label indent-label">{{ t('label.loopDelay') }}</span>
                <el-input-number 
                  v-model="config.sender.loop_delay" 
                  :min="0" 
                  :max="10000" 
                  :step="loopDelayStep" 
                  size="small" 
                  style="width: 120px;" 
                  :disabled="isSending"
                ></el-input-number>
                <span class="speed-unit">{{ t('other.unit.ms') }}</span>
              </div>
            </div>
        </div>
      </div>

      <!-- 统计信息 -->
      <div class="section">
        <h3>{{ t('title.stats') }}</h3>
        <div class="stats-info">
          <div class="stats-row">
            <span class="stats-label">{{ t('stats.currentFile') }}</span>
            <span class="stats-value">{{ stats.current_file || '' }}</span>
          </div>
          <div class="stats-row">
            <span class="stats-label">{{ t('stats.packetsSent') }}</span>
            <span class="stats-value">{{ stats.packet_count ? stats.packet_count.toLocaleString() : 0 }}</span>
          </div>
          <div class="stats-row">
            <span class="stats-label">{{ t('stats.status') }}</span>
            <span class="stats-value">{{ sendingStatus }}</span>
          </div>
          <div class="stats-row">
            <span class="stats-label">{{ t('stats.fileProgress') }}</span>
            <span class="progress-text">{{ stats.current_file_index || 0 }}/{{ stats.total_files || 0 }}</span>
            <div v-if="stats.total_files > 0" class="custom-progress">
              <div class="custom-progress-bar" :style="{ width: (stats.file_progress || 0) + '%' }"></div>
            </div>
          </div>
          <div class="stats-row">
            <span class="stats-label">{{ t('stats.packetProgress') }}</span>
            <span class="progress-text">{{ stats.current_file_packets_sent || 0 }}/{{ stats.current_file_total_packets || 0 }}</span>
            <div v-if="stats.current_file_total_packets > 0" class="custom-progress">
              <div class="custom-progress-bar" :style="{ width: (stats.packet_progress || 0) + '%' }"></div>
            </div>
          </div>
        </div>
      </div>
    </el-main>
    <el-footer class="status-bar">
      <div class="status-item">
        <span class="status-label">{{ t('stats.duration') }}</span>
        <el-tag type="primary" size="small" class="status-tag">{{ stats.duration !== undefined ? stats.duration : '-' }}</el-tag>
      </div>
      <div class="status-item">
        <span class="status-label">{{ t('stats.rate') }}</span>
        <el-tag type="success" size="small" class="status-tag">{{ stats.mbps !== undefined ? stats.mbps : '-' }}</el-tag>
        <el-tag type="warning" size="small" class="status-tag">{{ stats.pps !== undefined ? stats.pps : '-' }}</el-tag>
      </div>
      <div class="status-item">
        <span class="status-label">{{ t('stats.failed') }}</span>
        <el-tag type="error" size="small" class="status-tag">{{ stats.failed_count !== undefined ? stats.failed_count : '-' }}</el-tag>
      </div>
      <div class="status-item right">
        <span class="status-label">{{ enableLoop ? t('stats.loopProgress', { loop: stats.current_loop || 1 }) : t('stats.progress') }}</span>
        <el-tag type="primary" size="small" class="status-tag">{{ getSendProgress() }}%</el-tag>
      </div>
    </el-footer>
  </div>

  <!-- 文件浏览器对话框 -->
  <el-dialog
    v-model="fileBrowserVisible"
    :title="dialogTitle"
    width="600px"
    height="80vh"
  >
    <div class="file-browser">
      <div class="file-browser-header">
        <el-breadcrumb separator="/">
          <el-breadcrumb-item v-for="(item, index) in breadcrumb" :key="index" @click="navigateTo(item.path)">
            {{ item.name }}
          </el-breadcrumb-item>
        </el-breadcrumb>
      </div>
      <div class="file-browser-content">
        <el-tree
          :data="fileTree"
          node-key="path"
          :props="fileTreeProps"
          @node-click="handleFileClick"
          @check-change="handleCheckChange"
          :show-checkbox="currentOperation !== 'folder'"
          :check-strictly="true"
          default-expand-all
        >
          <template #default="{ node, data }">
            <div class="file-item">
              <el-icon v-if="data.isFolder"><Folder /></el-icon>
              <el-icon v-else><Document /></el-icon>
              <span class="file-name" :title="data.name">{{ data.name }}</span>
              <span v-if="!data.isFolder" class="file-size">{{ formatFileSize(data.size) }}</span>
              <el-icon 
                v-if="currentOperation === 'folder' && data.isFolder" 
                class="folder-select-icon"
                @click.stop="selectFolder(data)"
                title="选择文件夹"
              >
                <Plus />
              </el-icon>
            </div>
          </template>
        </el-tree>
      </div>
      <div class="file-browser-footer" v-if="currentOperation !== 'folder'">
        <el-button @click="fileBrowserVisible = false">取消</el-button>
        <el-button type="primary" @click="selectFile">选择</el-button>
      </div>
    </div>
  </el-dialog>
</template>

<script setup lang="ts">
import { Monitor, Document, Folder, Delete, Plus, VideoPlay, VideoPause } from '@element-plus/icons-vue'
import { ref, onMounted, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { ApiService, initializeApiService, isServer } from './services/apiService'
import { t, setLanguage, currentLanguage } from './i18n'

// 类型定义
interface Config {
  sender: {
    truncate_mtu: boolean // 是否截断MTU
    pps: number
    mbps: number
    loop_count: number
    loop_delay: number
    speed: number // 倍速值
  }
  app: {
    title: string
    width: number
    height: number
    log_level: string
  }
}

interface Stats {
  error?: string
  packet_count: number
  failed_count: number
  total_bytes: number
  duration: string
  pps: string
  mbps: string
  is_completed: boolean
  current_file?: string
  current_file_index?: number
  total_files?: number
  file_progress?: number
  current_file_packets_sent?: number
  current_file_total_packets?: number
  packet_progress?: number
  current_loop?: number
  total_loops?: number
  loop_progress?: number
}

// 类型定义
interface FileItem {
  path: string
  isFolder: boolean
}

// 状态
const devices = ref<string[]>([])
const selectedDevice = ref<string>('')
const speedControlMode = ref<string>('topspeed') // 速度控制模式：topspeed, multiplier, pps, mbps
const enableLoop = ref<boolean>(false) // 是否开启循环
const selectedFiles = ref<FileItem[]>([])
const selectedLanguage = ref<string>('zh') // 当前语言
const languages = ref([
  { label: '中文', value: 'zh' },
  { label: 'English', value: 'en' }
]) // 语言列表
const config = ref<Config>({
  sender: {
    truncate_mtu: false, // 是否截断MTU
    pps: 1000,
    mbps: 1024,
    loop_count: 1,
    loop_delay: 1000,
    speed: 1.0 // 倍速值
  },
  app: {
    title: '网络数据包播放器',
    width: 1000,
    height: 800,
    log_level: 'info'
  }
})
const stats = ref<Stats>({
  packet_count: 0,
  failed_count: 0,
  total_bytes: 0,
  duration: '',
  pps: '',
  mbps: '',
  is_completed: false,
  current_file: '',
  current_file_index: 0,
  total_files: 0,
  file_progress: 0,
  current_file_packets_sent: 0,
  current_file_total_packets: 0,
  packet_progress: 0
})
const isSending = ref(false)

// 当前正在发送的文件列表
const sendingStatus = ref<string>(t('status.idle')) // 发送状态
const isDarkMode = ref<boolean>(false) // 是否为深色模式
const multiplierStep = ref<number>(0.1) // 倍速值步长
const ppsStep = ref<number>(100) // 数据包/秒步长
const mbpsStep = ref<number>(1) // 带宽速率步长
const loopCountStep = ref<number>(1) // 循环次数步长
const loopDelayStep = ref<number>(100) // 循环延迟步长

// 文件浏览器相关变量
const fileBrowserVisible = ref<boolean>(false) // 文件浏览器对话框可见性
const fileTree = ref<any[]>([]) // 文件树数据
const breadcrumb = ref<any[]>([{ name: t('other.fileBrowser.rootDirectory'), path: '' }]) // 面包屑导航
const fileTreeProps = {
  children: 'children',
  label: 'name'
} // 文件树属性配置
const currentPath = ref<string>('') // 当前路径

// 方法
const loadDevices = async () => {
  try {
    console.log('开始加载网卡列表...')
    const result = await ApiService.getDevices()
    if (result.error) {
      ElMessage.error(result.error)
      return
    }
    console.log('网卡列表数据:', result.data)
    devices.value = result.data
  } catch (error) {
    console.error('Error loading devices:', error)
  }
}

// 文件操作方法
const addFile = async () => {
  try {
    if (isServer) {
      // 服务器版本：打开文件浏览器对话框（模拟 OpenMultipleFilesDialog）
      selectedFilesList.value = []
      currentOperation.value = 'file'
      dialogTitle.value = t('other.fileBrowser.selectFile')
      await loadFiles()
      fileBrowserVisible.value = true
    } else {
      // 桌面版本：打开文件选择对话框
      const filePaths = await ApiService.openFileDialog()
      
      if (filePaths && filePaths.length > 0) {
        // 添加到文件列表
        const newFiles = filePaths.map((path: string) => ({
          path,
          isFolder: false
        }))
        selectedFiles.value.push(...newFiles)
        
        ElMessage.success(t('message.fileAdded', { count: filePaths.length }))
      }
    }
  } catch (error) {
    console.error('添加文件失败:', error)
    ElMessage.error(t('error.addFile'))
  }
}

const addFolder = async () => {
  try {
    if (isServer) {
      // 服务器版本：打开文件浏览器对话框（模拟 OpenDirectoryDialog）
      selectedFilesList.value = []
      currentOperation.value = 'folder'
      dialogTitle.value = t('other.fileBrowser.selectFolder')
      await loadFiles()
      fileBrowserVisible.value = true
    } else {
      // 桌面版本：打开文件夹选择对话框
      const folderPath = await ApiService.openFolderDialog()
      
      if (folderPath) {
        // 添加到文件列表
        selectedFiles.value.push({ path: folderPath, isFolder: true })
        
        ElMessage.success(t('message.folderAdded', { path: folderPath }))
      }
    }
  } catch (error) {
    console.error('添加文件夹失败:', error)
    ElMessage.error(t('error.addFolder'))
  }
}

const clearFiles = async () => {
  // 清空选中的文件
  selectedFiles.value = []
  
  ElMessage.success(t('message.filesCleared'))
}

const removeFile = async (index: number) => {
  // 创建新的文件列表，移除指定索引的文件
  const newFiles = [...selectedFiles.value]
  newFiles.splice(index, 1)
  
  // 更新文件列表
  selectedFiles.value = newFiles
  
  ElMessage.success(t('message.fileDeleted'))
}

const handleThemeChange = (value: boolean) => {
  // 处理主题切换
  isDarkMode.value = value
  // 保存到本地存储
  localStorage.setItem('theme', value ? 'dark' : 'light')
  // 直接操作 document.documentElement 的 classList
  if (value) {
    console.log('切换到深色模式')
    document.documentElement.classList.add('dark')
    // 确保没有 light 类
    document.documentElement.classList.remove('light')
  } else {
    console.log('切换到浅色模式')
    document.documentElement.classList.remove('dark')
    // 添加 light 类
    document.documentElement.classList.add('light')
  }
  // 打印当前的 classList
  console.log('当前 document.documentElement.classList:', document.documentElement.classList)
}

const handleLanguageChange = async (value: string) => {
  // 处理语言切换
  setLanguage(value as 'zh' | 'en')
  
  // 调用后端API更新语言设置
  try {
    await ApiService.setLanguage(value)
  } catch (error) {
    console.error('Error updating language:', error)
  }
  
  // 刷新页面以应用新语言
  window.location.reload()
}

const startSending = async () => {
  try {
    // 清空发送数据包信息
    stats.value = {
      packet_count: 0,
      failed_count: 0,
      total_bytes: 0,
      duration: '',
      pps: '',
      mbps: '',
      is_completed: false,
      current_file: '',
      current_file_index: 0,
      total_files: 0,
      file_progress: 0,
      current_file_packets_sent: 0,
      current_file_total_packets: 0,
      packet_progress: 0
    }

    // 验证网卡选择
    if (!selectedDevice.value) {
      ElMessage.error(t('message.noDeviceSelected'))
      return
    }

    // 验证文件列表
    if (selectedFiles.value.length === 0) {
      ElMessage.error(t('message.noFilesSelected'))
      return
    }
    
    // 构建控制参数对象，只包含当前选择的模式相关的参数
    const options = {
      mode: speedControlMode.value,
      loop_count: enableLoop.value ? config.value.sender.loop_count : 1,
      loop_delay: enableLoop.value ? config.value.sender.loop_delay : 0,
      truncate_mtu: config.value.sender.truncate_mtu 
    }
    
    // 根据选择的模式添加相应的参数
    switch (speedControlMode.value) {
      case 'multiplier':
        options.speed = config.value.sender.speed
        break
      case 'pps':
        options.pps = config.value.sender.pps
        break
      case 'mbps':
        options.mbps = config.value.sender.mbps
        break
    }
    
    console.log('发送控制参数:', options)
    
    // 准备文件路径列表
    const filePaths = selectedFiles.value.map(item => item.path)
    
    // 调用 API 服务发送数据包
    const result = await ApiService.startSending(selectedDevice.value, filePaths, options)
    
    // 检查是否有错误
    if (result && result.error) {
      console.error('启动发送失败:', result.error)
      sendingStatus.value = t('status.failed') + ': ' + result.error
      ElMessage.error(t('message.sendFailed', { error: result.error }))
      return
    }
    
    // 没有错误，处理成功情况
    isSending.value = true
    sendingStatus.value = t('status.sending')
    startStatsUpdate()
  } catch (error) {
    console.error('Error starting sending:', error)
    sendingStatus.value = t('status.failed')
  }
}

const stopSending = async () => {
  try {
    await ApiService.stopSending()
    isSending.value = false
    sendingStatus.value = t('message.sendStopped')
    updateStats()
  } catch (error) {
    console.error('Error stopping sending:', error)
  }
}

const updateStats = async () => {
  try {
    const statsResult = await ApiService.getStats()
    console.log('GetStats stats:', statsResult)
    if (statsResult.error) {
      console.error('Failed to get stats:', statsResult.error)
      return
    }
    
    // 更新全局stats变量
    stats.value = statsResult
    
    // 更新状态
    if (isSending.value && stats.value.is_completed) {
      sendingStatus.value = t('status.completed')
      isSending.value = false
    }
  } catch (error) {
    console.error('Error updating stats:', error)
  }
}

let statsInterval: number | undefined

const startStatsUpdate = () => {
  // 清除之前的定时器
  if (statsInterval) {
    clearInterval(statsInterval)
  }
  // 每秒更新一次统计信息
  statsInterval = window.setInterval(updateStats, 1000)
}

// 生命周期
onMounted(async () => {
  // 从本地存储读取主题设置
  const savedTheme = localStorage.getItem('theme')
  if (savedTheme) {
    isDarkMode.value = savedTheme === 'dark'
  } else {
    // 检测系统主题
    const prefersDark = window.matchMedia('(prefers-color-scheme: dark)').matches
    isDarkMode.value = prefersDark
  }
  
  // 从本地存储读取语言设置
  const savedLang = localStorage.getItem('language')
  if (savedLang && (savedLang === 'zh' || savedLang === 'en')) {
    selectedLanguage.value = savedLang
  } else {
    // 默认使用中文
    selectedLanguage.value = 'zh'
  }
  
  // 设置默认主题
  if (isDarkMode.value) {
    document.documentElement.classList.add('dark')
    document.documentElement.classList.remove('light')
  } else {
    document.documentElement.classList.remove('dark')
    document.documentElement.classList.add('light')
  }
  // 打印当前的 classList
  console.log('初始化时 document.documentElement.classList:', document.documentElement.classList)
  
  // 初始化 API 服务
  await initializeApiService()
  
  // 从后端获取配置
  try {
    const configData = await ApiService.getConfig()
    if (configData && configData.app) {
      // 使用后端配置覆盖默认值
      if (configData.app.title) {
        config.value.app.title = configData.app.title
        // 设置页面标题
        document.title = typeof configData.app.title === 'object' ? configData.app.title[selectedLanguage.value] : configData.app.title
      } else {
        // 使用翻译后的标题
        document.title = t('title.app')
      }
      if (configData.app.width) {
        config.value.app.width = configData.app.width
      }
      if (configData.app.height) {
        config.value.app.height = configData.app.height
      }
      if (configData.app.log_level) {
        config.value.app.log_level = configData.app.log_level
      }
      console.log('从后端获取配置成功:', configData)
    } else {
      // 使用翻译后的标题
      document.title = t('title.app')
    }
  } catch (error) {
    console.error('获取配置失败:', error)
    // 继续使用默认配置
    // 使用翻译后的标题
    document.title = t('title.app')
  }
  
  await loadDevices()
})

// 清理定时器
watch(isSending, (newValue) => {
  if (!newValue && statsInterval) {
    clearInterval(statsInterval)
    statsInterval = undefined
  }
})

// 获取发送进度
const getSendProgress = () => {
  // 多个文件时，如果文件进度已完成但最后一个文件的数据包进度未完成，则基于最后一个文件的数据包进度计算
  if (stats.value.total_files && stats.value.total_files > 1) {
    const fileProgress = stats.value.file_progress || 0
    const packetProgress = stats.value.packet_progress || 0
    
    // 如果文件进度为100%但数据包进度未达到100%，则显示99%
    if (fileProgress === 100 && packetProgress < 100) {
      return 99
    }
    return Math.round(fileProgress)
  } else {
    return Math.round(stats.value.packet_progress || 0)
  }
}

// 文件浏览器相关方法
const loadFiles = async (path: string = '') => {
  try {
    const result = await ApiService.listFiles(path)
    if (result.error) {
      ElMessage.error(result.error)
      return
    }
    
    // 根据当前操作类型过滤文件
    let filteredFiles = result.data
    if (filteredFiles == null) {
      // 提示没有子目录或文件
      ElMessage.info(t('message.noFilesOrSubdirectories'))
      return
    }

    if (currentOperation.value === 'folder') {
      // 只显示文件夹
      filteredFiles = result.data.filter((file: any) => file.isFolder)
    }
    // 添加文件时显示所有文件和文件夹
    
    // 构建文件树
    const buildFileTree = (files: any[]) => {
      return files.map(file => {
        return {
          ...file,
          children: file.isFolder ? [] : null,
          disabled: currentOperation.value === 'file' && file.isFolder // 当添加文件时，禁用文件夹的复选框
        }
      })
    }
    
    // 如果是根目录，直接设置文件树
    if (path === '') {
      fileTree.value = buildFileTree(filteredFiles)
    } else {
      // 否则，更新对应节点的子节点
      const updateTree = (tree: any[], targetPath: string, children: any[]) => {
        for (let i = 0; i < tree.length; i++) {
          if (tree[i].path === targetPath) {
            tree[i].children = children
            return true
          }
          if (tree[i].children && tree[i].children.length > 0) {
            if (updateTree(tree[i].children, targetPath, children)) {
              return true
            }
          }
        }
        return false
      }
      updateTree(fileTree.value, path, buildFileTree(filteredFiles))
    }
    
    currentPath.value = path
    
    // 更新面包屑
    updateBreadcrumb(path)
  } catch (error) {
    console.error('加载文件失败:', error)
    ElMessage.error(t('error.loadFiles'))
  }
}

const updateBreadcrumb = (path: string) => {
  const parts = path.split('/').filter(part => part)
  const breadcrumbItems = [{ name: t('other.fileBrowser.rootDirectory'), path: '' }]
  
  let currentPath = ''
  parts.forEach(part => {
    currentPath = currentPath ? `${currentPath}/${part}` : part
    breadcrumbItems.push({ name: part, path: currentPath })
  })
  
  breadcrumb.value = breadcrumbItems
}

const navigateTo = async (path: string) => {
  await loadFiles(path)
}

// 选中的文件和文件夹列表
const selectedFilesList = ref<any[]>([])

// 当前操作类型：file 或 folder
const currentOperation = ref<string>('')
// 弹窗标题
const dialogTitle = ref<string>('')

const handleFileClick = (data: any, node: any) => {
  if (data.isFolder) {
    // 点击文件夹时，加载子目录内容
    if (node.isExpanded) {
      // 已展开，不需要加载
    } else {
      // 未展开，加载子目录内容
      loadFiles(data.path)
    }
  }
}

// 选择文件夹
const selectFolder = (data: any) => {
  // 检查是否已经存在
  const exists = selectedFiles.value.some(item => item.path === data.path)
  if (!exists) {
    // 添加到文件列表
    selectedFiles.value.push({
      path: data.path,
      isFolder: data.isFolder
    })
    ElMessage.success(t('message.folderAddedSuccess'))
    fileBrowserVisible.value = false
  }
}

const handleCheckChange = (data: any, checked: boolean, indeterminate: boolean) => {
  // 只有当项目符合当前操作类型时，才处理选择
  const isFileOperation = currentOperation.value === 'file' && !data.isFolder
  const isFolderOperation = currentOperation.value === 'folder' && data.isFolder
  
  if (!isFileOperation && !isFolderOperation) {
    return
  }
  
  // 只有当项目被明确勾选（不是因为子项目被勾选而自动勾选）时，才添加到选中列表
  if (checked && !indeterminate) {
    // 检查是否已经存在
    const exists = selectedFilesList.value.some(item => item.path === data.path)
    if (!exists) {
      // 添加到选中列表，支持多选
      selectedFilesList.value.push(data)
    }
  } else if (!checked) {
    // 从选中列表中移除
    selectedFilesList.value = selectedFilesList.value.filter(item => item.path !== data.path)
  }
  // 忽略 indeterminate 状态的父目录，不添加到选中列表
}

const selectFile = () => {
  if (selectedFilesList.value.length > 0) {
    // 添加到文件列表
    const newFiles = selectedFilesList.value.map(item => ({
      path: item.path,
      isFolder: item.isFolder
    }))
    selectedFiles.value.push(...newFiles)
    
    ElMessage.success(t('message.itemsAdded', { count: selectedFilesList.value.length }))
    fileBrowserVisible.value = false
  } else {
    ElMessage.warning(t('message.selectAtLeastOne'))
  }
}

const formatFileSize = (size: number) => {
  if (size === 0) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  const k = 1024
  const i = Math.floor(Math.log(size) / Math.log(k))
  return parseFloat((size / Math.pow(k, i)).toFixed(2)) + ' ' + units[i]
}

</script>

<style scoped>
* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

html, body {
  height: 100%;
  overflow: hidden;
  margin: 0;
  padding: 0;
}

#app {
  height: 100%;
  overflow: hidden;
  position: relative;
}

.app-container {
  width: 100%;
  height: 100vh;
  background: var(--el-bg-color);
  color: var(--el-text-color-primary);
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

.container {
  background: var(--el-bg-color);
  color: var(--el-text-color-primary);
  flex: 1;
  transition: all 0.3s ease;
  overflow-y: auto;
  overflow-x: hidden !important;
  box-sizing: border-box;
  margin: 10px 10px;
  border-radius: 8px;
}

.section {
  overflow-x: hidden !important;
}

.section:hover {
  overflow-x: hidden !important;
}

.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 8px 20px;
  border-bottom: 1px solid var(--el-border-color);
  background: var(--el-bg-color-overlay);
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
  height: 70px;
  box-sizing: border-box;
  overflow: hidden;
  border-radius: 8px;
  margin: 10px;
}

.header-left {
  flex: 0 0 auto;
}

.header-center {
  flex: 1;
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 10px;
  padding: 0 20px;
}

.header-right {
  flex: 0 0 auto;
  display: flex;
  align-items: center;
  gap: 15px;
}

.control-buttons {
  display: flex;
  gap: 5px;
}

.header h2 {
  color: var(--el-color-primary);
  margin: 0;
  font-size: 20px;
  font-weight: bold;
  display: flex;
  align-items: center;
  gap: 8px;
}

.header p {
  color: var(--el-text-color-secondary);
  font-size: 13px;
  margin: 0;
}

.status-bar {
  border-top: 1px solid var(--el-border-color);
  background: var(--el-bg-color);
  height: 36px;
  display: flex;
  align-items: center;
  padding: 0 15px;
  margin: 10px 10px 10px 10px;
  border-radius: 8px;
}

.section {
  margin-top: 5px;
  margin-bottom: 20px;
  padding: 15px;
  border-radius: 8px;
  background: var(--el-bg-color-overlay);
  border: 1px solid var(--el-border-color);
  transition: all 0.3s ease;
}

h2 {
  text-align: center;
  color: var(--el-color-primary);
  margin-bottom: 11px;
}

h3 {
  color: var(--el-color-primary);
  margin-bottom: 10px;
  font-size: 16px;
}

.config-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 12px;
}

.config-item {
  display: flex;
  align-items: center;
}

.config-row {
  display: flex;
  align-items: center;
}

.config-row label {
  flex: 0 0 20px;
  margin-bottom: 0;
}

.config-row input {
  flex: 1;
  margin-bottom: 0;
}

.config-row .unit {
  flex: 0 0 40px;
  margin-top: 0;
  text-align: left;
}

/* 文件夹选择图标样式 */
.folder-select-icon {
  margin-left: 12px;
  margin-right: 8px;
  cursor: pointer;
  color: var(--el-text-color-secondary);
  font-size: 16px;
  transition: color 0.2s ease;
}

.folder-select-icon:hover {
  color: var(--el-text-color-primary);
}

.config-label {
  width: 100px;
  font-size: 14px;
  color: var(--el-text-color-primary);
}

.indent-label {
  margin-left: 40px;
}

.speed-unit {
  margin-left: 8px;
  font-size: 14px;
  color: var(--el-text-color-primary);
}

.config-item.full-width {
  grid-column: 1 / -1;
}

.radio-group {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  margin-top: 6px;
}

.radio-item {
  margin-right: 20px;
}

.checkbox-option {
  display: flex;
  align-items: center;
  gap: 5px;
  cursor: pointer;
  margin-top: 8px;
}

.unit {
  margin-top: 8px;
  color: var(--el-color-primary);
  font-size: 14px;
}

.network-section {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.network-row {
  display: flex;
  align-items: flex-start;
  gap: 15px;
  width: 100%;
}

.network-label {
  width: 80px;
  font-size: 14px;
  color: var(--el-text-color-primary);
  font-weight: bold;
  margin-top: 5px;
  white-space: nowrap;
}

.file-container {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 5px;
  min-width: 0;
}

.network-select-container {
  flex: 1;
  display: flex;
  gap: 5px;
}

.network-select-container select {
  flex: 1;
}

.network-button {
  padding: 8px;
  border: 1px solid var(--el-border-color);
  border-radius: 4px;
  background-color: var(--el-fill-color);
  color: var(--el-text-color-primary);
  font-size: 14px;
  cursor: pointer;
  transition: all 0.3s ease;
}

.network-button:hover {
  background-color: var(--el-fill-color-light);
  border-color: var(--el-color-primary);
}

.file-section {
  width: 100%;
  display: flex;
  flex-direction: column;
  gap: 0;
}

.file-name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.file-item-content {
  display: flex;
  align-items: center;
  width: 100%;
}

.file-icon {
  margin-right: 8px;
}

.file-actions {
  display: flex;
  align-items: center;
  background-color: transparent;
  border: none;
  gap: 10px;
  margin-bottom: 10px;
}

.file-table {
  width: 100%;
  min-height: 100px;
  border: 1px solid var(--el-border-color);
  border-radius: 4px;
}

label {
  margin-bottom: 5px;
  font-size: 14px;
  color: var(--el-text-color-primary);
}

input {
  padding: 8px;
  border: 1px solid var(--el-border-color);
  border-radius: 4px;
  background-color: var(--el-fill-color);
  color: var(--el-text-color-primary);
  font-size: 14px;
  transition: all 0.3s ease;
}

input:focus {
  outline: none;
  border-color: var(--el-color-primary);
  box-shadow: 0 0 0 2px rgba(59, 130, 246, 0.2);
}

select {
  width: 100%;
  padding: 8px;
  border: 1px solid var(--el-border-color);
  border-radius: 4px;
  background-color: var(--el-fill-color);
  color: var(--el-text-color-primary);
  font-size: 14px;
  transition: all 0.3s ease;
}

select:focus {
  outline: none;
  border-color: var(--el-color-primary);
  box-shadow: 0 0 0 2px rgba(59, 130, 246, 0.2);
}

.button-group {
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
  margin-top: 5px;
}

button {
  padding: 10px 20px;
  border: 1px solid var(--el-border-color);
  border-radius: 4px;
  font-size: 14px;
  font-weight: bold;
  cursor: pointer;
  transition: all 0.3s ease;
  background-color: var(--el-fill-color);
  color: var(--el-text-color-primary);
}

button:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

button:first-child {
  background-color: var(--el-color-success);
  color: white;
  border-color: var(--el-color-success);
}

button:first-child:hover:not(:disabled) {
  background-color: var(--el-color-success-light-3);
  border-color: var(--el-color-success-light-3);
}

button:nth-child(2) {
  background-color: var(--el-color-danger);
  color: white;
  border-color: var(--el-color-danger);
}

button:nth-child(2):hover:not(:disabled) {
  background-color: var(--el-color-danger-light-3);
  border-color: var(--el-color-danger-light-3);
}

button:nth-child(3) {
  background-color: var(--el-color-primary);
  color: white;
  border-color: var(--el-color-primary);
}

button:nth-child(3):hover:not(:disabled) {
  background-color: var(--el-color-primary-light-3);
  border-color: var(--el-color-primary-light-3);
}

.stats-info {
  display: flex;
  flex-direction: column;
  gap: 15px;
}

.stats-row {
  display: flex;
  align-items: center;
  gap: 10px;
}

.stats-label {
  width: 100px;
  font-size: 14px;
  color: var(--el-text-color-primary);
  font-weight: bold;
}

.stats-value {
  flex: 1;
  font-size: 14px;
  color: var(--el-text-color-primary);
}

.progress-text {
  font-size: 14px;
  color: var(--el-text-color-primary);
  min-width: 80px;
  text-align: left;
}

.custom-progress {
  flex: 1;
  margin-left: 10px;
  margin-right: 12px;
  height: 6px;
  border-radius: 100px;
  background-color: var(--el-border-color-lighter);
  overflow: hidden;
  position: relative;
}

.custom-progress-bar {
  height: 100%;
  border-radius: 100px;
  background: linear-gradient(90deg, var(--el-color-primary) 0%, var(--el-color-primary-light-3) 100%);
  transition: width 0.3s ease;
}

.status-item {
  margin-right: 15px;
  display: flex;
  align-items: center;
}

.status-item.right {
  margin-left: auto;
  display: flex;
  align-items: center;
  text-align: right;
  justify-content: flex-end;
}

.status-label {
  font-size: 13px;
  color: var(--el-text-color-regular);
  margin-right: 5px;
}

.status-value {
  font-size: 13px;
  font-weight: 500;
  color: var(--el-color-primary);
  font-weight: bold;
}

.status-value.failed-count {
  color: var(--el-color-danger);
}

.status-tag {
  margin-left: 5px;
}

.sending-files-list {
  flex: 1;
  margin-left: 10px;
  max-height: 150px;
  overflow-y: auto;
}

.sending-file-item {
  font-size: 14px;
  color: var(--el-text-color-regular);
  margin-bottom: 4px;
  padding: 2px 0;
  border-bottom: 1px solid var(--el-border-color-lighter);
  word-break: break-all;
}

/* 高级滚动条 */
.file-list::-webkit-scrollbar {
  width: 10px;
  height: 10px;
}

.file-list::-webkit-scrollbar-track {
  background: var(--el-fill-color);
  border-radius: 5px;
}

/* 文件浏览器样式 */
.file-browser {
  display: flex;
  flex-direction: column;
  height: 100%;
}

.file-browser-header {
  padding: 10px 0;
  border-bottom: 1px solid var(--el-border-color);
  margin-bottom: 10px;
}

.file-browser-content {
  flex: 1;
  max-height: 500px;
  overflow-y: auto;
  overflow-x: hidden;
}

.file-browser-footer {
  padding: 10px 0;
  border-top: 1px solid var(--el-border-color);
  margin-top: 10px;
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}

/* 文件项样式 */
.file-item {
  display: flex;
  align-items: center;
  padding: 8px 0;
  font-size: 14px;
}

.file-item .el-icon {
  margin-right: 8px;
  font-size: 16px;
}

.file-item span:not(.file-name) {
  flex-shrink: 0;
}

.file-size {
  margin-left: 10px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
  white-space: nowrap;
}

.file-name {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  margin-right: 10px;
}

/* 解决图标重叠问题 */
.el-tree-node__content {
  display: flex;
  align-items: center;
  width: 100%;
  overflow: hidden;
}

.el-tree-node__content > * {
  flex-shrink: 0;
}

.el-tree-node__content .file-item {
  flex: 1;
  display: flex;
  align-items: center;
  overflow: hidden;
}

.el-tree-node__content .file-item .file-name {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  margin-right: 10px;
  min-width: 0;
}
</style>