/**
 * 获取构建类型
 * @returns string - 构建类型，可能的值：desktop, http
 */
export function getBuildType(): string {
    // 从 Vite 环境变量中获取构建类型
    return import.meta.env.VITE_BUILD_TYPE || 'desktop';
}

/**
 * 判断是否在桌面环境中运行
 * @returns boolean - true表示在桌面环境，false表示在浏览器环境
 */
export function isDesktopEnvironment(): boolean {
    let result = false;
    if (getBuildType() === 'desktop') {
        result = true;
    }
    console.log('isDesktopEnvironment result:', result);
    return result;
}
