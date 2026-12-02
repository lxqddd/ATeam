package chat

import "strings"

var toolMarkupMarkers = []string{
	"<|dsml|", "</|dsml|", "<|tool_call|", "<|toolcall|",
}

// maxToolMarkupLen is the longest marker; a scanner keeps one byte less so a
// marker split across two deltas is still detected.
const maxToolMarkupLen = len("<|tool_call|")

// normalizeToolMarkup applies the per-rune normalizations used for markup
// detection, so normalizing pieces and joining them equals normalizing the
// whole text.
func normalizeToolMarkup(text string) string {
	text = strings.ReplaceAll(text, "｜", "|")
	text = strings.ReplaceAll(text, " ", "")
	return strings.ToLower(text)
}

// containsToolMarkup reports whether text contains raw tool-call markup that a
// model emitted as content, usually DeepSeek's DSML format. Both full-width and
// ASCII separators are seen in the wild.
func containsToolMarkup(text string) bool {
	if text == "" {
		return false
	}
	normalized := normalizeToolMarkup(text)
	for _, marker := range toolMarkupMarkers {
		if strings.Contains(normalized, marker) {
			return true
		}
	}
	return false
}

// toolMarkupScanner detects tool-call markup incrementally as stream deltas
// arrive, so each scan costs only the delta plus a fixed-size tail instead of
// rescanning the whole accumulated text. It matches containsToolMarkup on the
// concatenated text for every delta split.
type toolMarkupScanner struct {
	tail string
}

func newToolMarkupScanner() *toolMarkupScanner {
	return &toolMarkupScanner{}
}

func (s *toolMarkupScanner) Scan(delta string) bool {
	if delta == "" {
		return false
	}
	combined := s.tail + normalizeToolMarkup(delta)
	if len(combined) >= maxToolMarkupLen {
		s.tail = combined[len(combined)-(maxToolMarkupLen-1):]
	} else {
		s.tail = combined
	}
	for _, marker := range toolMarkupMarkers {
		if strings.Contains(combined, marker) {
			return true
		}
	}
	return false
}

func blockedToolMarkupError() string {
	return "模型返回了无效的工具调用标记，本次输出已拦截并重置会话上下文。请更换模型或重试。"
}
