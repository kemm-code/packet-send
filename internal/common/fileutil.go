package common

import (
	"os"
	"path/filepath"
	"strings"
)

// findPcapFiles 递归查找目录中的pcap文件
func FindPcapFiles(dir string) ([]string, error) {
	var files []string

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	for _, entry := range entries {
		path := filepath.Join(dir, entry.Name())
		if entry.IsDir() {
			subFiles, err := FindPcapFiles(path)
			if err != nil {
				return nil, err
			}
			files = append(files, subFiles...)
		} else {
			// 检查文件扩展名
			ext := filepath.Ext(entry.Name())
			if strings.ToLower(ext) == ".pcap" || strings.ToLower(ext) == ".pcapng" || strings.ToLower(ext) == ".cap" {
				files = append(files, path)
			}
		}
	}

	return files, nil
}
