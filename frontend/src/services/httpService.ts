// HTTP 服务类，用于处理浏览器环境下的 API 调用
export class HttpService {
    private baseUrl: string = '';
    private apiVersion: string = 'v1';

    /**
     * 初始化 HTTP 服务
     */
    async initialize() {
        try {
            // 检查 window.go.main.App 是否存在
            if (!(window as any).go || !(window as any).go.main || !(window as any).go.main.App) {
                throw new Error('Wails bindings not available');
            }
            // 从后端获取服务器地址
            const serverInfo = await window.go.main.App.GetServerInfo();
            // 处理开发模式下端口为0的情况，使用默认的8080端口
            let address = serverInfo.address;
            if (address.endsWith(':0')) {
                address = 'localhost:8080';
            }
            this.baseUrl = `http://${address}`;
        } catch (error) {
            // 服务器模式下使用相对路径
            this.baseUrl = '';
        }
    }

    /**
     * 获取基础 URL
     * @returns string - 基础 URL
     */
    getBaseUrl(): string {
        return this.baseUrl;
    }

    /**
     * 通用 GET 请求方法
     * @param endpoint - API 端点
     * @returns Promise<any> - 请求结果
     */
    async get(endpoint: string) {
        try {
            const response = await fetch(`${this.baseUrl}${endpoint}`, {
                method: 'GET',
                headers: {
                    'Content-Type': 'application/json',
                },
            });
            if (!response.ok) {
                throw new Error(`HTTP error! status: ${response.status}`);
            }
            return await response.json();
        } catch (error) {
            throw error;
        }
    }

    /**
     * 通用 POST 请求方法
     * @param endpoint - API 端点
     * @param data - 请求数据
     * @returns Promise<any> - 请求结果
     */
    async post(endpoint: string, data: any) {
        try {
            const response = await fetch(`${this.baseUrl}${endpoint}`, {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify(data)
            });
            if (!response.ok) {
                throw new Error(`HTTP error! status: ${response.status}`);
            }
            return await response.json();
        } catch (error) {
            throw error;
        }
    }

    /**
     * 获取网络接口列表
     * @returns Promise<any[]> - 接口列表
     */
    async getDevices() {
        try {
            const response = await fetch(`${this.baseUrl}/api/${this.apiVersion}/interfaces`, {
                method: 'GET',
                headers: {
                    'Content-Type': 'application/json',
                },
            });
            if (!response.ok) {
                throw new Error(`HTTP error! status: ${response.status}`);
            }
            const data = await response.json();
            return data;
        } catch (error) {
            throw error;
        }
    }

    /**
     * 获取发送进度
     * @returns Promise<any> - 进度信息
     */
    async getStats() {
        try {
            const response = await fetch(`${this.baseUrl}/api/${this.apiVersion}/stats`, {
                method: 'GET',
                headers: {
                    'Content-Type': 'application/json',
                },
            });
            if (!response.ok) {
                throw new Error(`HTTP error! status: ${response.status}`);
            }
            const data = await response.json();
            return data;
        } catch (error) {
            throw error;
        }
    }

    /**
     * 发送数据包
     * @param interfaceName - 网络接口名称
     * @param files - 文件列表
     * @param options - 发送选项
     * @returns Promise<any> - 发送结果
     */
    async startSending(interfaceName: string, files: string[], options: any) {
        try {
            const response = await fetch(`${this.baseUrl}/api/${this.apiVersion}/start`, {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify({ interface: interfaceName, files, options })
            });
            if (!response.ok) {
                throw new Error(`HTTP error! status: ${response.status}`);
            }
            const data = await response.json();
            return data;
        } catch (error) {
            throw error;
        }
    }

    /**
     * 停止发送
     * @returns Promise<any> - 停止结果
     */
    async stopSending() {
        try {
            const response = await fetch(`${this.baseUrl}/api/${this.apiVersion}/stop`, {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify({})
            });
            if (!response.ok) {
                throw new Error(`HTTP error! status: ${response.status}`);
            }
            const data = await response.json();
            return data;
        } catch (error) {
            throw error;
        }
    }

    /**
     * 列出文件和文件夹
     * @param path - 路径
     * @returns Promise<any> - 文件列表
     */
    async listFiles(path: string = '') {
        try {
            const response = await fetch(`${this.baseUrl}/api/${this.apiVersion}/files?path=${encodeURIComponent(path)}`, {
                method: 'GET',
                headers: {
                    'Content-Type': 'application/json',
                },
            });
            if (!response.ok) {
                throw new Error(`HTTP error! status: ${response.status}`);
            }
            const data = await response.json();
            return data;
        } catch (error) {
            throw error;
        }
    }

    /**
     * 获取配置
     * @returns Promise<any> - 配置信息
     */
    async getConfig() {
        try {
            const response = await fetch(`${this.baseUrl}/api/${this.apiVersion}/config`, {
                method: 'GET',
                headers: {
                    'Content-Type': 'application/json',
                },
            });
            if (!response.ok) {
                throw new Error(`HTTP error! status: ${response.status}`);
            }
            const data = await response.json();
            return data;
        } catch (error) {
            throw error;
        }
    }

    /**
     * 获取当前语言设置
     * @returns Promise<any> - 语言设置
     */
    async getLanguage() {
        try {
            const response = await fetch(`${this.baseUrl}/api/${this.apiVersion}/language`, {
                method: 'GET',
                headers: {
                    'Content-Type': 'application/json',
                },
            });
            if (!response.ok) {
                throw new Error(`HTTP error! status: ${response.status}`);
            }
            const data = await response.json();
            return data;
        } catch (error) {
            throw error;
        }
    }

    /**
     * 设置语言
     * @param language - 语言代码 ('zh' 或 'en')
     * @returns Promise<any> - 设置结果
     */
    async setLanguage(language: string) {
        try {
            const response = await fetch(`${this.baseUrl}/api/${this.apiVersion}/language`, {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify({ language })
            });
            if (!response.ok) {
                throw new Error(`HTTP error! status: ${response.status}`);
            }
            const data = await response.json();
            return data;
        } catch (error) {
            throw error;
        }
    }
}
