package chat

import "strings"

// containsToolMarkup reports whether text contains raw tool-call markup that a
// model emitted as content, usually DeepSeek's DSML format. Both full-width and
// ASCII separators are seen in the wild.
func containsToolMarkup(text string) bool {
	if text == "" {
		return false
	}
	normalized := strings.ReplaceAll(text, "｜", "|")
	normalized = strings.ReplaceAll(normalized, " ", "")
	normalized = strings.ToLower(normalized)
	for _, marker := range []string{
		"<|dsml|", "</|dsml|", "<|tool_call|", "<|toolcall|",
	} {
		if strings.Contains(normalized, marker) {
			return true
		}
	}
	return false
}

func blockedToolMarkupError() string {
	return "模型返回了无效的工具调用标记，本次输出已拦截并重置会话上下文。请更换模型或重试。"
}
