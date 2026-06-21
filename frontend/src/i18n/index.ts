// 语言包管理工具

// 定义语言类型
type Language = 'zh' | 'en';

// 定义语言包接口
export interface LanguagePack {
  // 通用提示
  common: {
    success: string;
    error: string;
    warning: string;
    info: string;
  };
  // 页面标题
  title: {
    app: string;
    fileList: string;
    sendConfig: string;
    stats: string;
  };
  // 按钮文本
  button: {
    send: string;
    stop: string;
    addFile: string;
    addFolder: string;
    clearFiles: string;
    delete: string;
  };
  // 提示信息
  message: {
    fileAdded: string;
    folderAdded: string;
    filesCleared: string;
    fileDeleted: string;
    noDeviceSelected: string;
    noFilesSelected: string;
    sendStarted: string;
    sendStopped: string;
    sendFailed: string;
  };
  // 标签文本
  label: {
    selectDevice: string;
    speedControlMode: string;
    multiplier: string;
    pps: string;
    mbps: string;
    truncateMTU: string;
    enableLoop: string;
    loopCount: string;
    loopDelay: string;
    darkMode: string;
    lightMode: string;
  };
  // 状态文本
  status: {
    idle: string;
    sending: string;
    completed: string;
    failed: string;
  };
  // 错误信息
  error: {
    loadDevices: string;
    addFile: string;
    addFolder: string;
    startSending: string;
    stopSending: string;
    getStats: string;
  };
  // 表格列标题
  table: {
    index: string;
    filePath: string;
    operation: string;
  };
  // 速度控制模式
  speedMode: {
    topspeed: string;
    multiplier: string;
    pps: string;
    mbps: string;
  };
  // 统计信息标签
  stats: {
    currentFile: string;
    packetsSent: string;
    status: string;
    fileProgress: string;
    packetProgress: string;
    duration: string;
    rate: string;
    failed: string;
    loopProgress: string;
    progress: string;
  };
  // 其他文本
  other: {
    emptyFileList: string;
    infiniteLoop: string;
    fileBrowser: {
      selectFile: string;
      selectFolder: string;
      rootDirectory: string;
    };
    unit: {
      x: string;
      pps: string;
      mbps: string;
      ms: string;
    };
  };
}

// 导入语言包
import { zh } from './locales/zh';
import { en } from './locales/en';

// 语言包集合
const languagePacks = {
  zh,
  en,
};

// 当前语言
let currentLanguage: Language = 'zh';

// 初始化语言
const initLanguage = () => {
  const savedLang = localStorage.getItem('language') as Language;
  if (savedLang && languagePacks[savedLang]) {
    currentLanguage = savedLang;
  }
};

// 切换语言
const setLanguage = (lang: Language) => {
  if (languagePacks[lang]) {
    currentLanguage = lang;
    localStorage.setItem('language', lang);
  }
};

// 获取当前语言包
const getLanguagePack = (): LanguagePack => {
  return languagePacks[currentLanguage];
};

// 获取翻译文本
const t = (key: string, params?: Record<string, string | number>): string => {
  const keys = key.split('.');
  let value: any = getLanguagePack();
  
  for (const k of keys) {
    if (value && typeof value === 'object' && k in value) {
      value = value[k];
    } else {
      return key; // 如果找不到键，返回原始键
    }
  }
  
  if (typeof value === 'string' && params) {
    return Object.entries(params).reduce((result, [param, value]) => {
      return result.replace(new RegExp(`\\{${param}\\}`, 'g'), String(value));
    }, value);
  }
  
  return typeof value === 'string' ? value : key;
};

// 导出
initLanguage();
export {
  Language,
  LanguagePack,
  setLanguage,
  getLanguagePack,
  t,
  currentLanguage,
};