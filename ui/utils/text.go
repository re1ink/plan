package utils

import "strings"

// GetOmittedText 获取省略后的文本，检查字符串中的换行符，从换行符处截断，增加展示的美观性
func GetOmittedText(text string) string {
	idx := strings.Index(text, "\n")
	if idx != -1 {
		return text[0:idx] + "..."
	}
	return text
}
