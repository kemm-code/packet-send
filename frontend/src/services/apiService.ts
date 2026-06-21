// 引入环境判断工具
/// <reference path="../types/wails.d.ts" />
import { isDesktopEnvironment } from '@/utils/environment';
import { HttpService } from './httpService';

// 判断是否为服务器版本
export const isServer = !isDesktopEnvironment();

// 引入 Wails 绑定
import {
    GetDevices,
    GetStats,
    StartSending,
    StopSending,
    OpenMultipleFiles,
    OpenDirectory,
    GetConfig,
    GetLanguage,
    SetLanguage,
} from '../../wailsjs/go/server/App';

// 初始化 HttpService
const httpService = new HttpService();

/**
 * 初始化 API 服务
 */
export async function initializeApiService() {
    await httpService.initialize();
}

/**
 * API 服务类，统一处理桌面环境和浏览器环境的 API 调用
 */
export class ApiService {
    /**
     * 获取网络接口列表
     * @returns Promise<any[]> - 接口列表
     */
    static async getDevices() {
        if (isDesktopEnvironment() && GetDevices) {
            return await GetDevices();
        } else {
            return await httpService.getDevices();
        }
    }

    /**
     * 发送数据包
     * @param interfaceName - 网络接口名称
     * @param files - 文件列表
     * @param options - 发送选项
     * @returns Promise<any> - 发送结果
     */
    static async startSending(interfaceName: string, files: string[], options: any) {
        if (isDesktopEnvironment() && StartSending) {
            return await StartSending(interfaceName, files, options);
        } else {
            return await httpService.startSending(interfaceName, files, options);
        }
    }

    /**
     * 获取发送进度
     * @returns Promise<any> - 进度信息
     */
    static async getStats() {
        if (isDesktopEnvironment() && GetStats) {
            return await GetStats();
        } else {
            return await httpService.getStats();
        }
    }

    /**
     * 停止发送
     * @returns Promise<any> - 停止结果
     */
    static async stopSending() {
        if (isDesktopEnvironment() && StopSending) {
            return await StopSending();
        } else {
            return await httpService.stopSending();
        }
    }

    /**
     * 打开文件对话框
     * @returns Promise<string[]> - 选择的文件路径列表
     */
    static async openFileDialog() {
        if (isDesktopEnvironment() && OpenMultipleFiles) {
            return await OpenMultipleFiles();
        } else {
            // 浏览器环境下使用文件选择器
            return new Promise<string[]>((resolve) => {
                const input = document.createElement('input');
                input.type = 'file';
                input.multiple = true;
                input.accept = '.pcap,.cap';
                input.onchange = (e) => {
                    const files = (e.target as HTMLInputElement).files;
                    const paths: string[] = [];
                    if (files) {
                        // 浏览器环境下返回虚拟路径，后端需要处理文件上传
                        for (let i = 0; i < files.length; i++) {
                            paths.push(files[i].name);
                        }
                    }
                    resolve(paths);
                };
                input.click();
            });
        }
    }

    /**
     * 打开文件夹对话框
     * @returns Promise<string> - 选择的文件夹路径
     */
    static async openFolderDialog() {
        if (isDesktopEnvironment() && OpenDirectory) {
            return await OpenDirectory();
        } else {
            // 浏览器环境下使用文件夹选择器
            return new Promise<string>((resolve) => {
                const input = document.createElement('input');
                input.type = 'file';
                input.webkitdirectory = true;
                input.onchange = (e) => {
                    const files = (e.target as HTMLInputElement).files;
                    let folderPath = '';
                    if (files && files.length > 0) {
                        // 浏览器环境下返回第一个文件的路径作为文件夹路径
                        const firstFile = files[0];
                        folderPath = firstFile.webkitRelativePath.split('/')[0] || '';
                    }
                    resolve(folderPath);
                };
                input.click();
            });
        }
    }

    /**
     * 列出文件和文件夹
     * @param path - 路径
     * @returns Promise<any> - 文件列表
     */
    static async listFiles(path: string = '') {
        return await httpService.listFiles(path);
    }

    /**
     * 获取配置
     * @returns Promise<any> - 配置信息
     */
    static async getConfig() {
        if (isDesktopEnvironment() && GetConfig) {
            return await GetConfig();
        } else {
            return await httpService.getConfig();
        }
    }

    /**
     * 获取当前语言设置
     * @returns Promise<any> - 语言设置
     */
    static async getLanguage() {
        if (isDesktopEnvironment() && GetLanguage) {
            return await GetLanguage();
        } else {
            return await httpService.getLanguage();
        }
    }

    /**
     * 设置语言
     * @param language - 语言代码 ('zh' 或 'en')
     * @returns Promise<any> - 设置结果
     */
    static async setLanguage(language: string) {
        if (isDesktopEnvironment() && SetLanguage) {
            return await SetLanguage(language);
        } else {
            return await httpService.setLanguage(language);
        }
    }
}
