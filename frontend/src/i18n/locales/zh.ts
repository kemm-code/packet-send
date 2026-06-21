// 中文语言包
import type { LanguagePack } from './index';

export const zh: LanguagePack = {
  common: {
    success: '成功',
    error: '错误',
    warning: '警告',
    info: '信息',
  },
  title: {
    app: '网络数据包播放器',
    fileList: '数据包文件列表',
    sendConfig: '发送配置',
    stats: '发送数据包统计',
  },
  button: {
    send: '发送',
    stop: '停止',
    addFile: '添加文件',
    addFolder: '添加文件夹',
    clearFiles: '清空列表',
    delete: '删除',
  },
  message: {
    fileAdded: '成功添加 {count} 个文件',
    folderAdded: '成功添加文件夹: {path}',
    filesCleared: '已清空文件列表',
    fileDeleted: '已删除文件',
    noDeviceSelected: '请选择发送网卡',
    noFilesSelected: '请添加数据包文件或文件夹',
    sendStarted: '开始发送数据包',
    sendStopped: '已停止发送',
    sendFailed: '启动发送失败: {error}',
    noFilesOrSubdirectories: '当前目录下没有文件或子目录',
    itemsAdded: '成功添加 {count} 个项目',
    selectAtLeastOne: '请选择至少一个文件或文件夹',
    folderAddedSuccess: '成功添加文件夹',
  },
  label: {
    selectDevice: '请选择发送网卡',
    speedControlMode: '速度控制模式',
    multiplier: '倍速值：',
    pps: '数据包/秒：',
    mbps: '带宽速率：',
    truncateMTU: '数据包超过MTU截断发送',
    enableLoop: '开启循环',
    loopCount: '循环次数：',
    loopDelay: '循环延迟：',
    darkMode: '深色',
    lightMode: '浅色',
  },
  status: {
    idle: '-',
    sending: '发送中',
    completed: '已完成',
    failed: '失败',
  },
  error: {
    loadDevices: '加载网卡列表失败',
    addFile: '添加文件失败',
    addFolder: '添加文件夹失败',
    startSending: '启动发送失败',
    stopSending: '停止发送失败',
    getStats: '获取统计信息失败',
    loadFiles: '加载文件失败',
  },
  // 表格列标题
  table: {
    index: '序号',
    filePath: '文件路径',
    operation: '操作',
  },
  // 速度控制模式
  speedMode: {
    topspeed: '最大速度',
    multiplier: '倍速回放',
    pps: '数据包/秒(pps)',
    mbps: '带宽速率(bps)',
  },
  // 统计信息标签
  stats: {
    currentFile: '当前文件:',
    packetsSent: '已发送数据包:',
    status: '状态:',
    fileProgress: '文件进度:',
    packetProgress: '数据包进度:',
    duration: '持续时间:',
    rate: '速率:',
    failed: '发送失败:',
    loopProgress: '第{loop}次发送进度:',
    progress: '发送进度:',
  },
  other: {
    emptyFileList: '请添加数据包文件或文件夹',
    infiniteLoop: '次(0表示无限循环)',
    fileBrowser: {
      selectFile: '请选择一个或多个文件',
      selectFolder: '请选择一个文件夹',
      rootDirectory: '根目录',
    },
    unit: {
      x: 'x',
      pps: 'pps',
      mbps: 'Mbps',
      ms: 'ms',
    },
  },
};