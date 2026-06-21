// 英文语言包
import type { LanguagePack } from './index';

export const en: LanguagePack = {
  common: {
    success: 'Success',
    error: 'Error',
    warning: 'Warning',
    info: 'Info',
  },
  title: {
    app: 'Network Packet Player',
    fileList: 'Packet File List',
    sendConfig: 'Send Configuration',
    stats: 'Packet Sending Statistics',
  },
  button: {
    send: 'Send',
    stop: 'Stop',
    addFile: 'Add Files',
    addFolder: 'Add Folder',
    clearFiles: 'Clear List',
    delete: 'Delete',
  },
  message: {
    fileAdded: 'Successfully added {count} files',
    folderAdded: 'Successfully added folder: {path}',
    filesCleared: 'File list cleared',
    fileDeleted: 'File deleted',
    noDeviceSelected: 'Please select a network device',
    noFilesSelected: 'Please add packet files or folders',
    sendStarted: 'Started sending packets',
    sendStopped: 'Sending stopped',
    sendFailed: 'Failed to start sending: {error}',
    noFilesOrSubdirectories: 'No files or subdirectories in current directory',
    itemsAdded: 'Successfully added {count} items',
    selectAtLeastOne: 'Please select at least one file or folder',
    folderAddedSuccess: 'Successfully added folder',
  },
  label: {
    selectDevice: 'Please select a network device',
    speedControlMode: 'Speed Control Mode',
    multiplier: 'Multiplier: ',
    pps: 'Packets per second: ',
    mbps: 'Bandwidth rate: ',
    truncateMTU: 'Truncate packets exceeding MTU',
    enableLoop: 'Enable loop',
    loopCount: 'Loop count: ',
    loopDelay: 'Loop delay: ',
    darkMode: 'Dark',
    lightMode: 'Light',
  },
  status: {
    idle: '-',
    sending: 'Sending',
    completed: 'Completed',
    failed: 'Failed',
  },
  error: {
    loadDevices: 'Failed to load network devices',
    addFile: 'Failed to add files',
    addFolder: 'Failed to add folder',
    startSending: 'Failed to start sending',
    stopSending: 'Failed to stop sending',
    getStats: 'Failed to get statistics',
    loadFiles: 'Failed to load files',
  },
  // 表格列标题
  table: {
    index: 'No.',
    filePath: 'File Path',
    operation: 'Operation',
  },
  // 速度控制模式
  speedMode: {
    topspeed: 'Max Speed',
    multiplier: 'Multiplier',
    pps: 'Packets/sec (pps)',
    mbps: 'Bandwidth (bps)',
  },
  // 统计信息标签
  stats: {
    currentFile: 'Current File:',
    packetsSent: 'Packets Sent:',
    status: 'Status:',
    fileProgress: 'File Progress:',
    packetProgress: 'Packet Progress:',
    duration: 'Duration:',
    rate: 'Rate:',
    failed: 'Failed:',
    loopProgress: 'Loop {loop} Progress:',
    progress: 'Send Progress:',
  },
  other: {
    emptyFileList: 'Please add packet files or folders',
    infiniteLoop: 'times (0 for infinite loop)',
    fileBrowser: {
      selectFile: 'Please select one or more files',
      selectFolder: 'Please select a folder',
      rootDirectory: 'Root Directory',
    },
    unit: {
      x: 'x',
      pps: 'pps',
      mbps: 'Mbps',
      ms: 'ms',
    },
  },
};