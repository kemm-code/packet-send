// 国际化包
package i18n

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Language 语言类型
type Language string

const (
	// LangChinese 中文
	LangChinese Language = "zh"
	// LangEnglish 英文
	LangEnglish Language = "en"
)

// Translations 翻译映射
type Translations map[string]string

// I18n 国际化管理器
type I18n struct {
	translations map[Language]Translations
	currentLang  Language
}

// 全局国际化管理器实例
var globalI18n *I18n

// 错误信息键
const (
	ErrNoFiles             = "err_no_files"
	ErrEmptyInterface      = "err_empty_interface"
	ErrOpenDeviceFailed    = "err_open_device_failed"
	ErrSetControlParams    = "err_set_control_params"
	ErrUnknownMode         = "err_unknown_mode"
	ErrFileSelectionFailed = "err_file_selection_failed"
	ErrGetInterfacesFailed = "err_get_interfaces_failed"
	ErrGetStatsFailed      = "err_get_stats_failed"
	ErrInvalidRequest      = "err_invalid_request"
	ErrGetRootDirFailed    = "err_get_root_dir_failed"
	ErrGetFilePathFailed   = "err_get_file_path_failed"
	ErrAccessDenied        = "err_access_denied"
	ErrStartSendingFailed  = "err_start_sending_failed"
	ErrListFilesFailed     = "err_list_files_failed"
	ErrIndexFileNotFound   = "err_index_file_not_found"
	ErrFileNotFound        = "err_file_not_found"
)

// 初始化函数
func init() {
	globalI18n = NewI18n()
}

// NewI18n 创建国际化管理器
func NewI18n() *I18n {
	i := &I18n{
		translations: make(map[Language]Translations),
		currentLang:  LangChinese, // 默认中文
	}

	// 加载默认语言包
	i.loadLanguage(LangChinese)
	i.loadLanguage(LangEnglish)

	return i
}

// loadLanguage 加载指定语言的翻译
func (i *I18n) loadLanguage(lang Language) {
	filePath := filepath.Join("internal", "i18n", "locales", string(lang)+"_lang.json")

	// 检查文件是否存在
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		// 如果文件不存在，使用空翻译
		i.translations[lang] = make(Translations)
		return
	}

	// 读取文件内容
	data, err := os.ReadFile(filePath)
	if err != nil {
		i.translations[lang] = make(Translations)
		return
	}

	// 解析JSON
	var translations Translations
	if err := json.Unmarshal(data, &translations); err != nil {
		i.translations[lang] = make(Translations)
		return
	}

	i.translations[lang] = translations
}

// SetLanguage 设置当前语言
func SetLanguage(lang Language) {
	globalI18n.SetLanguage(lang)
}

// SetLanguage 设置当前语言
func (i *I18n) SetLanguage(lang Language) {
	i.currentLang = lang
}

// GetLanguage 获取当前语言
func GetLanguage() Language {
	return globalI18n.GetLanguage()
}

// GetLanguage 获取当前语言
func (i *I18n) GetLanguage() Language {
	return i.currentLang
}

// T 翻译文本
// key: 翻译键
// returns: 翻译后的文本，如果未找到则返回键本身
func T(key string) string {
	return globalI18n.T(key)
}

// T 翻译文本
// key: 翻译键
// returns: 翻译后的文本，如果未找到则返回键本身
func (i *I18n) T(key string) string {
	// 检查当前语言的翻译
	if translations, ok := i.translations[i.currentLang]; ok {
		if text, ok := translations[key]; ok {
			return text
		}
	}

	// 如果当前语言没有找到，尝试默认语言
	if i.currentLang != LangChinese {
		if translations, ok := i.translations[LangChinese]; ok {
			if text, ok := translations[key]; ok {
				return text
			}
		}
	}

	// 如果都没有找到，返回键本身
	return key
}

// GetAvailableLanguages 获取可用的语言列表
func GetAvailableLanguages() []Language {
	return globalI18n.GetAvailableLanguages()
}

// GetAvailableLanguages 获取可用的语言列表
func (i *I18n) GetAvailableLanguages() []Language {
	return []Language{LangChinese, LangEnglish}
}

// GetLanguageFromEnv 从环境变量获取语言设置
func GetLanguageFromEnv() Language {
	lang := os.Getenv("LANGUAGE")
	switch lang {
	case "en":
		return LangEnglish
	default:
		return LangChinese
	}
}
